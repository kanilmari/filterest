// front_page_admin.go
// Provides the administrator's common and account-specific front page API.
// Connects strict request forms, display names and versioned transactional box updates.
// Keeps these validated writes out of generic row mutation routes.
package system_table_tools

import (
	presentation "easelect/frontend/shared/front_page_presentation"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/runtimepaths"
	e_sessions "easelect/backend/core_components/sessions"
)

var errFrontPageConflict = errors.New("front page changed; reload before saving")
var errFrontPageInput = errors.New("invalid front page request")

type frontPageBlockInput struct {
	ID            int64           `json:"box_id,omitempty"`
	Title         json.RawMessage `json:"title,omitempty"`
	Query         json.RawMessage `json:"query,omitempty"`
	CategoryLinks *int            `json:"category_links,omitempty"`
	Dataset       string          `json:"dataset"`
	ResultLimit   int             `json:"result_limit"`
	SortOrder     int             `json:"sort_order"`
	Enabled       bool            `json:"enabled"`
	present       map[string]json.RawMessage
}

type frontPageAdminSettings struct {
	DisplayIndexHTMLAtStartup    *bool `json:"display_index_html_at_startup"`
	SeparateFrontPage            *bool `json:"separate_front_page"`
	FrontPageButtonShowsSiteName *bool `json:"front_page_button_shows_site_name"`
	FrontPageShowBlocks          *bool `json:"front_page_show_blocks"`
	// Preserve presence so an explicit null cannot masquerade as an older client's omission.
	ShowHomeButtonInTopBarOnWideScreens json.RawMessage `json:"show_home_button_in_top_bar_on_wide_screens"`
}

type frontPageAdminRequest struct {
	Presentation   json.RawMessage         `json:"presentation"`
	Settings       *frontPageAdminSettings `json:"settings"`
	Hero           *frontPageHero          `json:"hero"`
	UserID         *int                    `json:"user_id"`
	Version        string                  `json:"version"`
	Blocks         *[]frontPageBlockInput  `json:"blocks"`
	Reset          *bool                   `json:"reset"`
	CopyFromCommon *bool                   `json:"copy_from_common"`
}

var frontPageAdminSaver = saveFrontPageAdminRequest

// AdminFrontPageHandler manages front page settings and scope lists.
// GET ?user_id=42 returns settings, hero, background, background_error, share_image, share_image_error, scope, saved,
// inherits_common, source, version, blocks, diagnostics [{box_id,reason_key}], datasets (newest_capable, can_read),
// and site_root {path,exists,ready,status_error} (administrator-only deployment status).
// GET ?user_query=text returns at most 20 {user_id,display_name} accounts.
// POST accepts {settings:{separate_front_page,front_page_button_shows_site_name,
// front_page_show_blocks,display_index_html_at_startup,show_home_button_in_top_bar_on_wide_screens}}
// or {hero:{title:{fi,en,usage_explanation},slogan:{fi,en,usage_explanation},description:{fi,en,usage_explanation}}}
// or {presentation:{schema_version,anchor,horizontal_margin_px,vertical_margin_px,alignment,phone_alignment,phone_story_size,box_heading_gap_px,box_row_gap_px,max_width_px,light_wash,light_opacity,dark_wash,dark_opacity,text_style:{preset,reveal:{mode,start_ms,interval_ms}}},version}
// Older v2–v6 forms remain accepted. A non-default row gap requires v7 storage.
// Saves return {version,presentation}, normalized to the current read format.
// Use the independent presentation_version from GET. Scope writes accept {user_id,version,blocks:[{box_id?,dataset,result_limit,sort_order,enabled,title?,query?,category_links?}]},
// {user_id,version,reset:true}, {user_id,version,copy_from_common:true}.
// Omit user_id or use null for common. Version is opaque, initially "none";
// successful scope writes return {version}, stale writes return 409. Older settings
// clients may omit front_page_show_blocks or show_home_button_in_top_bar_on_wide_screens
// to preserve them. The top-bar switch is site-wide, never scoped by user or tab.
// Hero strings allow at most 2000 characters.
// Omitted box fields retain their saved values. A legacy entry without box_id matches
// exactly one existing box for its dataset; ambiguous matches are refused. An empty
// saved list is custom; reset:true restores inheritance while retaining its revision.
func AdminFrontPageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Vary", "Cookie")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		httpresponse.RespondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if r.Method == http.MethodGet {
		getAdminFrontPage(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	request, err := decodeFrontPageAdminRequest(r.Body)
	if err != nil {
		httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: http.StatusBadRequest, LangKey: "front_page_blocks_invalid", Message: errFrontPageInput.Error()})
		return
	}
	version, err := frontPageAdminSaver(r.Context(), request)
	switch {
	case errors.Is(err, errFrontPageConflict):
		httpresponse.RespondWithError(w, http.StatusConflict, err.Error())
	case errors.Is(err, errFrontPageInput):
		httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: http.StatusBadRequest, LangKey: "front_page_blocks_invalid", Message: err.Error()})
	case err != nil:
		log.Printf("[AdminFrontPageHandler] save failed: %v", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "front page save failed")
	default:
		response := map[string]any{"version": version}
		if request.Presentation != nil {
			// The decoder already canonicalized this exact value; the store hashes its persisted bytes.
			value, _ := presentation.ParseStored(request.Presentation)
			response["presentation"] = value
		}
		httpresponse.RespondWithJSON(w, http.StatusOK, response)
	}
}

