// filterbar_section_layout.go
// Public safe reads and permission-checked writes for the shared filterbar layout.
// Bridges the draggable filterbar section UI and DB-backed application configuration.
// Lets signed-in route grantees edit shared settings without a table-shaped route.
package system_table_tools

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/administrator_rule"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/httpresponse"
	e_sessions "easelect/backend/core_components/sessions"
)

const filterbarSectionLayoutConfigKey = "filterbar_section_layout"

const filterbarSectionLayoutUpsertSQL = `
	INSERT INTO system_config (key, json_value, creation_spec)
	VALUES (
		$1,
		$2::jsonb,
		'Global admin-managed compact filterbar section order and field selector policy.'
	)
	ON CONFLICT (key) DO UPDATE
	SET json_value = EXCLUDED.json_value,
	    creation_spec = COALESCE(NULLIF(system_config.creation_spec, ''), EXCLUDED.creation_spec),
	    updated = NOW()
`

var defaultFilterbarSectionOrder = []string{
	"filters",
	"search_overview",
	"search_controls",
	"tools",
	"views",
	"field_sets",
	"style",
	"chat",
}

var allowedFilterbarSectionKeys = map[string]bool{
	"filters":         true,
	"search_overview": true,
	"search_controls": true,
	"tools":           true,
	"views":           true,
	"field_sets":      true,
	"style":           true,
	"chat":            true,
}

var legacyFilterbarSectionOrder = []string{
	"search_controls",
	"tools",
	"views",
	"field_sets",
	"filters",
	"chat",
}

const (
	displaySettingsAudienceAdmins   = "admins"
	displaySettingsAudienceEveryone = "everyone"
)

// Only an explicit opt-in opens the section. Malformed stored values must
// neither expose it nor prevent the rest of an older layout from loading.
type displaySettingsAudience string

func (a *displaySettingsAudience) UnmarshalJSON(data []byte) error {
	var value string
	*a = displaySettingsAudienceAdmins
	if json.Unmarshal(data, &value) == nil && value == displaySettingsAudienceEveryone {
		*a = displaySettingsAudienceEveryone
	}
	return nil
}

type filterbarSectionLayoutConfig struct {
	DisplaySettingsAudience displaySettingsAudience `json:"display_settings_audience"`
	SectionOrder            []string                `json:"section_order"`
	AllowOwnOrder           bool                    `json:"allow_own_order"`
	FieldSelectorAdminOnly  bool                    `json:"field_selector_admin_only"`
}

// Only these UI fields leave the public endpoint, even if the stored object
// contains unrelated or legacy configuration. Reading never requires edit rights.
var filterbarLayoutReader = readFilterbarSectionLayout

type filterbarSectionLayoutResponse struct {
	filterbarSectionLayoutConfig
	DisplaySettingsVisible  bool `json:"display_settings_visible"`
	DisplaySettingsEditable bool `json:"display_settings_editable"`
}

func filterbarLayoutForViewer(config filterbarSectionLayoutConfig, admin bool) filterbarSectionLayoutResponse {
	return filterbarSectionLayoutResponse{
		filterbarSectionLayoutConfig: config,
		DisplaySettingsVisible:       admin || config.DisplaySettingsAudience == displaySettingsAudienceEveryone,
		DisplaySettingsEditable:      admin,
	}
}

type saveFilterbarLayoutRequest struct {
	// Preserve explicit null for validation, distinct from an omitted patch field.
	DisplaySettingsAudience json.RawMessage `json:"display_settings_audience,omitempty"`
	SectionOrder            []string        `json:"section_order,omitempty"`
	AllowOwnOrder           *bool           `json:"allow_own_order,omitempty"`
	FieldSelectorAdminOnly  *bool           `json:"field_selector_admin_only,omitempty"`
}

// GetFilterbarSectionLayoutHandler returns shared settings and viewer-specific Display settings access.
// GET /api/filterbar-section-layout
func GetFilterbarSectionLayoutHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Cache-Control", "no-store")
	config, err := filterbarLayoutReader()
	if err != nil {
		log.Printf("\033[31merror: [GetFilterbarSectionLayoutHandler] read failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error reading filterbar section layout")
		return
	}

	actor := dbutils.RequestActorContextFromRequest(r)
	admin, err := administrator_rule.IsAdministrator(backend.Db, actor.UserID)
	if err != nil {
		log.Printf("[GetFilterbarSectionLayoutHandler] administrator check failed: %v", err)
		admin = false
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, filterbarLayoutForViewer(config, admin))
}

