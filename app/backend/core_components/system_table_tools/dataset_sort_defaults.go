// dataset_sort_defaults.go
// Serves persistent dataset sorting defaults without coupling them to one view.
// Bridges the shared filterbar sort control with site-wide and authenticated-user-specific settings.
// Exists so every presentation of a dataset starts from one consistent sort unless the URL overrides it.
package system_table_tools

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/auth_generation"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/permissions"
	"easelect/backend/core_components/security"
	e_sessions "easelect/backend/core_components/sessions"

	"github.com/lib/pq"
)

const imagesFirstSortColumn = "__images_first"
const searchRelevanceSortColumn = "__search_relevance"
const semanticNewestSortColumn = "__newest"

type datasetSortDefaultChoice struct {
	Value      string `json:"value"`
	Configured bool   `json:"configured"`
}

type datasetSortDefaultResponse struct {
	Dataset    string                   `json:"dataset"`
	Value      string                   `json:"value"`
	Scope      string                   `json:"scope"`
	Configured bool                     `json:"configured"`
	Personal   datasetSortDefaultChoice `json:"personal"`
	Site       datasetSortDefaultChoice `json:"site"`
}

type saveDatasetSortDefaultRequest struct {
	Dataset string `json:"dataset"`
	Value   string `json:"value"`
	Scope   string `json:"scope"`
}

type savePersonalDatasetSortDefaultRequest struct {
	Dataset string `json:"dataset"`
	Value   string `json:"value"`
}

var datasetSortAuthenticationGenerationMatches = backend.AuthenticatedSessionMatches
var datasetSortDefaultSave = saveDatasetSortDefault

// GetDatasetSortDefaultHandler returns the personal default and the site-wide
// default separately. The legacy value/scope fields still name the winning
// choice: the personal default when one exists, otherwise the site default.
// Anonymous visitors receive only the site default.
func GetDatasetSortDefaultHandler(w http.ResponseWriter, r *http.Request) {

	dataset, err := security.SanitizeIdentifier(strings.TrimSpace(r.URL.Query().Get("dataset")))
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid dataset")
		return
	}

	userID := -1
	session, sessionErr := e_sessions.GetOrCreateSession(w, r)
	if sessionErr == nil {
		if sessionUserID, ok := session.Values["user_id"].(int); ok {
			userID = sessionUserID
			if userID > 1 {
				matches, matchErr := datasetSortAuthenticationGenerationMatches(r.Context(), backend.DbConfidential, session, userID)
				if matchErr != nil {
					httpresponse.RespondWithError(w, http.StatusServiceUnavailable, "authentication state unavailable")
					return
				}
				if !matches {
					auth_generation.ClearIdentity(session)
					if saveErr := e_sessions.Save(w, r, session); saveErr != nil {
						httpresponse.RespondWithError(w, http.StatusInternalServerError, "session save failed")
						return
					}
					userID = -1
				}
			}
		}
	}

	// This public route validates identity itself. Replace any actor captured
	// before an expired sign-in was cleared, including its former admin role.
	role := "guest"
	if userID > 1 && sessionErr == nil {
		role, _ = session.Values["user_role"].(string)
		role = dbutils.EffectiveUserRole(userID, role)
	}
	r = r.WithContext(dbutils.SetRequestActorContext(r.Context(), dbutils.NewRequestActorContext(userID, role)))
	if !permissions.RequireDatasetRead(w, r, backend.Db, dataset) {
		return
	}

	response, err := readDatasetSortDefaults(backend.Db, dataset, userID)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "dataset sorting default unavailable")
		return
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, response)
}

// SaveDatasetSortDefaultHandler saves only the site-wide default. Personal
// defaults, including an administrator's own star, use the login-only route.
func SaveDatasetSortDefaultHandler(w http.ResponseWriter, r *http.Request) {

	var request saveDatasetSortDefaultRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid request")
		return
	}

	request.Scope = strings.ToLower(strings.TrimSpace(request.Scope))
	if request.Scope == "" {
		request.Scope = "site"
	}
	if request.Scope != "site" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "scope must be site")
		return
	}
	userID, err := e_sessions.GetUserIDFromSession(r)
	if err != nil || userID <= 1 {
		httpresponse.RespondWithError(w, http.StatusUnauthorized, "authenticated administrator required")
		return
	}
	datasetSortDefaultSave(w, r, request.Dataset, request.Value, request.Scope, userID)
}

