// get_results_metadata.go
// Fetches table and column metadata required by the get-results handler.
// Bridges the database schema tables and the get-results query builder.
// Exists to load column permissions, user display settings, and data-type info before query execution.
package dtt_1_row_read

import (
	"database/sql"
	backend "easelect/backend/core_components"
	"easelect/backend/core_components/middlewares"
	"fmt"
	"log"
	"strings"

	"easelect/backend/core_components/dbutils"
	dtt_models "easelect/backend/core_components/dynamic_table_tools/dtt_models"
)

// fetchUserSelectableColumns hakee sarakkeet, joihin CURRENT_USER:lla on SELECT-oikeus.
func fetchUserSelectableColumns(db dbutils.Querier, tableName string) ([]string, error) {
	query := `
		SELECT column_name
		FROM information_schema.column_privileges
		WHERE table_name = $1
		  AND privilege_type = 'SELECT'
		  AND grantee = current_user
	`
	rows, err := db.Query(query, tableName)
	if err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "fetchUserSelectableColumns", tableName))
		return nil, err
	}
	defer rows.Close()

	var columns []string
	for rows.Next() {
		var colName string
		if err := rows.Scan(&colName); err != nil {
			log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "fetchUserSelectableColumns", tableName))
			continue
		}
		columns = append(columns, colName)
	}
	if err := rows.Err(); err != nil {
		log.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "fetchUserSelectableColumns", tableName))
		return nil, err
	}
	return columns, nil
}

func columnExistsInTable(db dbutils.Querier, tableName, columnName string) (bool, error) {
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

func normalizeCardDetailLabelMode(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "icon":
		return "icon"
	case "both":
		return "both"
	default:
		return "label"
	}
}

func normalizeCardDetailsLayout(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "single_line":
		return "single_line"
	case "stacked":
		return "stacked"
	case "inline":
		return "inline"
	case "conditional_multiline", "multiline":
		return "conditional_multiline"
	default:
		return "conditional_multiline"
	}
}

// fetchUserColumnSettingsOrDefaults resolves personal > group > site > metadata
// defaults for one stable view key. GetResults still intersects these preferences
// with real SELECT rights, so hiding a field is never treated as authorization.
func fetchUserColumnSettingsOrDefaults(userID int, tableName, viewKey string, db dbutils.Querier) ([]UserColumnSetting, error) {
	var tableUID int
	if err := db.QueryRow(`SELECT table_uid FROM system_db_tables WHERE table_name = $1`, tableName).Scan(&tableUID); err != nil {
		return nil, err
	}
	var assignedFieldSetID int64
	assignmentErr := sql.ErrNoRows
	if resultsViewUsesFieldSetAssignment(viewKey) {
		preferenceUser := personalFieldSetAssignmentUser(userID)
		assignmentErr = db.QueryRow(`
			SELECT assignments.field_set_id
			FROM public.system_view_field_set_assignments AS assignments
			JOIN public.system_table_views AS views ON views.id = assignments.view_id
			WHERE assignments.table_uid = $1 AND views.view_key = $2
			  AND (
			      assignments.user_id = $3
			      OR (
			          assignments.group_id IS NOT NULL
			          AND EXISTS (
			              SELECT 1
			              FROM public.system_user_group_memberships AS memberships
			              WHERE memberships.user_id = $3
			                AND memberships.group_id = assignments.group_id
			          )
			      )
			      OR (assignments.user_id IS NULL AND assignments.group_id IS NULL)
			  )
			ORDER BY
			  CASE
			      WHEN assignments.user_id IS NOT NULL THEN 3
			      WHEN assignments.group_id IS NOT NULL THEN 2
			      ELSE 1
			  END DESC,
			  assignments.group_priority DESC,
			  assignments.group_id ASC NULLS LAST,
			  assignments.field_set_id ASC
			LIMIT 1`, tableUID, viewKey, preferenceUser).Scan(&assignedFieldSetID)
	}
	if assignmentErr != nil && assignmentErr != sql.ErrNoRows {
		return nil, assignmentErr
	}
	if assignmentErr == nil {
		return fetchAssignedFieldSetColumnSettings(assignedFieldSetID, db, viewKey)
	}
	return fetchMetadataColumnSettings(tableUID, tableName, viewKey, db)
}