// SaveFilterbarSectionLayoutHandler patches the shared layout for signed-in route grantees.
// Only administrators may set the Display settings audience. Omitted fields are preserved.
// Disclosure defaults belong exclusively to the dataset appearance settings.
// Access control enforces the route grant; this handler refuses guests before any write.
// POST /api/filterbar-section-layout/save
func SaveFilterbarSectionLayoutHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := e_sessions.GetUserIDFromSession(r)
	if err != nil || userID <= 1 {
		httpresponse.RespondWithError(w, http.StatusForbidden, "authenticated user required")
		return
	}

	var req saveFilterbarLayoutRequest
	if err := decodeFilterbarRequest(w, r, &req); err != nil || !validFilterbarLayoutRequest(req) {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var audience string
	if req.DisplaySettingsAudience != nil && (json.Unmarshal(req.DisplaySettingsAudience, &audience) != nil ||
		(audience != displaySettingsAudienceAdmins && audience != displaySettingsAudienceEveryone)) {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid display settings audience")
		return
	}

	tx, ok := dbutils.RequireTx(r.Context())
	if !ok {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "transaction start failed")
		return
	}
	q := dbutils.BindQueryContext(r.Context(), tx)
	admin, err := administrator_rule.IsAdministrator(q, userID)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "administrator check failed")
		return
	}
	if req.DisplaySettingsAudience != nil && !admin {
		httpresponse.RespondWithError(w, http.StatusForbidden, "administrator required")
		return
	}
	// Serialize partial ordering edits, preserving site policy when only the
	// order changes. Legacy collapse values are no longer read or written here.
	if _, err := tx.ExecContext(r.Context(), `SELECT pg_advisory_xact_lock(770077)`); err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "layout lock failed")
		return
	}
	config, err := readFilterbarLayoutFrom(q)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "layout unavailable")
		return
	}
	if req.SectionOrder != nil {
		config.SectionOrder = normalizeFilterbarSectionOrder(req.SectionOrder)
	}
	if req.AllowOwnOrder != nil {
		config.AllowOwnOrder = *req.AllowOwnOrder
	}
	if req.FieldSelectorAdminOnly != nil {
		config.FieldSelectorAdminOnly = *req.FieldSelectorAdminOnly
	}
	if req.DisplaySettingsAudience != nil {
		config.DisplaySettingsAudience = displaySettingsAudience(audience)
	}
	configJSON, err := json.Marshal(config)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "failed to encode filterbar section layout")
		return
	}

	// value_type is optional metadata. The public Filterest runtime intentionally
	// carries system_config without the private value-type catalog, so saving this
	// JSON setting must not depend on that catalog being installed.
	_, err = tx.Exec(filterbarSectionLayoutUpsertSQL, filterbarSectionLayoutConfigKey, string(configJSON))
	if err != nil {
		log.Printf("\033[31merror: [SaveFilterbarSectionLayoutHandler] upsert failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "failed to save filterbar section layout")
		return
	}

	httpresponse.RespondWithJSON(w, http.StatusOK, filterbarLayoutForViewer(config, admin))
}

func readFilterbarSectionLayout() (filterbarSectionLayoutConfig, error) {
	return readFilterbarLayoutFrom(backend.Db)
}

func readFilterbarLayoutFrom(q interface {
	QueryRow(string, ...interface{}) *sql.Row
}) (filterbarSectionLayoutConfig, error) {
	var raw []byte
	err := q.QueryRow(`
		SELECT json_value
		FROM system_config
		WHERE key = $1
	`, filterbarSectionLayoutConfigKey).Scan(&raw)
	if err != nil && err != sql.ErrNoRows {
		return filterbarSectionLayoutConfig{}, err
	}

	config := filterbarSectionLayoutConfig{DisplaySettingsAudience: displaySettingsAudienceAdmins}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &config); err != nil {
			return filterbarSectionLayoutConfig{}, err
		}
	}
	config.SectionOrder = normalizeFilterbarSectionOrder(config.SectionOrder)
	return config, nil
}

func decodeFilterbarRequest(w http.ResponseWriter, r *http.Request, target interface{}) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return err
	}
	if len(raw) == 0 || raw[0] != '{' {
		return errors.New("JSON object required")
	}
	if err := decoder.Decode(new(interface{})); !errors.Is(err, io.EOF) {
		return errors.New("one JSON object required")
	}
	fields := json.NewDecoder(bytes.NewReader(raw))
	fields.DisallowUnknownFields()
	return fields.Decode(target)
}

func validFilterbarLayoutRequest(req saveFilterbarLayoutRequest) bool {
	if req.SectionOrder != nil && !validFilterbarOrder(req.SectionOrder) {
		return false
	}
	return true
}

func validFilterbarOrder(order []string) bool {
	if len(order) == 0 || len(order) > len(defaultFilterbarSectionOrder) {
		return false
	}
	seen := map[string]bool{}
	for _, key := range order {
		if !allowedFilterbarSectionKeys[key] || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func normalizeFilterbarSectionOrder(input []string) []string {
	if filterbarSectionOrderEquals(input, legacyFilterbarSectionOrder) {
		return append([]string{}, defaultFilterbarSectionOrder...)
	}

	seen := map[string]bool{}
	normalized := make([]string, 0, len(defaultFilterbarSectionOrder))

	for _, key := range input {
		if !allowedFilterbarSectionKeys[key] || seen[key] {
			continue
		}
		seen[key] = true
		normalized = append(normalized, key)
	}

	for _, key := range defaultFilterbarSectionOrder {
		if seen[key] {
			continue
		}
		normalized = append(normalized, key)
	}

	return normalized
}

func filterbarSectionOrderEquals(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i, key := range left {
		if key != right[i] {
			return false
		}
	}
	return true
}
