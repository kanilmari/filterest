// asset_linking_creator.go
// Creates and bootstraps the shared per-parent asset child table and FK metadata row.
// Bridges admin enable handlers, table creation workflow, and canonical <parent>_assets storage.
// Exists to keep the move from table-specific media relations to shared `_assets` relations centralized.
package dtt_asset_linking

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/lib/pq"

	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_update"
	"easelect/backend/core_components/dynamic_table_tools/dtt_3_table_crud/dtt_3_table_create"
	dtt_crud_workflows "easelect/backend/core_components/dynamic_table_tools/dtt_crud_workflows"
	"easelect/backend/core_components/security"
)

// EnsureSharedAssetRelation finds or creates the canonical <parent>_assets relation row.
func EnsureSharedAssetRelation(
	tx dbutils.Querier,
	parentTable string,
	parentTableUID int,
	initialConfig FileUploadConfig,
) (FileUploadRelationStatus, bool, error) {
	childTable := parentTable + "_assets"
	fkColumnName := parentTable + "_id"

	if existingStatus, err := FindFileUploadRelationStatusByChildTable(tx, parentTableUID, childTable); err == nil {
		if err := ensureCardImageStorage(tx, childTable); err != nil {
			return FileUploadRelationStatus{}, false, err
		}
		// A pre-existing ordinary FK becomes an asset relation here. Once the
		// file-upload config exists, later edits never seed its rights again.
		if !existingStatus.fileUploadConfigured {
			childUID, err := LookupParentTableUID(tx, childTable)
			if err != nil {
				return FileUploadRelationStatus{}, false, err
			}
			if err := CopyTablePermissions(tx, parentTableUID, childUID); err != nil {
				return FileUploadRelationStatus{}, false, err
			}
		}
		if existingStatus.UploadConfig.FilenameColumn == "" {
			existingStatus.UploadConfig.FilenameColumn = initialConfig.FilenameColumn
		}
		return existingStatus, true, nil
	} else if err != ErrFileUploadRelationNotFound {
		return FileUploadRelationStatus{}, false, err
	}

	var childTableUID int
	err := tx.QueryRow(
		"SELECT table_uid FROM system_db_tables WHERE table_name = $1 AND schema_name = 'public'",
		childTable,
	).Scan(&childTableUID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return FileUploadRelationStatus{}, false, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		// The child table's columns in creation order: its identity, the link
		// to the parent row, the file's details and the timestamps.
		columns := []dtt_3_table_create.ColumnDefinition{
			{Name: "id", DataType: "SERIAL"},
			{Name: fkColumnName, DataType: "INTEGER"},
			{Name: "asset_kind", DataType: "TEXT"},
			{Name: "filename", DataType: "TEXT"},
			{Name: "original_name", DataType: "TEXT"},
			{Name: "mime_type", DataType: "TEXT"},
			{Name: "size_bytes", DataType: "BIGINT"},
			{Name: "title", DataType: "TEXT"},
			{Name: "description", DataType: "TEXT"},
			{Name: "sort_order", DataType: "INTEGER DEFAULT 0"},
			{Name: "is_primary", DataType: "BOOLEAN DEFAULT FALSE"},
			{Name: "metadata_json", DataType: "JSONB"},
			{Name: "created", DataType: "TIMESTAMPTZ DEFAULT NOW()"},
			{Name: "updated", DataType: "TIMESTAMPTZ DEFAULT NOW()"},
		}
		foreignKeys := []dtt_3_table_create.ForeignKeyDefinition{
			{
				ReferencingColumn: fkColumnName,
				ReferencedTable:   parentTable,
				ReferencedColumn:  "id",
				CascadeDelete:     true,
			},
		}

		if createErr := dtt_3_table_create.CreateTableInDatabase(tx, childTable, columns, foreignKeys); createErr != nil {
			return FileUploadRelationStatus{}, false, createErr
		}
		if refreshErr := refreshAssetLinkingCatalogMetadata(tx); refreshErr != nil {
			return FileUploadRelationStatus{}, false, refreshErr
		}

		if roleErr := dtt_3_table_create.ApplyColumnCardRoles(tx, childTable,
			dtt_3_table_create.InitialCardRoles(columns, nil)); roleErr != nil {
			return FileUploadRelationStatus{}, false, roleErr
		}

		if lookupErr := tx.QueryRow(
			"SELECT table_uid FROM system_db_tables WHERE table_name = $1 AND schema_name = 'public'",
			childTable,
		).Scan(&childTableUID); lookupErr != nil {
			return FileUploadRelationStatus{}, false, lookupErr
		}

	}

	specsJSON, err := BuildTargetInsertSpecsJSON(initialConfig)
	if err != nil {
		return FileUploadRelationStatus{}, false, err
	}

	referenceDirection := childTable + "->" + parentTable
	if _, err := tx.Exec(
		`INSERT INTO system_foreign_key_relations_1_m
		 (source_table_uid, target_table_uid, source_column_name, target_column_name,
		  reference_direction, insert_new_source_with_target, target_insert_specs)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		childTableUID,
		parentTableUID,
		fkColumnName,
		"id",
		referenceDirection,
		true,
		specsJSON,
	); err != nil {
		return FileUploadRelationStatus{}, false, err
	}
	if err := CopyTablePermissions(tx, parentTableUID, childTableUID); err != nil {
		return FileUploadRelationStatus{}, false, err
	}

	status, err := FindFileUploadRelationStatusByChildTable(tx, parentTableUID, childTable)
	if err != nil {
		return FileUploadRelationStatus{}, false, err
	}
	if err := ensureCardImageStorage(tx, childTable); err != nil {
		return FileUploadRelationStatus{}, false, err
	}
	return status, false, nil
}

// New and upgraded galleries share the migration-owned storage installer.
func ensureCardImageStorage(q dbutils.Querier, childTable string) error {
	// Existing installations use a storage installer that supplies hidden-field
	// metadata in physical order. Only fields it registers now need appending.
	var missing pq.StringArray
	if err := q.QueryRow(`SELECT ARRAY(
        SELECT name FROM unnest(ARRAY['card_image_presentation','card_image_focal_x','card_image_focal_y']) AS field(name)
        WHERE NOT EXISTS (
            SELECT FROM public.system_column_details d JOIN public.system_db_tables t USING (table_uid)
            WHERE t.schema_name='public' AND t.table_name=$1 AND d.column_name=field.name
        ))`, childTable).Scan(&missing); err != nil {
		return err
	}
	if _, err := q.Exec(`SELECT public.app_ensure_card_image_storage(table_uid)
        FROM public.system_db_tables WHERE table_name=$1 AND schema_name='public'`, childTable); err != nil {
		return err
	}
	if len(missing) == 0 {
		return nil
	}
	if _, err := q.Exec(`UPDATE public.system_column_details d SET co_number=NULL
        FROM public.system_db_tables t WHERE t.table_uid=d.table_uid AND t.schema_name='public'
          AND t.table_name=$1 AND d.column_name=ANY($2)`, childTable, missing); err != nil {
		return err
	}
	return dtt_2_column_update.UpdateDatasetColumnMetadata(q, childTable)
}

// EnsureCachedImageColumn keeps the image preview cache available on the parent table.
// The dataset name is sanitised here, where the ALTER TABLE is assembled, so a
// caller that passes an unchecked name fails instead of composing SQL from it.
func EnsureCachedImageColumn(tx dbutils.Querier, parentTable string) error {
	sanitizedParentTable, err := security.SanitizeIdentifier(parentTable)
	if err != nil {
		return err
	}
	var cachedColumnExists int
	if err := tx.QueryRow(
		`SELECT COUNT(*) FROM information_schema.columns
		 WHERE table_schema = 'public' AND table_name = $1 AND column_name = 'cached_image'`,
		sanitizedParentTable,
	).Scan(&cachedColumnExists); err != nil {
		return err
	}
	if cachedColumnExists == 0 {
		if _, err := tx.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN cached_image TEXT", sanitizedParentTable)); err != nil {
			return err
		}
		if err := refreshAssetLinkingCatalogMetadata(tx); err != nil {
			return err
		}
	}

	return setCachedImageCardElement(tx, sanitizedParentTable)
}

// setCachedImageCardElement keeps the image cache out of ordinary text/card
// fields and makes it the canonical image role for both new and existing tables.
func setCachedImageCardElement(tx dbutils.Querier, parentTable string) error {
	result, err := tx.Exec(
		`UPDATE system_column_details AS columns
		 SET card_element = 'image', updated = NOW()
		 FROM system_db_tables AS tables
		 WHERE columns.table_uid = tables.table_uid
		   AND tables.schema_name = 'public'
		   AND tables.table_name = $1
		   AND columns.column_name = 'cached_image'`,
		parentTable,
	)
	if err != nil {
		return fmt.Errorf("set cached image card role: %w", err)
	}
	updatedRows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("verify cached image card role: %w", err)
	}
	if updatedRows != 1 {
		return fmt.Errorf("cached image metadata row count for %s was %d, want 1", parentTable, updatedRows)
	}
	return nil
}

// EncodeTargetInsertSpecs is a small helper for tests and handlers needing the raw JSON payload.
func EncodeTargetInsertSpecs(uploadConfig FileUploadConfig) ([]byte, error) {
	return json.Marshal(BuildTargetInsertSpecs(uploadConfig))
}

// refreshAssetLinkingCatalogMetadata keeps table and column metadata aligned after asset-linking schema changes.
func refreshAssetLinkingCatalogMetadata(tx dbutils.Querier) error {
	if err := dtt_crud_workflows.UpdateOidsAndTableNamesWithBridge(tx); err != nil {
		return err
	}
	return dtt_2_column_update.UpdateColumnMetadata(tx)
}
