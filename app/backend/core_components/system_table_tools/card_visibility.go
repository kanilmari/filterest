// card_visibility.go
// Admin API handlers for managing card column visibility flags.
// Bridges system_column_details visibility settings and the admin card-configuration UI.
// Exists to let admins read and batch-update which columns appear on card views.
package system_table_tools

import (
	"context"
	"database/sql"
	backend "easelect/backend/core_components"
	store "easelect/backend/core_components/dataset_appearance_store"
	"easelect/backend/core_components/dbutils"
	dtt_1_row_read "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_read"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/runtime_grant_mutations"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

const defaultCardDetailsLayout = "conditional_multiline"

// CardVisibilityColumn represents one column's visibility settings.
type CardVisibilityColumn struct {
	ColumnUID                     int    `json:"column_uid"`
	ColumnName                    string `json:"column_name"`
	CoNumber                      int    `json:"co_number"`
	HideEverywhereLocked          bool   `json:"hide_everywhere_locked"`
	HideEverywhereLockReason      string `json:"hide_everywhere_lock_reason"`
	ClientDeliveryMode            string `json:"client_delivery_mode"`
	ClientDeliveryModeLocked      bool   `json:"client_delivery_mode_locked"`
	CardElement                   string `json:"card_element"`
	CardDetailLabelMode           string `json:"card_detail_label_mode"`
	CardDetailIconSVG             string `json:"card_detail_icon_svg"`
	CardDetailIconKey             string `json:"card_detail_icon_key"`
	CardDetailCapitalization      bool   `json:"card_detail_capitalization"`
	CardLinksClickable            *bool  `json:"card_links_clickable"`
	cardLinksClickableProvided    bool
	ShowKeyOnCard                 bool  `json:"show_key_on_card"`
	ShowKeyOnCardOverride         *bool `json:"show_key_on_card_override"`
	showKeyOnCardProvided         bool
	showKeyOnCardOverrideProvided bool
	ShowValueOnCard               bool `json:"show_value_on_card"`
	HideEverywhere                bool `json:"hide_everywhere"`
	HideOnSmallCard               bool `json:"hide_on_small_card"`
	HideFalseNullOnSmlCrd         bool `json:"hide_false_null_on_sml_crd"`
	HideFalseNullOnBigCrd         bool `json:"hide_false_null_on_big_crd"`
	HideOnBgCrdIfNotOwn           bool `json:"hide_on_bg_crd_if_not_own"`
	HideInFilterPanel             bool `json:"hide_in_filter_panel"`
}

// CardVisibilityResponse represents one table's card visibility settings.
type CardVisibilityResponse struct {
	TableName         string                   `json:"table_name"`
	CardDetailsLayout string                   `json:"card_details_layout"`
	CardStyleVariant  *string                  `json:"card_style_variant"`
	CardDetailColumns *int                     `json:"card_detail_columns"`
	DatasetAppearance store.AppearanceResponse `json:"dataset_appearance"`
	Columns           []CardVisibilityColumn   `json:"columns"`
}

type fieldViewColumnGuard struct {
	ColumnUID          int
	ColumnName         string
	LockReason         string
	HideEverywhere     bool
	ClientDeliveryMode string
}

const fieldViewColumnGuardQuery = `
	SELECT
		scd.column_uid,
		scd.column_name,
		CASE
			WHEN scd.column_name = 'id' THEN ''
			WHEN primary_keys.column_name IS NOT NULL THEN 'primary_key'
			WHEN sdt.row_policy_owner_column = scd.column_name THEN 'row_owner'
			WHEN columns.is_nullable = 'NO'
			 AND columns.column_default IS NULL
			 AND columns.is_identity = 'NO'
			 AND COALESCE(columns.generation_expression, '') = ''
			 AND COALESCE(scd.insertable, true) = true
			THEN 'required_input'
			ELSE ''
		END AS lock_reason,
		COALESCE(scd.hide_everywhere, false),
		COALESCE(scd.client_delivery_mode, 'include')
	FROM system_column_details scd
	JOIN system_db_tables sdt ON sdt.table_uid = scd.table_uid
	LEFT JOIN information_schema.columns columns
	  ON columns.table_schema = COALESCE(NULLIF(sdt.schema_name, ''), 'public')
	 AND columns.table_name = sdt.table_name
	 AND columns.column_name = scd.column_name
	LEFT JOIN (
		SELECT key_columns.table_schema, key_columns.table_name, key_columns.column_name
		FROM information_schema.table_constraints constraints
		JOIN information_schema.key_column_usage key_columns
		  ON key_columns.constraint_schema = constraints.constraint_schema
		 AND key_columns.constraint_name = constraints.constraint_name
		WHERE constraints.constraint_type = 'PRIMARY KEY'
	) primary_keys
	  ON primary_keys.table_schema = columns.table_schema
	 AND primary_keys.table_name = columns.table_name
	 AND primary_keys.column_name = columns.column_name
	WHERE sdt.table_name = $1
	ORDER BY scd.co_number, scd.column_uid
`

const updateFieldViewColumnOrderQuery = `
	UPDATE system_column_details AS details
	SET co_number = $1,
	    updated = now()
	WHERE details.column_uid = $2
	  AND details.table_uid = (
	      SELECT table_uid
	      FROM system_db_tables
	      WHERE table_name = $3
	      LIMIT 1
	  )
`

func loadFieldViewColumnGuards(queryer dbutils.Querier, tableName string, forUpdate ...bool) ([]fieldViewColumnGuard, error) {
	query := fieldViewColumnGuardQuery
	if len(forUpdate) > 0 && forUpdate[0] {
		// Compare and write the same locked flags: a competing card save must
		// not turn a presentation-only edit into an unannounced visibility write.
		query += " FOR UPDATE OF scd"
	}
	rows, err := queryer.Query(query, tableName)
	if err != nil {
		return nil, fmt.Errorf("load field-view column guards for %q: %w", tableName, err)
	}
	defer rows.Close()

	guards := make([]fieldViewColumnGuard, 0)
	for rows.Next() {
		var guard fieldViewColumnGuard
		if err := rows.Scan(&guard.ColumnUID, &guard.ColumnName, &guard.LockReason, &guard.HideEverywhere, &guard.ClientDeliveryMode); err != nil {
			return nil, fmt.Errorf("scan field-view column guard for %q: %w", tableName, err)
		}
		guards = append(guards, guard)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate field-view column guards for %q: %w", tableName, err)
	}
	return guards, nil
}

func normalizeFieldViewColumns(
	guards []fieldViewColumnGuard,
	requested []CardVisibilityColumn,
) ([]CardVisibilityColumn, error) {
	if len(requested) != len(guards) {
		return nil, fmt.Errorf("field list must contain all %d dataset fields", len(guards))
	}

	guardByUID := make(map[int]fieldViewColumnGuard, len(guards))
	for _, guard := range guards {
		guardByUID[guard.ColumnUID] = guard
	}

	normalized := make([]CardVisibilityColumn, 0, len(requested))
	seen := make(map[int]bool, len(requested))
	visibleFieldCount := 0
	for index, column := range requested {
		guard, exists := guardByUID[column.ColumnUID]
		if !exists {
			return nil, fmt.Errorf("column_uid %d does not belong to the selected dataset", column.ColumnUID)
		}
		if seen[column.ColumnUID] {
			return nil, fmt.Errorf("column_uid %d appears more than once", column.ColumnUID)
		}
		seen[column.ColumnUID] = true
		// The conventional id is a required client transport key, not a mandatory
		// visual field. Keep it eligible for UI hiding even if older guard data
		// still describes its primary-key role.
		if guard.ColumnName == "id" {
			guard.LockReason = ""
		}
		if column.HideEverywhere && guard.LockReason != "" {
			return nil, fmt.Errorf(
				"field %q cannot be hidden everywhere: %s",
				guard.ColumnName,
				guard.LockReason,
			)
		}

		column.ColumnName = guard.ColumnName
		column.CoNumber = index + 1
		column.HideEverywhereLocked = guard.LockReason != ""
		column.HideEverywhereLockReason = guard.LockReason
		column.ClientDeliveryMode = normalizeClientDeliveryMode(column.ClientDeliveryMode)
		if column.ClientDeliveryMode == "" {
			return nil, fmt.Errorf("field %q has an invalid client delivery mode", guard.ColumnName)
		}
		column.ClientDeliveryModeLocked = guard.ColumnName == "id"
		if column.ClientDeliveryModeLocked && column.ClientDeliveryMode == "server_only" {
			return nil, fmt.Errorf("field %q is required as a client transport key", guard.ColumnName)
		}
		normalized = append(normalized, column)
		if !column.HideEverywhere {
			visibleFieldCount++
		}
	}
	if visibleFieldCount == 0 {
		return nil, fmt.Errorf("at least one dataset field must remain visible")
	}
	return normalized, nil
}

func publicTableColumnExists(db *sql.DB, tableName, columnName string) (bool, error) {
	var exists bool
	err := db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.columns
			WHERE table_schema = 'public'
			  AND table_name = $1
			  AND column_name = $2
		)
	`, tableName, columnName).Scan(&exists)
	return exists, err
}

// GetCardVisibilityHandler returns card visibility flags for all columns of a table.
// GET /api/card-visibility/{tableName}
func GetCardVisibilityHandler(w http.ResponseWriter, r *http.Request) {

	tableName := strings.TrimPrefix(r.URL.Path, "/api/card-visibility/")
	if tableName == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "table name is required")
		return
	}

	hasCardDetailIconKey, err := publicTableColumnExists(backend.Db, "system_column_details", "card_detail_icon_key")
	if err != nil {
		log.Printf("\033[31merror: [GetCardVisibilityHandler] card_detail_icon_key check failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error checking card detail icon metadata")
		return
	}

	cardDetailIconKeyExpr := `''::varchar AS card_detail_icon_key`
	if hasCardDetailIconKey {
		cardDetailIconKeyExpr = `COALESCE(scd.card_detail_icon_key, '') AS card_detail_icon_key`
	}
	hasCardDetailCapitalization, err := publicTableColumnExists(backend.Db, "system_column_details", "card_detail_capitalization")
	if err != nil {
		log.Printf("\033[31merror: [GetCardVisibilityHandler] card_detail_capitalization check failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error checking card detail capitalization metadata")
		return
	}
	cardDetailCapitalizationExpr := `TRUE AS card_detail_capitalization`
	if hasCardDetailCapitalization {
		cardDetailCapitalizationExpr = `COALESCE(scd.card_detail_capitalization, true) AS card_detail_capitalization`
	}

	query := fmt.Sprintf(`
		SELECT scd.column_uid, scd.column_name,
		       COALESCE(scd.co_number, 0)                  AS co_number,
		       COALESCE(scd.card_element, 'details')       AS card_element,
		       COALESCE(scd.card_detail_label_mode, 'label') AS card_detail_label_mode,
		       COALESCE(scd.card_detail_icon_svg, '')     AS card_detail_icon_svg,
		       %s,
		       %s,
		       public.resolve_card_label_visibility(scd.show_key_on_card, scd.card_element) AS show_key_on_card,
		       scd.show_key_on_card AS show_key_on_card_override, scd.card_links_clickable,
		       COALESCE(scd.show_value_on_card, true)      AS show_value_on_card,
		       COALESCE(scd.hide_everywhere, false)         AS hide_everywhere,
		       COALESCE(scd.client_delivery_mode, 'include') AS client_delivery_mode,
		       COALESCE(scd.hide_on_small_card, false)      AS hide_on_small_card,
		       COALESCE(scd.hide_false_null_on_sml_crd, false) AS hide_false_null_on_sml_crd,
		       COALESCE(scd.hide_false_null_on_big_crd, false) AS hide_false_null_on_big_crd,
		       COALESCE(scd.hide_on_bg_crd_if_not_own, false)  AS hide_on_bg_crd_if_not_own,
		       COALESCE(scd.hide_in_filter_panel, false)   AS hide_in_filter_panel
		FROM system_column_details scd
		JOIN system_db_tables sdt ON sdt.table_uid = scd.table_uid
		WHERE sdt.table_name = $1
		ORDER BY scd.co_number, scd.column_uid
	`, cardDetailIconKeyExpr, cardDetailCapitalizationExpr)

	cardDetailsLayout, presentation, err := loadCardVisibilityTableSettings(backend.Db, tableName)
	if err != nil {
		log.Printf("\033[31merror: [GetCardVisibilityHandler] table settings query for %q: %v\033[0m", tableName, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error fetching card settings")
		return
	}

	rows, err := backend.Db.Query(query, tableName)
	if err != nil {
		log.Printf("\033[31merror: [GetCardVisibilityHandler] query failed for table %q: %v\033[0m", tableName, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error fetching card visibility")
		return
	}
	defer rows.Close()

	var columns []CardVisibilityColumn
	for rows.Next() {
		var c CardVisibilityColumn
		if err := rows.Scan(
			&c.ColumnUID, &c.ColumnName, &c.CoNumber, &c.CardElement,
			&c.CardDetailLabelMode, &c.CardDetailIconSVG, &c.CardDetailIconKey,
			&c.CardDetailCapitalization,
			&c.ShowKeyOnCard, &c.ShowKeyOnCardOverride, &c.CardLinksClickable, &c.ShowValueOnCard, &c.HideEverywhere,
			&c.ClientDeliveryMode,
			&c.HideOnSmallCard, &c.HideFalseNullOnSmlCrd, &c.HideFalseNullOnBigCrd,
			&c.HideOnBgCrdIfNotOwn, &c.HideInFilterPanel,
		); err != nil {
			log.Printf("\033[31merror: [GetCardVisibilityHandler] scan failed: %v\033[0m", err)
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "error scanning column row")
			return
		}
		columns = append(columns, c)
	}
	if err := rows.Err(); err != nil {
		log.Printf("\033[31merror: [GetCardVisibilityHandler] row iteration failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error reading column rows")
		return
	}

	guards, err := loadFieldViewColumnGuards(backend.Db, tableName)
	if err != nil {
		log.Printf("\033[31merror: [GetCardVisibilityHandler] field guard query failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error checking field visibility constraints")
		return
	}
	guardByUID := make(map[int]fieldViewColumnGuard, len(guards))
	for _, guard := range guards {
		guardByUID[guard.ColumnUID] = guard
	}
	for index := range columns {
		guard := guardByUID[columns[index].ColumnUID]
		columns[index].HideEverywhereLocked = guard.LockReason != ""
		columns[index].HideEverywhereLockReason = guard.LockReason
		columns[index].ClientDeliveryMode = normalizeClientDeliveryMode(columns[index].ClientDeliveryMode)
		columns[index].ClientDeliveryModeLocked = guard.ColumnName == "id"
	}

	if columns == nil {
		columns = []CardVisibilityColumn{}
	}

	httpresponse.RespondWithJSON(w, http.StatusOK, CardVisibilityResponse{
		TableName:         tableName,
		CardDetailsLayout: normalizeCardDetailsLayout(cardDetailsLayout),
		CardStyleVariant:  presentation.CardStyleVariant,
		CardDetailColumns: presentation.CardDetailColumns,
		DatasetAppearance: presentation.DatasetAppearance.ForClient(store.RequestedAppearance(w, r)),
		Columns:           columns,
	})
}

// updateCardVisibilityRequest is the expected request body for UpdateCardVisibilityHandler.
type updateCardVisibilityRequest struct {
	SharedVersion     string          `json:"shared_version"`
	Version           string          `json:"version"`
	Scope             json.RawMessage `json:"scope"`
	CardDetailColumns json.RawMessage `json:"card_detail_columns"`
	fields            map[string]json.RawMessage
	TableName         string                   `json:"table_name"`
	CardDetailsLayout string                   `json:"card_details_layout"`
	CardStyleVariant  json.RawMessage          `json:"card_style_variant"`
	DatasetAppearance store.AppearanceResponse `json:"dataset_appearance"`
	Columns           []CardVisibilityColumn   `json:"columns"`
}

// scheduleCardVisibilitySchemaCacheInvalidation clears cached card metadata only
// after the surrounding request transaction has committed successfully. Between
// the card-settings write path and get-results metadata reads, this prevents an
// immediate refresh from repopulating the cache with pre-commit values.
func scheduleCardVisibilitySchemaCacheInvalidation(
	ctx context.Context,
	tableName string,
	invalidate func(string),
) {
	hook := func() {
		invalidate(tableName)
	}
	// Direct transaction callers must clear after their own successful commit.
	dbutils.RegisterAfterCommitHook(ctx, hook)
}

// UpdateCardVisibilityHandler batch-updates card visibility flags for a table.
// POST /api/card-visibility/update
func UpdateCardVisibilityHandler(w http.ResponseWriter, r *http.Request) {

	var req updateCardVisibilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := validateCardAppearanceAdapterFields(req.fields); err != nil {
		respondDatasetAppearanceError(w, err)
		return
	}

	if len(req.Scope) > 0 {
		updateDatasetCardPresentation(w, r, req)
		return
	}

	if req.TableName == "" || len(req.Columns) == 0 {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "table_name and columns are required")
		return
	}

	if _, err := decodeCardStyleVariantOverride(req.CardStyleVariant); err != nil {
		respondDatasetAppearanceError(w, &httpresponse.Refusal{Status: 400, LangKey: "dataset_appearance_invalid", Message: err.Error()})
		return
	}
	if _, err := decodeCardDetailColumnsOverride(req.CardDetailColumns); err != nil {
		respondDatasetAppearanceError(w, &httpresponse.Refusal{Status: 400, LangKey: "dataset_appearance_invalid", Message: err.Error()})
		return
	}
	if (len(req.CardStyleVariant) > 0 || len(req.CardDetailColumns) > 0) && (req.Version == "" || req.SharedVersion == "") {
		respondDatasetAppearanceError(w, store.ErrDatasetAppearanceConflict)
		return
	}
	// Success must wait for commit and every cache-invalidation hook, including
	// saves that also write dataset presentation before the column flags.
	if err := httpresponse.EnableCommitBuffer(w); err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	tx, ok := dbutils.RequireTx(r.Context())
	if !ok {
		log.Printf("\033[31merror: [UpdateCardVisibilityHandler] failed to acquire transaction\033[0m")
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "transaction start failed")
		return
	}

	var presentation *DatasetCardPresentation
	if len(req.CardStyleVariant) > 0 || len(req.CardDetailColumns) > 0 {
		scoped := req
		scoped.Scope = json.RawMessage(`"dataset_presentation"`)
		scoped.fields = map[string]json.RawMessage{}
		update, err := decodeDatasetCardPresentation(scoped)
		if err != nil {
			respondDatasetAppearanceError(w, &httpresponse.Refusal{Status: 400, LangKey: "dataset_appearance_invalid", Message: err.Error()})
			return
		}
		result, err := persistDatasetCardPresentation(r.Context(), tx, update, dtt_1_row_read.InvalidateSchemaCache)
		if err != nil {
			respondDatasetAppearanceError(w, err)
			return
		}
		result.DatasetAppearance = result.DatasetAppearance.ForClient(store.RequestedAppearance(w, r))
		presentation = &result
	}
	guards, err := loadFieldViewColumnGuards(tx, req.TableName, true)
	if err != nil {
		log.Printf("\033[31merror: [UpdateCardVisibilityHandler] field guard query failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error checking field visibility constraints")
		return
	}
	normalizedColumns, err := normalizeFieldViewColumns(guards, req.Columns)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Columns = normalizedColumns

	hasCardDetailIconKey, err := publicTableColumnExists(backend.Db, "system_column_details", "card_detail_icon_key")
	if err != nil {
		log.Printf("\033[31merror: [UpdateCardVisibilityHandler] card_detail_icon_key check failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error checking card detail icon metadata")
		return
	}
	hasCardDetailCapitalization, err := publicTableColumnExists(backend.Db, "system_column_details", "card_detail_capitalization")
	if err != nil {
		log.Printf("\033[31merror: [UpdateCardVisibilityHandler] card_detail_capitalization check failed: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error checking card detail capitalization metadata")
		return
	}

	if strings.TrimSpace(req.CardDetailsLayout) != "" {
		if _, err := tx.Exec(`
			UPDATE system_db_tables
			SET card_details_layout = $1
			WHERE table_name = $2
		`, normalizeCardDetailsLayout(req.CardDetailsLayout), req.TableName); err != nil {
			log.Printf("\033[31merror: [UpdateCardVisibilityHandler] layout update for table %q: %v\033[0m", req.TableName, err)
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "error updating card detail layout")
			return
		}
	}

	for _, col := range req.Columns {
		updateQuery := buildCardVisibilityUpdateQuery(hasCardDetailIconKey, hasCardDetailCapitalization)
		updateArgs := buildCardVisibilityUpdateArgs(col, hasCardDetailIconKey, hasCardDetailCapitalization)
		_, err := tx.Exec(updateQuery, updateArgs...)
		if err != nil {
			log.Printf("\033[31merror: [UpdateCardVisibilityHandler] update for column_uid %d: %v\033[0m", col.ColumnUID, err)
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "error updating column settings")
			return
		}
		result, err := tx.Exec(
			updateFieldViewColumnOrderQuery,
			col.CoNumber,
			col.ColumnUID,
			req.TableName,
		)
		if err != nil {
			log.Printf("\033[31merror: [UpdateCardVisibilityHandler] order update for column_uid %d: %v\033[0m", col.ColumnUID, err)
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "error updating field order")
			return
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil || rowsAffected != 1 {
			log.Printf("\033[31merror: [UpdateCardVisibilityHandler] order update count for column_uid %d: rows=%d err=%v\033[0m", col.ColumnUID, rowsAffected, err)
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "field order update did not match one field")
			return
		}
	}

	// The lazy request transaction commits after this handler returns. Clearing
	// the cache before that commit lets a fast client refresh cache the old row
	// again for five minutes, so schedule invalidation for successful commit.
	visibilityChanged := false
	for _, guard := range guards {
		for _, column := range req.Columns {
			if column.ColumnUID == guard.ColumnUID &&
				(column.HideEverywhere != guard.HideEverywhere || column.ClientDeliveryMode != guard.ClientDeliveryMode) {
				visibilityChanged = true
			}
		}
	}
	if visibilityChanged {
		if err := runtime_grant_mutations.ScheduleColumnVisibilityCacheInvalidation(r.Context(), req.TableName); err != nil {
			httpresponse.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		scheduleCardVisibilitySchemaCacheInvalidation(r.Context(), req.TableName, dtt_1_row_read.InvalidateSchemaCache)
	}

	httpresponse.RespondWithJSON(w, http.StatusOK, map[string]any{
		"dataset_presentation": presentation,
		"status":               "ok",
		"message":              "Card visibility settings saved",
	})
}

func buildCardVisibilityUpdateQuery(includeIconKey, includeCapitalization bool) string {
	placeholder := 1
	setClauses := []string{}
	addSetClause := func(columnName string) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", columnName, placeholder))
		placeholder++
	}

	addSetClause("card_element")
	addSetClause("card_detail_label_mode")
	addSetClause("card_detail_icon_svg")
	if includeIconKey {
		addSetClause("card_detail_icon_key")
	}
	if includeCapitalization {
		addSetClause("card_detail_capitalization")
	}
	setClauses = append(setClauses, fmt.Sprintf(
		"show_key_on_card = CASE WHEN $%d THEN $%d::boolean ELSE show_key_on_card END",
		placeholder, placeholder+1,
	))
	placeholder += 2
	addSetClause("show_value_on_card")
	addSetClause("hide_everywhere")
	addSetClause("client_delivery_mode")
	addSetClause("hide_on_small_card")
	addSetClause("hide_false_null_on_sml_crd")
	addSetClause("hide_false_null_on_big_crd")
	addSetClause("hide_on_bg_crd_if_not_own")
	addSetClause("hide_in_filter_panel")
	setClauses = append(setClauses, fmt.Sprintf(
		"card_links_clickable = CASE WHEN $%d THEN $%d::boolean ELSE card_links_clickable END",
		placeholder, placeholder+1,
	))
	placeholder += 2

	return fmt.Sprintf(`
		UPDATE system_column_details
		SET %s,
		    updated = now()
		WHERE column_uid = $%d
	`, strings.Join(setClauses, ",\n		    "), placeholder)
}

func buildCardVisibilityUpdateArgs(col CardVisibilityColumn, includeIconKey, includeCapitalization bool) []interface{} {
	args := []interface{}{}
	args = append(args,
		col.CardElement,
		normalizeCardDetailLabelMode(col.CardDetailLabelMode),
		strings.TrimSpace(col.CardDetailIconSVG),
	)
	if includeIconKey {
		args = append(args, normalizeNullableCardDetailIconKey(col.CardDetailIconKey))
	}
	if includeCapitalization {
		args = append(args, col.CardDetailCapitalization)
	}
	labelProvided, labelOverride := cardLabelVisibilityOverrideForWrite(col)
	args = append(args,
		labelProvided, labelOverride,
		col.ShowValueOnCard,
		col.HideEverywhere,
		normalizeClientDeliveryMode(col.ClientDeliveryMode),
		col.HideOnSmallCard,
		col.HideFalseNullOnSmlCrd,
		col.HideFalseNullOnBigCrd,
		col.HideOnBgCrdIfNotOwn,
		col.HideInFilterPanel,
		col.cardLinksClickableProvided, col.CardLinksClickable,
		col.ColumnUID,
	)
	return args
}

func normalizeClientDeliveryMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "include":
		return "include"
	case "server_only":
		return "server_only"
	default:
		return ""
	}
}

func normalizeCardDetailLabelMode(labelMode string) string {
	switch strings.ToLower(strings.TrimSpace(labelMode)) {
	case "icon", "both":
		return strings.ToLower(strings.TrimSpace(labelMode))
	default:
		return "label"
	}
}

func normalizeCardDetailIconKey(iconKey string) string {
	normalized := strings.ToLower(strings.TrimSpace(iconKey))
	if normalized == "" || len(normalized) > 64 {
		return ""
	}
	for _, char := range normalized {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '_' || char == '-' {
			continue
		}
		return ""
	}
	return normalized
}

func normalizeNullableCardDetailIconKey(iconKey string) sql.NullString {
	normalized := normalizeCardDetailIconKey(iconKey)
	if normalized == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: normalized, Valid: true}
}

func normalizeCardDetailsLayout(layout string) string {
	switch strings.ToLower(strings.TrimSpace(layout)) {
	case "single_line":
		return "single_line"
	case "stacked":
		return "stacked"
	case "inline":
		return "inline"
	case "conditional_multiline", "multiline":
		return defaultCardDetailsLayout
	default:
		return defaultCardDetailsLayout
	}
}

// An absent request member preserves the override; explicit null clears it.
func decodeCardStyleVariantOverride(raw json.RawMessage) (*string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var value *string
	if err := json.Unmarshal(raw, &value); err != nil || (value != nil && *value != "standard" && *value != "modern") {
		return nil, fmt.Errorf("card_style_variant must be null, standard or modern")
	}
	return value, nil
}