// These readers also supply the read-only compatibility baseline; they bypass
// request caches and never use installation-global database handles.
func fetchAssignedFieldSetColumnSettings(assignedFieldSetID int64, db dbutils.Querier, projection ...string) ([]UserColumnSetting, error) {
	viewKey := "article_view"
	if len(projection) > 0 {
		viewKey = projection[0]
	}
	// Row-to-JSON also lets the read-only baseline inspect a pre-upgrade schema.
	// A bundle's NULL width becomes automatic (zero on the legacy wire), never
	// another presentation's width. Legacy collections retain their old width.
	rows, queryErr := db.Query(`
		SELECT details.column_name, members.sort_order,
		       COALESCE(CASE WHEN jsonb_typeof(to_jsonb(members)->'presentation_values')='object'
		         THEN (to_jsonb(members)->'presentation_values'->$2->>'width_px')::integer
		         ELSE members.column_width_px END, 0), false
		FROM public.system_column_field_set_members AS members
		JOIN public.system_column_details AS details ON details.column_uid = members.column_uid
		WHERE members.field_set_id = $1
		  AND COALESCE((to_jsonb(members)->'presentation_values'->$2->>'visible')::boolean,true)
		  AND COALESCE(details.hide_everywhere, false) = false
		  AND COALESCE(details.client_delivery_mode, 'include') = 'include'
		ORDER BY members.sort_order`, assignedFieldSetID, viewKey)
	if queryErr != nil {
		return nil, queryErr
	}
	defer rows.Close()
	results := []UserColumnSetting{}
	for rows.Next() {
		var setting UserColumnSetting
		if scanErr := rows.Scan(&setting.ColumnName, &setting.SortOrder, &setting.ColumnWidth, &setting.IsHidden); scanErr != nil {
			return nil, scanErr
		}
		results = append(results, setting)
	}
	return results, rows.Err()
}