func decodeFrontPageAdminRequest(body io.Reader) (frontPageAdminRequest, error) {
	var request frontPageAdminRequest
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return request, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return request, errFrontPageInput
	}
	modes := 0
	if request.Presentation != nil {
		modes++
		canonical, _, err := presentation.CanonicalStored(request.Presentation)
		if err != nil || request.UserID != nil {
			return request, errFrontPageInput
		}
		request.Presentation = canonical
	}
	if request.Settings != nil {
		modes++
	}
	if request.Hero != nil {
		modes++
		if err := validateFrontPageHero(*request.Hero); err != nil {
			return request, err
		}
	}
	if request.Blocks != nil {
		modes++
	}
	if request.Reset != nil {
		modes++
		if !*request.Reset {
			return request, errFrontPageInput
		}
	}
	if request.CopyFromCommon != nil {
		modes++
		if !*request.CopyFromCommon {
			return request, errFrontPageInput
		}
	}
	if modes != 1 || (request.UserID != nil && *request.UserID <= 1) {
		return request, errFrontPageInput
	}
	if request.Settings != nil {
		if request.UserID != nil || request.Version != "" || request.Settings.SeparateFrontPage == nil || request.Settings.FrontPageButtonShowsSiteName == nil {
			return request, errFrontPageInput
		}
		if _, err := parseHomeTopBarSetting(request.Settings.ShowHomeButtonInTopBarOnWideScreens); err != nil {
			return request, err
		}
	} else if request.Hero != nil {
		if request.UserID != nil || request.Version != "" {
			return request, errFrontPageInput
		}
	} else if request.Version == "" || len(request.Version) > 100 {
		return request, errFrontPageInput
	}
	if request.CopyFromCommon != nil && request.UserID == nil {
		return request, errFrontPageInput
	}
	if request.Blocks != nil {
		if err := validateFrontPageBlockInputs(*request.Blocks); err != nil {
			return request, err
		}
	}
	return request, nil
}

// Both request decoding and saving distinguish an omitted switch from a non-boolean value.
func parseHomeTopBarSetting(raw json.RawMessage) (*bool, error) {
	if raw == nil {
		return nil, nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, errFrontPageInput
	}
	boolean, valid := value.(bool)
	if !valid {
		return nil, errFrontPageInput
	}
	return &boolean, nil
}

func validateFrontPageBlockInputs(blocks []frontPageBlockInput) error {
	if len(blocks) > 20 {
		return errFrontPageInput
	}
	seenIDs, seenPositions := map[int64]bool{}, map[int]bool{}
	for index := range blocks {
		block := &blocks[index]
		partial := block.present != nil
		if block.ID < 0 || (block.ID > 0 && seenIDs[block.ID]) || len(block.Dataset) > 63 ||
			((block.ID == 0 || !partial || block.has("dataset")) && block.Dataset == "") ||
			((!partial || block.has("result_limit")) && (block.ResultLimit < 1 || block.ResultLimit > 20)) ||
			((!partial || block.has("sort_order")) && (block.SortOrder < 1 || block.SortOrder > 100 || seenPositions[block.SortOrder])) {
			return errFrontPageInput
		}
		if err := validateFrontPageBoxInputFields(block); err != nil {
			return err
		}
		seenIDs[block.ID], seenPositions[block.SortOrder] = true, true
	}
	return nil
}

func getAdminFrontPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.URL.Query().Has("user_query") {
		if r.URL.Query().Has("user_id") {
			httpresponse.RespondWithError(w, http.StatusBadRequest, "choose user_query or user_id")
			return
		}
		users, err := searchFrontPageUsers(r.URL.Query().Get("user_query"))
		if err != nil {
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "account search unavailable")
			return
		}
		httpresponse.RespondWithJSON(w, http.StatusOK, map[string]any{"users": users})
		return
	}
	scope := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("user_id")); raw != "" {
		id, err := strconv.Atoi(raw)
		if err != nil || id <= 1 {
			httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid user scope")
			return
		}
		scope = id
	}
	viewer, err := e_sessions.GetUserIDFromSession(r)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusUnauthorized, "administrator required")
		return
	}
	displayName := ""
	if scope > 1 {
		displayName, err = backend.UserDisplayName(r.Context(), backend.Db, scope)
		if err != nil {
			httpresponse.RespondWithError(w, http.StatusNotFound, "account unavailable")
			return
		}
		viewer = scope
	}
	settings, err := frontPageSettingsReader(r.Context(), backend.Db)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "front page settings unavailable")
		return
	}
	layout, layoutVersion, err := frontPagePresentationReader(r.Context(), backend.Db)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "Home layout unavailable")
		return
	}
	background, backgroundErr := frontPageBackgroundReader(r.Context(), backend.Db)
	shareImage, shareImageErr := siteShareImageReader(r.Context(), backend.Db)
	hero, err := readFrontPageHeroForAdmin(backend.Db)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "home hero unavailable")
		return
	}
	datasets, err := readFrontPageDatasets(backend.Db, viewer)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "datasets unavailable")
		return
	}
	tx, ok := dbutils.RequireTx(r.Context())
	if !ok {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "request transaction unavailable")
		return
	}
	// Common then account is also the copy operation's lock order.
	if err := lockFrontPageScope(tx, 0, true); err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "scope unavailable")
		return
	}
	if scope > 1 {
		if err := lockFrontPageScope(tx, scope, true); err != nil {
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "scope unavailable")
			return
		}
	}
	blocks, err := readFrontPageBlocks(tx, scope)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "blocks unavailable")
		return
	}
	saved, err := frontPageScopeCustom(tx, scope)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "scope unavailable")
		return
	}
	saved = saved || len(blocks) > 0
	source := "common"
	if scope > 1 {
		source = "user"
	}
	if !saved {
		if scope > 1 {
			blocks, source, err = resolveFrontPageBlocks(tx, viewer)
		} else {
			blocks, err = defaultFrontPageBlocks(tx, viewer)
			source = "default"
		}
		if err != nil {
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "default blocks unavailable")
			return
		}
	}
	for index := range blocks {
		blocks[index].CanRead = frontPageCanRead(viewer, blocks[index].Dataset)
	}
	version, err := frontPageScopeVersion(tx, scope)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "scope version unavailable")
		return
	}
	var userID any
	if scope > 1 {
		userID = scope
	}
	backgroundError := ""
	if backgroundErr != nil {
		backgroundError = "invalid front_page_background"
		log.Printf("[AdminFrontPageHandler] %v", backgroundErr)
	}
	shareImageError := ""
	if shareImageErr != nil {
		shareImageError = "invalid " + backend.SiteShareImageConfigKey
		log.Printf("[AdminFrontPageHandler] %v", shareImageErr)
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, map[string]any{"settings": settings, "hero": hero, "background": background, "presentation": layout, "presentation_version": layoutVersion,
		"background_error": backgroundError, "share_image": shareImage, "share_image_error": shareImageError,
		"scope": map[string]any{"user_id": userID, "display_name": displayName},
		"saved": saved, "inherits_common": scope > 1 && !saved, "source": source, "version": version,
		"blocks": blocks, "diagnostics": frontPageAdminDiagnostics(r, blocks, scope), "datasets": datasets, "site_root": backend.ReadSiteRootStatus(runtimepaths.Current().StorageRoot)})
}
