// add_row_columns.go
// Fetches column metadata for the add-row form, filtering out system columns.
// Bridges the system_column_details table and the frontend new-row form renderer.
// Exists to provide column and relationship metadata needed to render add-row forms.

package dtt_1_row_create

import (
	"database/sql"
	"easelect/backend/core_components/httpresponse"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	backend "easelect/backend/core_components"
	dtt_models "easelect/backend/core_components/dynamic_table_tools/dtt_models"
)

const addRowColumnsWithTypesQuery = `
    WITH selected_table AS (
        SELECT table_uid, table_name
        FROM system_db_tables
        WHERE table_uid = $1
    ), fk_info AS (
        SELECT
            source_column.attname AS column_name,
            source_table.relname AS column_table_name,
            foreign_schema.nspname AS foreign_table_schema,
            foreign_table.relname AS foreign_table_name,
            CASE WHEN cardinality(constraint_info.conkey)>1 THEN ''
                ELSE foreign_column.attname END AS foreign_column_name
        FROM selected_table selected
        JOIN pg_catalog.pg_namespace source_schema
            ON source_schema.nspname = $2
        JOIN pg_catalog.pg_class source_table
            ON source_table.relnamespace = source_schema.oid
            AND source_table.relname = selected.table_name
        JOIN pg_catalog.pg_constraint constraint_info
            ON constraint_info.conrelid = source_table.oid
            AND constraint_info.contype = 'f'
        JOIN pg_catalog.pg_class foreign_table
            ON foreign_table.oid = constraint_info.confrelid
        JOIN pg_catalog.pg_namespace foreign_schema
            ON foreign_schema.oid = foreign_table.relnamespace
        CROSS JOIN LATERAL unnest(constraint_info.conkey)
            WITH ORDINALITY AS source_key(attnum, key_order)
        JOIN LATERAL unnest(constraint_info.confkey)
            WITH ORDINALITY AS foreign_key(attnum, key_order)
            ON foreign_key.key_order = source_key.key_order
        JOIN pg_catalog.pg_attribute source_column
            ON source_column.attrelid = source_table.oid
            AND source_column.attnum = source_key.attnum
        JOIN pg_catalog.pg_attribute foreign_column
            ON foreign_column.attrelid = foreign_table.oid
            AND foreign_column.attnum = foreign_key.attnum
    )
    SELECT
        c.column_name,
        CASE
            WHEN c.data_type = 'numeric' THEN COALESCE(
                pg_catalog.format_type(type_column.atttypid, type_column.atttypmod),
                c.data_type
            )
            ELSE c.data_type
        END AS data_type,
        c.is_nullable,
        c.column_default,
        c.is_identity,
        c.generation_expression,
        fk_info.foreign_table_schema,
        fk_info.foreign_table_name,
        fk_info.foreign_column_name,
        c.udt_name,
		fk_rel.insert_new_target_with_source,
		fk_rel.insert_new_source_with_target,
		fk_rel.source_insert_specs,
		fk_rel.target_insert_specs,
		scd.insertable,
		COALESCE(scd.is_multilingual, false) AS is_multilingual,
		CASE WHEN COALESCE(scd.is_multilingual, false) THEN (
			SELECT COALESCE(
				jsonb_agg(
					jsonb_build_object(
						'language_code', sl.language_code,
						'english_name', sl.english_name,
						'native_name', sl.native_name,
						'is_default', sl.is_default,
						'sort_order', sl.sort_order
					)
					ORDER BY sl.is_default DESC, sl.sort_order, sl.language_code
				),
				'[]'::jsonb
			)
			FROM system_languages sl
			WHERE sl.is_enabled = true
				AND sl.public_selector_ready = true
				AND sl.coverage_status = 'complete'
				AND sl.review_status IN ('approved', 'machine_translated')
		) ELSE '[]'::jsonb END AS multilingual_languages
    FROM information_schema.columns c
    JOIN selected_table sdt
        ON sdt.table_name = c.table_name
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
    LEFT JOIN system_column_details scd
        ON scd.table_uid = sdt.table_uid AND scd.column_name = c.column_name
    LEFT JOIN fk_info
        ON c.column_name = fk_info.column_name
        AND c.table_name = fk_info.column_table_name
    LEFT JOIN system_foreign_key_relations_1_m fk_rel
        ON fk_rel.source_table_uid = sdt.table_uid AND c.column_name = fk_rel.source_column_name
	    WHERE
	        c.table_schema = $2
	        AND sdt.table_uid = $1
	        AND COALESCE(scd.hide_everywhere, false) = false
	        AND COALESCE(scd.client_delivery_mode, 'include') = 'include'
	    ORDER BY
        scd.co_number,
        c.ordinal_position;
`