func fetchMetadataColumnSettings(tableUID int, tableName, viewKey string, db dbutils.Querier) ([]UserColumnSetting, error) {
	queryDefaults := `
		SELECT details.column_name, COALESCE(details.co_number, details.column_uid), 0, false
		FROM public.system_column_details AS details
		WHERE details.table_uid = $1
		  AND COALESCE(details.hide_everywhere, false) = false
		  AND COALESCE(details.client_delivery_mode, 'include') = 'include'`
	if viewKey == "card" {
		queryDefaults += ` AND COALESCE(details.hide_on_small_card, false) = false`
	}
	queryDefaults += ` ORDER BY details.co_number NULLS LAST, details.column_uid`
	rows, err := db.Query(queryDefaults, tableUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := []UserColumnSetting{}
	for rows.Next() {
		var setting UserColumnSetting
		if scanErr := rows.Scan(&setting.ColumnName, &setting.SortOrder, &setting.ColumnWidth, &setting.IsHidden); scanErr != nil {
			return nil, scanErr
		}
		results = append(results, setting)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(results) > 0 {
		return results, nil
	}
	return fetchInformationSchemaColumnDefaults(tableName, db)
}

// Every registered view, including article_view, resolves its own field set.
// GetResults still intersects that presentation choice with row/column permissions.
func resultsViewUsesFieldSetAssignment(viewKey string) bool {
	return true
}

func personalFieldSetAssignmentUser(userID int) sql.NullInt64 {
	if userID <= 1 {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(userID), Valid: true}
}

func fetchInformationSchemaColumnDefaults(tableName string, db dbutils.Querier) ([]UserColumnSetting, error) {
	rows, err := db.Query(`
		SELECT column_name, ordinal_position, 0, false
		FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1
		ORDER BY ordinal_position`, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := []UserColumnSetting{}
	for rows.Next() {
		var setting UserColumnSetting
		if err := rows.Scan(&setting.ColumnName, &setting.SortOrder, &setting.ColumnWidth, &setting.IsHidden); err != nil {
			return nil, err
		}
		results = append(results, setting)
	}
	return results, rows.Err()
}

const columnTypeForeignKeysSQL = `(
            SELECT
                kcu.column_name,
                ccu.table_name AS foreign_table_name,
                ccu.column_name AS foreign_column_name
            FROM
                information_schema.table_constraints AS tc
            JOIN information_schema.key_column_usage AS kcu
                ON tc.constraint_name = kcu.constraint_name
                AND tc.table_schema = kcu.table_schema
            JOIN information_schema.constraint_column_usage AS ccu
                ON ccu.constraint_name = tc.constraint_name
                AND ccu.table_schema = tc.table_schema
            WHERE tc.constraint_type = 'FOREIGN KEY'
              AND tc.table_name = $1
              AND tc.table_schema = 'public'
        )`

// getColumnDataTypesWithFK hakee sarakkeen data_type sekä FK-tiedot (jos niitä on).
func getColumnDataTypesWithFK(tableName string, db dbutils.Querier) (map[string]interface{}, error) {
	return readColumnDataTypesWithFK(tableName, db, "", columnTypeForeignKeysSQL)
}

// key_column_usage.ordinal_position is the position in the source constraint's
// conkey. The same position in confkey names the actual target of a composite FK.
const incomingForeignKeyCandidatesSQL = `
    SELECT source_key.column_name, target.relname AS foreign_table_name,
           target_column.attname AS foreign_column_name, cardinality(fk.conkey) AS key_width
    FROM information_schema.table_constraints AS tc
    JOIN information_schema.key_column_usage AS source_key
      USING (constraint_schema, constraint_name, table_schema, table_name)
    JOIN pg_catalog.pg_constraint AS fk
      ON fk.conrelid = pg_catalog.to_regclass(pg_catalog.format('%I.%I', 'public', $1::text))
     AND fk.conname = tc.constraint_name AND fk.contype = 'f'
    JOIN pg_catalog.pg_class AS target ON target.oid = fk.confrelid
    JOIN pg_catalog.pg_attribute AS target_column
      ON target_column.attrelid = target.oid
     AND target_column.attnum = fk.confkey[source_key.ordinal_position]
    WHERE tc.table_schema = 'public' AND tc.table_name = $1 AND tc.constraint_type = 'FOREIGN KEY'
      AND target.relnamespace = 'public'::pg_catalog.regnamespace
      -- Match information_schema.constraint_column_usage's target visibility.
      AND pg_catalog.pg_has_role(target.relowner, 'USAGE')`

// Incoming metadata can display one target per field. Prefer a key that needs
// the fewest fields, then stable target names. Identical targets are equivalent.
const incomingForeignKeysCTE = `WITH related_foreign_keys AS MATERIALIZED (
    SELECT DISTINCT ON (column_name COLLATE "C") column_name, foreign_table_name, foreign_column_name
    FROM (` + incomingForeignKeyCandidatesSQL + `) AS candidates
    ORDER BY column_name COLLATE "C", key_width, foreign_table_name COLLATE "C", foreign_column_name COLLATE "C"
)`

func getIncomingRelatedColumnDataTypes(tableName string, db dbutils.Querier) (map[string]interface{}, error) {
	return readColumnDataTypesWithFK(tableName, db, incomingForeignKeysCTE, "related_foreign_keys")
}

func readColumnDataTypesWithFK(tableName string, db dbutils.Querier, fkCTE, fkSource string) (map[string]interface{}, error) {
	hasCardDetailIconSVG, err := columnExistsInTable(db, "system_column_details", "card_detail_icon_svg")
	if err != nil {
		return nil, fmt.Errorf("getColumnDataTypesWithFK: checking card_detail_icon_svg column failed: %v", err)
	}
	hasCardDetailIconKey, err := columnExistsInTable(db, "system_column_details", "card_detail_icon_key")
	if err != nil {
		return nil, fmt.Errorf("getColumnDataTypesWithFK: checking card_detail_icon_key column failed: %v", err)
	}
	hasCardDetailLabelMode, err := columnExistsInTable(db, "system_column_details", "card_detail_label_mode")
	if err != nil {
		return nil, fmt.Errorf("getColumnDataTypesWithFK: checking card_detail_label_mode column failed: %v", err)
	}
	hasCardDetailCapitalization, err := columnExistsInTable(db, "system_column_details", "card_detail_capitalization")
	if err != nil {
		return nil, fmt.Errorf("getColumnDataTypesWithFK: checking card_detail_capitalization column failed: %v", err)
	}

	cardDetailIconExpr := `''::text AS card_detail_icon_svg`
	if hasCardDetailIconSVG {
		cardDetailIconExpr = `COALESCE(scd.card_detail_icon_svg, '') AS card_detail_icon_svg`
	}

	cardDetailIconKeyExpr := `''::varchar AS card_detail_icon_key`
	if hasCardDetailIconKey {
		cardDetailIconKeyExpr = `COALESCE(scd.card_detail_icon_key, '') AS card_detail_icon_key`
	}

	cardDetailLabelModeExpr := `'label'::varchar AS card_detail_label_mode`
	if hasCardDetailLabelMode {
		cardDetailLabelModeExpr = `COALESCE(scd.card_detail_label_mode, 'label') AS card_detail_label_mode`
	}
	// Maintenance readers may still serve a schema predating column overrides.
	hasCardLinks, err := columnExistsInTable(db, "system_column_details", "card_links_clickable")
	if err != nil {
		return nil, fmt.Errorf("checking card link metadata: %w", err)
	}
	cardLinksExpr := "NULL::boolean AS card_links_clickable"
	if hasCardLinks {
		cardLinksExpr = "scd.card_links_clickable"
	}
	// Sort-menu membership is nullable: a missing schema column, missing row or
	// SQL NULL must stay JSON null so the browser does not invent a sort slot.
	hasScoNumber, err := columnExistsInTable(db, "system_column_details", "sco_number")
	if err != nil {
		return nil, fmt.Errorf("checking sort-column metadata: %w", err)
	}
	scoNumberExpr := "NULL::integer AS sco_number"
	if hasScoNumber {
		scoNumberExpr = "scd.sco_number"
	}
	cardDetailCapitalizationExpr := `TRUE AS card_detail_capitalization`
	if hasCardDetailCapitalization {
		cardDetailCapitalizationExpr = `COALESCE(scd.card_detail_capitalization, true) AS card_detail_capitalization`
	}

	query := fmt.Sprintf(`%s
        SELECT
            c.column_name,
            CASE
                WHEN c.data_type = 'numeric' THEN COALESCE(
                    pg_catalog.format_type(type_column.atttypid, type_column.atttypmod),
                    c.data_type
                )
                ELSE c.data_type
            END AS data_type,
            fk_info.foreign_table_name,
            fk_info.foreign_column_name,
            COALESCE(scd.card_element, '') AS card_element,
            public.resolve_card_label_visibility(scd.show_key_on_card, scd.card_element) AS show_key_on_card,
            COALESCE(scd.show_value_on_card, false) AS show_value_on_card,
            COALESCE(scd.hide_in_filter_panel, false) AS hide_in_filter_panel,
            COALESCE(scd.hide_everywhere, false) AS hide_everywhere,
            COALESCE(scd.hide_on_small_card, false) AS hide_on_small_card,
            COALESCE(scd.hide_false_null_on_sml_crd, false) AS hide_false_null_on_sml_crd,
            COALESCE(scd.hide_false_null_on_big_crd, false) AS hide_false_null_on_big_crd,
            COALESCE(scd.hide_on_bg_crd_if_not_own, false) AS hide_on_bg_crd_if_not_own,
            COALESCE(scd.co_number, 0) AS co_number,
            COALESCE(scd.fco_number, scd.co_number, 0) AS fco_number,
            COALESCE(scd.is_multilingual, false) AS is_multilingual,
            COALESCE(scd.editable_in_ui, false) AS editable_in_ui,
            %s,
            %s,
            %s,
            %s,
            %s,
            %s
        FROM information_schema.columns c
        LEFT JOIN pg_catalog.pg_namespace type_schema
          ON type_schema.nspname = c.table_schema
        LEFT JOIN pg_catalog.pg_class type_table
          ON type_table.relnamespace = type_schema.oid
          AND type_table.relname = c.table_name
        LEFT JOIN pg_catalog.pg_attribute type_column
          ON type_column.attrelid = type_table.oid
          AND type_column.attname = c.column_name
          AND type_column.attnum > 0
          AND NOT type_column.attisdropped
        LEFT JOIN %s AS fk_info
          ON c.column_name = fk_info.column_name
          AND c.table_name = $1
          AND c.table_schema = 'public'
        LEFT JOIN system_column_details scd
          ON scd.column_name = c.column_name
          AND scd.table_uid = (
               SELECT table_uid
               FROM system_db_tables
               WHERE table_name = $1
          )
        WHERE c.table_name = $1
          AND c.table_schema = 'public'
		  AND COALESCE(scd.hide_everywhere, false) = false
		  AND COALESCE(scd.client_delivery_mode, 'include') = 'include'
		  AND c.column_name NOT IN ('embedding_vector', 'search_vector_simple')
		  AND `+dbutils.NotEmbeddingHelperColumn("c.column_name", "(SELECT named.table_uid FROM system_db_tables named WHERE named.table_name = $1)")+`
    `, fkCTE, cardDetailIconExpr, cardDetailIconKeyExpr, cardDetailCapitalizationExpr, cardDetailLabelModeExpr, cardLinksExpr, scoNumberExpr, fkSource)
	rows, err := db.Query(query, tableName)
	if err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "getColumnDataTypesWithFK", tableName))
		return nil, fmt.Errorf("getColumnDataTypesWithFK: %v", err)
	}
	defer rows.Close()

	data_types := make(map[string]interface{})
	for rows.Next() {
		var columnName, dataType string
		var foreignTableName, foreignColumnName sql.NullString
		var cardElement string
		var showKeyOnCard, showValueOnCard, hideInFilterPanel, hideEverywhere bool
		var hideOnSmallCard, hideFalseNullOnSmlCrd, hideFalseNullOnBigCrd, hideOnBgCrdIfNotOwn bool
		var coNumber int
		var fcoNumber int
		var isMultilingual bool
		var editableInUI bool
		var cardDetailIconSVG string
		var cardDetailIconKey string
		var cardDetailCapitalization bool
		var cardDetailLabelMode string
		var cardLinksClickable *bool
		var scoNumber sql.NullInt64

		if err := rows.Scan(
			&columnName,
			&dataType,
			&foreignTableName,
			&foreignColumnName,
			&cardElement,
			&showKeyOnCard,
			&showValueOnCard,
			&hideInFilterPanel,
			&hideEverywhere,
			&hideOnSmallCard,
			&hideFalseNullOnSmlCrd,
			&hideFalseNullOnBigCrd,
			&hideOnBgCrdIfNotOwn,
			&coNumber,
			&fcoNumber,
			&isMultilingual,
			&editableInUI,
			&cardDetailIconSVG,
			&cardDetailIconKey,
			&cardDetailCapitalization,
			&cardDetailLabelMode, &cardLinksClickable,
			&scoNumber,
		); err != nil {
			fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "getColumnDataTypesWithFK", tableName))
			return nil, fmt.Errorf("getColumnDataTypesWithFK: %v", err)
		}

		columnInfo := buildColumnDescription(map[string]interface{}{
			"data_type":                  dataType,
			"card_element":               cardElement,
			"show_key_on_card":           showKeyOnCard,
			"show_value_on_card":         showValueOnCard,
			"hide_in_filter_panel":       hideInFilterPanel,
			"hide_everywhere":            hideEverywhere,
			"hide_on_small_card":         hideOnSmallCard,
			"hide_false_null_on_sml_crd": hideFalseNullOnSmlCrd,
			"hide_false_null_on_big_crd": hideFalseNullOnBigCrd,
			"hide_on_bg_crd_if_not_own":  hideOnBgCrdIfNotOwn,
			"co_number":                  coNumber,
			"fco_number":                 fcoNumber,
			"is_multilingual":            isMultilingual,
			"editable_in_ui":             editableInUI,
			"card_detail_icon_svg":       cardDetailIconSVG,
			"card_detail_icon_key":       cardDetailIconKey,
			"card_detail_capitalization": cardDetailCapitalization,
			"card_links_clickable":       cardLinksClickable,
			"card_detail_label_mode":     normalizeCardDetailLabelMode(cardDetailLabelMode),
			"sco_number":                 columnSortOrderValue(scoNumber),
		})
		if foreignTableName.Valid && foreignColumnName.Valid {
			columnInfo["foreign_table"] = foreignTableName.String
			columnInfo["foreign_column"] = foreignColumnName.String
		}

		data_types[columnName] = columnInfo
	}
	if err := rows.Err(); err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", middlewares.AppLogSearchError(err, "getColumnDataTypesWithFK", tableName))
		return nil, fmt.Errorf("getColumnDataTypesWithFK, rows error: %v", err)
	}

	data_types = enrichServiceCatalogModerationDataTypes(tableName, data_types)

	fmt.Printf("\033[36m[getColumnDataTypesWithFK] column data for table '%s' loaded successfully.\033[0m\n", tableName)
	return data_types, nil
}