// SavePersonalDatasetSortDefaultHandler saves only the authenticated user's own
// default. Its request intentionally has no scope field, so the login-only route
// cannot be used to select or overwrite the site-wide row.
func SavePersonalDatasetSortDefaultHandler(w http.ResponseWriter, r *http.Request) {

	var request savePersonalDatasetSortDefaultRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid request")
		return
	}
	userID, err := e_sessions.GetUserIDFromSession(r)
	if err != nil || userID <= 1 {
		httpresponse.RespondWithError(w, http.StatusUnauthorized, "authenticated user required")
		return
	}
	if !permissions.RequireDatasetRead(w, r, backend.Db, request.Dataset) {
		return
	}

	datasetSortDefaultSave(w, r, request.Dataset, request.Value, "user", userID)
}

type deleteDatasetSortDefaultRequest struct {
	Dataset string `json:"dataset"`
	Scope   string `json:"scope"`
}

// DeletePersonalDatasetSortDefaultHandler removes only the authenticated user's
// own saved default. A remaining site-wide default becomes the effective choice.
func DeletePersonalDatasetSortDefaultHandler(w http.ResponseWriter, r *http.Request) {
	var request savePersonalDatasetSortDefaultRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid request")
		return
	}
	userID, err := e_sessions.GetUserIDFromSession(r)
	if err != nil || userID <= 1 {
		httpresponse.RespondWithError(w, http.StatusUnauthorized, "authenticated user required")
		return
	}
	if !permissions.RequireDatasetRead(w, r, backend.Db, request.Dataset) {
		return
	}
	deleteDatasetSortDefault(w, r, request.Dataset, "user", userID)
}

// DeleteDatasetSortDefaultHandler removes only the site-wide default.
// The route uses the administrator pipeline profile.
func DeleteDatasetSortDefaultHandler(w http.ResponseWriter, r *http.Request) {
	var request deleteDatasetSortDefaultRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid request")
		return
	}
	request.Scope = strings.ToLower(strings.TrimSpace(request.Scope))
	if request.Scope == "" {
		request.Scope = "site"
	}
	if request.Scope != "site" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "scope must be site")
		return
	}
	userID, err := e_sessions.GetUserIDFromSession(r)
	if err != nil || userID <= 1 {
		httpresponse.RespondWithError(w, http.StatusUnauthorized, "authenticated administrator required")
		return
	}
	deleteDatasetSortDefault(w, r, request.Dataset, request.Scope, userID)
}

func deleteDatasetSortDefault(
	w http.ResponseWriter,
	r *http.Request,
	rawDataset string,
	scope string,
	userID int,
) {
	dataset, err := security.SanitizeIdentifier(strings.TrimSpace(rawDataset))
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid dataset")
		return
	}

	tx, ok := dbutils.RequireTx(r.Context())
	if !ok {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "transaction unavailable")
		return
	}

	var tableUID int
	if err := tx.QueryRow(`
		SELECT table_uid
		FROM public.system_db_tables
		WHERE table_name = $1
		  AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
		LIMIT 1`, dataset).Scan(&tableUID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpresponse.RespondWithError(w, http.StatusNotFound, "dataset not found")
			return
		}
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "dataset lookup failed")
		return
	}

	if scope == "site" {
		_, err = tx.Exec(`
			DELETE FROM public.system_dataset_sort_defaults
			WHERE table_uid = $1 AND user_id IS NULL`, tableUID)
	} else {
		_, err = tx.Exec(`
			DELETE FROM public.system_dataset_sort_defaults
			WHERE table_uid = $1 AND user_id = $2`, tableUID, userID)
	}
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "dataset sorting default delete failed")
		return
	}

	response, err := readDatasetSortDefaults(tx, dataset, userID)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "dataset sorting default unavailable")
		return
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, response)
}

func storedSortValue(column, direction string) string {
	if column == "" {
		return ""
	}
	if column == searchRelevanceSortColumn {
		return ""
	}
	return column + ":" + direction
}