// GetAddRowColumnsHandlerWrapper on HTTP-rajapintafunktio, joka hakee lisättävän rivin saraketiedot.
// Se ottaa vastaan tauluparametrin, jonka avulla ohjataan varsinaiseen käsittelijään.
func GetAddRowColumnsHandlerWrapper(w http.ResponseWriter, r *http.Request) {
	tableUID := r.URL.Query().Get("table_uid")
	if tableUID == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "Missing table_uid parameter")
		return
	}
	GetAddRowColumnsHandler(w, r, tableUID)
}

// GetAddRowColumnsHandler hakee sarakkeiden tiedot tietylle taululle (tableUID).
func GetAddRowColumnsHandler(w http.ResponseWriter, r *http.Request, tableUID string) {
	schemaName := "public"
	tableName, err := getTableNameFromUID(tableUID, backend.Db)
	if err != nil {
		log.Printf("error fetching table name for uid %s: %v", tableUID, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error fetching table name")
		return
	}
	userRole := getSessionUserRoleOrGuest(r)

	columns, err := getAddRowColumnsWithTypes(tableUID, schemaName)
	if err != nil {
		log.Printf("error fetching columns for table %s: %v", tableUID, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error fetching columns")
		return
	}

	// Sarakkeet, jotka jätetään pois lomakkeelta (tarkka nimivastaavuus)
	excludeColumns := map[string]bool{
		"id":               true,
		"created":          true,
		"updated":          true,
		"embedding_vector": true,
		"creation_spec":    true,
		"admin_reviewed":   true,
		"admin_approved":   true,
	}

	// Sarakeprefiksit, joiden perusteella sarakkeet jätetään pois
	prefixExcludes := []string{"cached_"}

	var columnsForFrontend []dtt_models.AddRowColumnInfo

ColLoop:
	for _, col := range columns {
		colNameLower := strings.ToLower(col.ColumnName)

		// Metadata-owned values (for example the current row owner) are filled
		// by the server and must never be requested from the add-row form.
		if !isAddRowColumnUserInsertable(col) {
			continue
		}

		// 1) Onko sarake exclude-listalla?
		if excludeColumns[colNameLower] {
			continue
		}

		// 1b) Onko sarakeprefiksien listoilla?
		for _, prefix := range prefixExcludes {
			if strings.HasPrefix(colNameLower, prefix) {
				continue ColLoop
			}
		}

		// 2) Onko sarake identity tai onko sillä oletus?
		if strings.ToUpper(col.IsIdentity) == "YES" || col.ColumnDefault != "" {
			continue
		}

		// Relation create flags govern whether another row may be created in
		// place. They must not hide this row's own FK selector now that add-row
		// links only to existing related data.
		columnsForFrontend = append(columnsForFrontend, col)
	}
	columnsForFrontend = filterPilotCreateColumns(tableName, userRole, columnsForFrontend)
	markOptionalImportKey(r, tableUID, columnsForFrontend)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(columnsForFrontend); err != nil {
		log.Printf("error encoding response: %v", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error encoding response")
	}
}

// getAddRowColumnsWithTypes hakee saraketiedot tietokannan information_schema.columns -näkymästä.
func getAddRowColumnsWithTypes(tableUID, schemaName string) ([]dtt_models.AddRowColumnInfo, error) {
	rows, err := backend.Db.Query(addRowColumnsWithTypesQuery, tableUID, schemaName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []dtt_models.AddRowColumnInfo

	for rows.Next() {
		var col dtt_models.AddRowColumnInfo
		var columnDefault sql.NullString
		var generationExpression sql.NullString
		var foreignTableSchema sql.NullString
		var foreignTableName sql.NullString
		var foreignColumnName sql.NullString
		var udtName string

		// Muutetaan nämä kahdeksi NullBooliksi
		var insertNewTargetWithSource sql.NullBool
		var insertNewSourceWithTarget sql.NullBool

		var sourceInsertSpecs sql.NullString
		var targetInsertSpecs sql.NullString
		var insertable sql.NullBool
		var multilingualLanguagesJSON []byte

		if err := rows.Scan(
			&col.ColumnName,
			&col.DataType,
			&col.IsNullable,
			&columnDefault,
			&col.IsIdentity,
			&generationExpression,
			&foreignTableSchema,
			&foreignTableName,
			&foreignColumnName,
			&udtName,
			&insertNewTargetWithSource,
			&insertNewSourceWithTarget,
			&sourceInsertSpecs,
			&targetInsertSpecs,
			&insertable,
			&col.IsMultilingual,
			&multilingualLanguagesJSON,
		); err != nil {
			return nil, err
		}
		if len(multilingualLanguagesJSON) > 0 {
			if err := json.Unmarshal(multilingualLanguagesJSON, &col.MultilingualLanguages); err != nil {
				return nil, fmt.Errorf("decode multilingual languages for %s: %w", col.ColumnName, err)
			}
		}

		col.ColumnDefault = columnDefault.String
		col.GenerationExpression = generationExpression.String
		col.ForeignTableSchema = foreignTableSchema.String
		col.ForeignTableName = foreignTableName.String
		col.ForeignColumnName = foreignColumnName.String
		col.IsCompositeForeignKey = col.ForeignTableName != "" && col.ForeignColumnName == ""
		col.UdtName = udtName
		col.InsertNewTargetWithSource = insertNewTargetWithSource
		col.InsertNewSourceWithTarget = insertNewSourceWithTarget
		col.SourceInsertSpecs = sourceInsertSpecs.String
		col.TargetInsertSpecs = targetInsertSpecs.String
		col.Insertable = insertable

		// Jos data_type == "USER-DEFINED" ja udt_name == "geometry", tulkitaan data_type = "geometry"
		if strings.ToLower(col.DataType) == "user-defined" && strings.ToLower(col.UdtName) == "geometry" {
			col.DataType = "geometry"
		}

		columns = append(columns, col)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Release the metadata connection before discovering complete tuples. An
	// empty target column is a catalog marker, never a scalar reference.
	if err := rows.Close(); err != nil {
		return nil, err
	}
	return attachCompositeForeignKeys(columns, tableUID)
}

// GetAddRowColumnsOrdered on esimerkki taulun sarakkeiden hakemisesta järjestyksessä.
func GetAddRowColumnsOrdered(tableUID string) ([]dtt_models.ColumnInfo, error) {
	// Huom: käytetään esimerkin vuoksi suoraan "SELECT ... ORDER BY co_number" ( = column order number )
	query := `
        SELECT
            scd.column_uid,
            scd.column_name,
            scd.co_number
        FROM system_column_details scd
        JOIN system_db_tables sdt ON sdt.table_uid = scd.table_uid
        WHERE sdt.table_uid = $1
        ORDER BY scd.co_number
    `

	rows, err := backend.Db.Query(query, tableUID)
	if err != nil {
		return nil, fmt.Errorf("\033[31merror: %v\033[0m", err)
	}
	defer rows.Close()

	var columns []dtt_models.ColumnInfo
	for rows.Next() {
		var col dtt_models.ColumnInfo
		err := rows.Scan(&col.ColumnUid, &col.ColumnName, &col.CoNumber)
		if err != nil {
			return nil, fmt.Errorf("\033[31merror: %v\033[0m", err)
		}
		columns = append(columns, col)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("\033[31merror: %v\033[0m", err)
	}

	return columns, nil
}

///
/// New unified handler for AddRowMetadata
///

func GetAddRowMetadataHandlerWrapper(w http.ResponseWriter, r *http.Request) {
	tableUID := r.URL.Query().Get("table_uid")
	if tableUID == "" {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "missing 'table_uid' query parameter")
		return
	}

	if err := GetAddRowMetadataHandler(w, tableUID); err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error()) // punainen virhe
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error fetching row add metadata")
	}
}

func GetAddRowMetadataHandler(w http.ResponseWriter, tableUID string) error {
	schemaName := "public"

	// 1) Saraketiedot
	columns, err := getAddRowColumnsWithTypes(tableUID, schemaName)
	if err != nil {
		return err
	}

	// 2) 1->m-suhteet
	oneToMany, err := getOneToManyRelations(tableUID)
	if err != nil {
		return err
	}

	// 3) m->m-suhteet
	manyToMany, err := getManyToMany(tableUID)
	if err != nil {
		return err
	}

	// Kääritään kaikki yhteen rakenteeseen
	payload := map[string]interface{}{
		"columns":            columns,
		"oneToManyRelations": oneToMany,
		"manyToManyInfos":    manyToMany,
	}

	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(payload)
}

// getOneToManyRelations lukee system_foreign_key_relations_1_m -taulusta, kuten
// GetOneToManyRelationsHandler, mutta palauttaa arvot suoraan koodissa.
func getOneToManyRelations(mainTableUID string) ([]OneToManyRelation, error) {
	query := `
    SELECT
        fr.id,
        fr.source_table_uid,
        s_src.table_name AS source_table_name,
        fr.source_column_name,
        fr.target_table_uid,
        s_tgt.table_name AS target_table_name,
        fr.target_column_name,
        fr.insert_new_target_with_source,
        fr.insert_new_source_with_target,
        fr.source_insert_specs,
        fr.target_insert_specs,
        fr.reference_direction
    FROM system_foreign_key_relations_1_m fr
    JOIN system_db_tables s_src ON s_src.table_uid = fr.source_table_uid
    JOIN system_db_tables s_tgt ON s_tgt.table_uid = fr.target_table_uid
    WHERE fr.target_table_uid = $1
    `
	rows, err := backend.Db.Query(query, mainTableUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []OneToManyRelation
	for rows.Next() {
		var rel OneToManyRelation
		var sourceInsert sql.NullString
		var targetInsert sql.NullString
		if err := rows.Scan(
			&rel.RelationID,
			&rel.SourceTableUID,
			&rel.SourceTableName,
			&rel.SourceColumnName,
			&rel.TargetTableUID,
			&rel.TargetTableName,
			&rel.TargetColumnName,
			&rel.InsertNewTargetWithSource,
			&rel.InsertNewSourceWithTarget,
			&sourceInsert,
			&targetInsert,
			&rel.ReferenceDirection,
		); err != nil {
			return nil, err
		}
		rel.SourceInsertSpecs = sourceInsert.String
		rel.TargetInsertSpecs = targetInsert.String
		results = append(results, rel)
	}
	return results, nil
}

// getManyToMany lukee system_foreign_key_relations_m_m -taulua, kuten
// GetManyToManyTablesHandler, mutta palauttaa tiedot suoraan.
func getManyToMany(mainTableUID string) ([]ManyToManyInfo, error) {
	query := `
        SELECT
            fr.id,
            fr.bridging_table_uid,
            s_br.table_name AS bridging_table_name,
            CASE
                WHEN fr.table_a_uid = $1 THEN fr.bridging_col_a
                ELSE fr.bridging_col_b
            END AS main_table_fk_column,
            CASE
                WHEN fr.table_a_uid = $1 THEN fr.table_b_uid
                ELSE fr.table_a_uid
            END AS third_table_uid,
            CASE
                WHEN fr.table_a_uid = $1 THEN s_b.table_name
                ELSE s_a.table_name
            END AS third_table_name,
            CASE
                WHEN fr.table_a_uid = $1 THEN fr.bridging_col_b
                ELSE fr.bridging_col_a
            END AS third_table_fk_column
        FROM system_foreign_key_relations_m_m fr
        JOIN system_db_tables s_br ON s_br.table_uid = fr.bridging_table_uid
        JOIN system_db_tables s_a  ON s_a.table_uid = fr.table_a_uid
        JOIN system_db_tables s_b  ON s_b.table_uid = fr.table_b_uid
        WHERE (fr.table_a_uid = $1 OR fr.table_b_uid = $1);
    `
	rows, err := backend.Db.Query(query, mainTableUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ManyToManyInfo
	for rows.Next() {
		var info ManyToManyInfo
		if err := rows.Scan(
			&info.RelationID,
			&info.LinkTableUID,
			&info.LinkTableName,
			&info.MainTableFkColumn,
			&info.ThirdTableUID,
			&info.ThirdTableName,
			&info.ThirdTableFkColumn,
		); err != nil {
			return nil, err
		}
		results = append(results, info)
	}
	return results, nil
}

// Only the form may omit a blank key. Identify the installed draft contract
// after permission/default filtering. Never infer it from column names alone.
func markOptionalImportKey(r *http.Request, uid string, columns []dtt_models.AddRowColumnInfo) {
	var key *dtt_models.AddRowColumnInfo
	var published bool
	for i := range columns {
		c := &columns[i]
		if c.ColumnDefault != "" || c.IsMultilingual || c.ForeignTableName != "" {
			continue
		}
		switch c.ColumnName {
		case "external_id":
			if c.DataType == "text" && c.IsNullable == "YES" {
				key = c
			}
		case "published":
			published = c.DataType == "boolean" && c.IsNullable == "NO"
		}
	}
	if key == nil || !published {
		return
	}
	// Both metadata records and the active BEFORE INSERT row trigger
	// must belong to the same draft-import installation. No site identifiers
	// or trigger names are exposed to the client.
	const contract = `SELECT EXISTS (
        SELECT 1 FROM system_db_tables d
        JOIN system_column_details k ON k.table_uid=d.table_uid AND k.column_name='external_id'
        JOIN system_column_details p ON p.table_uid=d.table_uid AND p.column_name='published'
        JOIN pg_catalog.pg_namespace n ON n.nspname=d.schema_name
        JOIN pg_catalog.pg_class t ON t.relnamespace=n.oid AND t.relname=d.table_name
        JOIN pg_catalog.pg_trigger g ON g.tgrelid=t.oid
        JOIN pg_catalog.pg_proc f ON f.oid=g.tgfoid
        WHERE d.table_uid=$1 AND d.schema_name='public' AND d.row_policy_owner_column='owner_id'
          AND k.creation_spec=p.creation_spec AND k.creation_spec ~ ' #3304$'
          AND p.must_be_true_unless_own AND NOT k.must_be_true_unless_own
          AND NOT g.tgisinternal AND g.tgenabled IN ('O','A') AND (g.tgtype & 7)=7
          AND g.tgname ~ '_draft_insert_3304$' AND f.proname=g.tgname AND f.pronamespace=n.oid
    )`
	var matched bool
	if err := backend.Db.QueryRowContext(r.Context(), contract, uid).Scan(&matched); err != nil {
		log.Printf("draft import metadata unavailable for table uid %s: %v", uid, err)
		return
	}
	key.OmitEmptyImportKey = matched
}