// columnSortOrderValue publishes a plain int or JSON null. A typed nil or the
// raw sql.NullInt64 would leak a driver shape the sort menu cannot read.
func columnSortOrderValue(scoNumber sql.NullInt64) interface{} {
	if !scoNumber.Valid {
		return nil
	}
	return int(scoNumber.Int64)
}

func fetchTableReadMeta(db dbutils.Querier, tableName string) (dtt_models.TableReadMeta, error) {
	meta := dtt_models.TableReadMeta{
		CardDetailsLayout: "conditional_multiline",
	}

	hasCardDetailsLayout, err := columnExistsInTable(db, "system_db_tables", "card_details_layout")
	if err != nil {
		return meta, fmt.Errorf("fetchTableReadMeta: checking card_details_layout column failed: %v", err)
	}
	hasDefaultView, err := columnExistsInTable(db, "system_db_tables", "default_view_id")
	if err != nil {
		return meta, fmt.Errorf("fetchTableReadMeta: checking default_view_id column failed: %v", err)
	}
	if !hasCardDetailsLayout && !hasDefaultView {
		return meta, nil
	}

	cardDetailsLayoutExpr := `'conditional_multiline'::varchar AS card_details_layout`
	if hasCardDetailsLayout {
		cardDetailsLayoutExpr = `COALESCE(card_details_layout, 'conditional_multiline') AS card_details_layout`
	}

	cardStyleVariantExpr := `(SELECT overrides->>'shared.card_style_variant' FROM public.system_dataset_appearance WHERE table_uid=system_db_tables.table_uid)`
	cardDetailColumnsExpr := `(SELECT (overrides->>'shared.card_detail_columns')::integer FROM public.system_dataset_appearance WHERE table_uid=system_db_tables.table_uid)`
	defaultViewExpr := `NULL::varchar AS default_view_name`
	if hasDefaultView {
		defaultViewExpr = `(SELECT name FROM system_table_views WHERE id = system_db_tables.default_view_id) AS default_view_name`
	}

	var defaultView *string
	var layout sql.NullString
	var styleVariant *string
	var detailColumns *int
	metadataDB := db
	if backend.Db != nil {
		metadataDB = dbutils.ReadBudgetFallback(db, backend.Db)
	}
	err = metadataDB.QueryRow(fmt.Sprintf(`
		SELECT %s, %s, %s, %s, COALESCE(fk_display_column, ''), filterbar_visible_by_default
		FROM system_db_tables
		WHERE table_name = $1
		LIMIT 1
	`, cardDetailsLayoutExpr, cardStyleVariantExpr, cardDetailColumnsExpr, defaultViewExpr), tableName).Scan(&layout, &styleVariant, &detailColumns, &defaultView, &meta.FKDisplayColumn, &meta.FilterbarVisibleByDefault)
	if err == sql.ErrNoRows {
		return meta, nil
	}
	if err != nil {
		return meta, err
	}

	meta.DefaultViewName = defaultView
	meta.CardDetailsLayout = normalizeCardDetailsLayout(layout.String)
	meta.CardStyleVariant = styleVariant
	meta.CardDetailColumns = detailColumns
	return meta, nil
}

// buildColumnsByName on apufunktio, joka luo "colName -> ColumnInfo"
func buildColumnsByName(colsMap map[int]dtt_models.ColumnInfo) map[string]dtt_models.ColumnInfo {
	byName := make(map[string]dtt_models.ColumnInfo)
	for _, ci := range colsMap {
		byName[ci.ColumnName] = ci
	}
	return byName
}