func readDatasetSortDefaults(q dbutils.Querier, dataset string, userID int) (datasetSortDefaultResponse, error) {
	response := datasetSortDefaultResponse{Dataset: dataset}
	var personalColumn, personalDirection, siteColumn, siteDirection sql.NullString
	err := q.QueryRow(`
		SELECT personal.sort_column,
		       personal.sort_direction,
		       site.sort_column,
		       site.sort_direction
		FROM public.system_db_tables AS tables
		LEFT JOIN public.system_dataset_sort_defaults AS personal
		  ON personal.table_uid = tables.table_uid
		 AND personal.user_id = $2
		LEFT JOIN public.system_dataset_sort_defaults AS site
		  ON site.table_uid = tables.table_uid
		 AND site.user_id IS NULL
		WHERE tables.table_name = $1
		  AND COALESCE(NULLIF(tables.schema_name, ''), 'public') = 'public'
		LIMIT 1`, dataset, userID).Scan(&personalColumn, &personalDirection, &siteColumn, &siteDirection)
	if errors.Is(err, sql.ErrNoRows) || isMissingDatasetSortDefaultsTableError(err) {
		return response, nil
	}
	if err != nil {
		return datasetSortDefaultResponse{}, err
	}
	if personalColumn.Valid {
		response.Personal = datasetSortDefaultChoice{
			Value:      storedSortValue(personalColumn.String, personalDirection.String),
			Configured: true,
		}
	}
	if siteColumn.Valid {
		response.Site = datasetSortDefaultChoice{
			Value:      storedSortValue(siteColumn.String, siteDirection.String),
			Configured: true,
		}
	}
	if response.Personal.Configured {
		response.Value = response.Personal.Value
		response.Scope = "user"
		response.Configured = true
	} else if response.Site.Configured {
		response.Value = response.Site.Value
		response.Scope = "site"
		response.Configured = true
	}
	return response, nil
}

func saveDatasetSortDefault(
	w http.ResponseWriter,
	r *http.Request,
	rawDataset string,
	rawValue string,
	scope string,
	userID int,
) {
	dataset, err := security.SanitizeIdentifier(strings.TrimSpace(rawDataset))
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid dataset")
		return
	}

	tx, ok := dbutils.RequireTx(r.Context())
	if !ok {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "transaction unavailable")
		return
	}

	var tableUID int
	if err := tx.QueryRow(`
		SELECT table_uid
		FROM public.system_db_tables
		WHERE table_name = $1
		  AND COALESCE(NULLIF(schema_name, ''), 'public') = 'public'
		LIMIT 1`, dataset).Scan(&tableUID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpresponse.RespondWithError(w, http.StatusNotFound, "dataset not found")
			return
		}
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "dataset lookup failed")
		return
	}

	sortColumn, sortDirection, err := parseDatasetSortValue(rawValue)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	valid, err := isAllowedDatasetSortColumn(tx, tableUID, dataset, sortColumn)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "dataset sorting validation failed")
		return
	}
	if !valid {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "sort option is not available for this dataset")
		return
	}

	var scopedUserID interface{}
	if scope == "user" {
		scopedUserID = userID
	}

	if _, err := tx.Exec(`
		INSERT INTO public.system_dataset_sort_defaults (
			table_uid, user_id, sort_column, sort_direction
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (table_uid, user_id)
		DO UPDATE SET sort_column = EXCLUDED.sort_column,
		              sort_direction = EXCLUDED.sort_direction,
		              updated = now()`, tableUID, scopedUserID, sortColumn, sortDirection); err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "dataset sorting default save failed")
		return
	}

	response, err := readDatasetSortDefaults(tx, dataset, userID)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "dataset sorting default unavailable")
		return
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, response)
}

func parseDatasetSortValue(rawValue string) (column string, direction string, err error) {
	value := strings.TrimSpace(rawValue)
	if value == "" {
		return searchRelevanceSortColumn, "ASC", nil
	}
	separator := strings.LastIndex(value, ":")
	if separator <= 0 || separator == len(value)-1 {
		return "", "", fmt.Errorf("invalid sort option")
	}
	column = strings.TrimSpace(value[:separator])
	direction = strings.ToUpper(strings.TrimSpace(value[separator+1:]))
	if column == "" || (direction != "ASC" && direction != "DESC") {
		return "", "", fmt.Errorf("invalid sort option")
	}
	return column, direction, nil
}

func isAllowedDatasetSortColumn(
	q dbutils.Querier,
	tableUID int,
	dataset string,
	column string,
) (bool, error) {
	if column == imagesFirstSortColumn || column == searchRelevanceSortColumn || column == semanticNewestSortColumn {
		return true, nil
	}
	var allowed bool
	err := q.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.columns AS columns
			LEFT JOIN public.system_column_details AS details
			  ON details.table_uid = $1
			 AND details.column_name = columns.column_name
			WHERE columns.table_schema = 'public'
			  AND columns.table_name = $2
			  AND columns.column_name = $3
			  AND (
			      columns.column_name IN ('created', 'updated')
			      OR details.sco_number IS NOT NULL
			  )
		)`, tableUID, dataset, column).Scan(&allowed)
	return allowed, err
}

func isMissingDatasetSortDefaultsTableError(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "42P01"
}
