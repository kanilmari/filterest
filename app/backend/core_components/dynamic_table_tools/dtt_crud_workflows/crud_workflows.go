// crud_workflows.go
// HTTP handlers and orchestration logic for table and column CRUD operations.
// Includes CreateTableHandler, ModifyColumnsHandler, and bridging helpers that
// coordinate column add/remove/update with OID and metadata refresh.

package dtt_crud_workflows

import (
	"database/sql"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/runtime_grant_mutations"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dataset_routes"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_create"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_delete"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_update"
	"easelect/backend/core_components/dynamic_table_tools/dtt_3_table_crud/dtt_3_table_create"
	"easelect/backend/core_components/security"
)

type CreateTableRequest struct {
	TableName string `json:"dataset_name"`
	// ColumnList is the new dataset's columns in the order they are written,
	// each with its card role and settings. It is the request's only column
	// shape: the columns and column_card_roles maps it replaced are refused.
	ColumnList      []CreateColumnDef `json:"column_list"`
	ForeignKeys     []ForeignKeyDef   `json:"foreign_keys"`
	GrantUsersRead  bool              `json:"grant_users_read"`
	GrantGuestsRead bool              `json:"grant_guests_read"`
	PreventDeletion bool              `json:"prevent_deletion"`
	// NewColumnsMultilingual sets the dataset's own text-language default, the
	// same choice the editing form offers, so a dataset can be born
	// multilingual instead of having to be corrected right afterwards.
	NewColumnsMultilingual *bool            `json:"new_columns_multilingual,omitempty"`
	FolderID               *int             `json:"folder_id"`
	CreateFolder           *CreateFolderDef `json:"create_folder"`
}

type CreateFolderDef struct {
	FolderName string `json:"folder_name"`
	ParentID   *int   `json:"parent_id"`
}

type ForeignKeyDef struct {
	ReferencingColumn string `json:"referencing_column"`
	ReferencedTable   string `json:"referenced_dataset"`
	ReferencedColumn  string `json:"referenced_column"`
}

// The column type allowlist lives in the security package, beside identifier
// sanitation, so the functions that assemble DDL can validate a type
// themselves. These wrappers keep this package's own call sites and tests on
// one name.
func isAllowedDataType(colType string) bool { return security.AllowedDataType(colType) }

func splitAllowedBaseType(colType string) (string, string, bool) {
	return security.SplitAllowedBaseType(colType)
}

func normalizeTypeDefinition(colType string) string { return security.NormalizeTypeDefinition(colType) }

func isAllowedTypeSuffix(suffix string) bool { return security.AllowedTypeSuffix(suffix) }

func CreateTableHandler(w http.ResponseWriter, r *http.Request) {

	req, err := decodeCreateTableRequest(r.Body)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, fmt.Errorf("invalid input: %w", err).Error())
		return
	}

	tableName, err := security.SanitizeIdentifier(req.TableName)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// The request becomes one checked, ordered column list here, and every
	// step below works from that list.
	columnList, err := validateCreateColumnList(req.ColumnList)
	if err != nil {
		var refusal *httpresponse.Refusal
		if errors.As(err, &refusal) {
			httpresponse.RespondWithRefusal(w, refusal)
			return
		}
		httpresponse.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	tableName = strings.ToLower(tableName)
	hasReservedActorColumn := false
	for _, column := range columnList {
		hasReservedActorColumn = hasReservedActorColumn || isReservedActorColumn(column.Name)
	}
	var sanitizedForeignKeys []dtt_3_table_create.ForeignKeyDefinition
	for _, fk := range req.ForeignKeys {
		sRefCol, err := security.SanitizeIdentifier(fk.ReferencingColumn)
		if err != nil {
			httpresponse.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid FK referencing column: %s", fk.ReferencingColumn))
			return
		}
		sRefTable, err := security.SanitizeIdentifier(fk.ReferencedTable)
		if err != nil {
			httpresponse.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid referenced table: %s", fk.ReferencedTable))
			return
		}
		sRefColumn, err := security.SanitizeIdentifier(fk.ReferencedColumn)
		if err != nil {
			httpresponse.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("invalid referenced column: %s", fk.ReferencedColumn))
			return
		}

		if isReservedActorColumn(sRefCol) {
			hasReservedActorColumn = true
			if !strings.EqualFold(sRefTable, "system_users") || !strings.EqualFold(sRefColumn, "id") {
				httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: 400,
					LangKey: "error_reserved_owner_column", Message: "actor columns may reference only system_users(id)"})
				return
			}
			continue // The SQL function creates the key with ON DELETE SET NULL.
		}
		sanitizedForeignKeys = append(sanitizedForeignKeys, dtt_3_table_create.ForeignKeyDefinition{
			ReferencingColumn: sRefCol,
			ReferencedTable:   sRefTable,
			ReferencedColumn:  sRefColumn,
		})
	}

	mutation, err := runtime_grant_mutations.Begin(r.Context(), w)
	if err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}
	tx := mutation.Tx

	if hasReservedActorColumn {
		var reason sql.NullString
		if err := tx.QueryRow(`SELECT public.app_row_actor_side_table_reason($1)`, tableName).Scan(&reason); err != nil {
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "error classifying dataset actor columns")
			return
		}
		if reason.Valid {
			httpresponse.RespondWithRefusal(w, &httpresponse.Refusal{Status: 400,
				LangKey: "error_reserved_owner_column", Message: "reserved actor columns are not allowed: " + reason.String})
			return
		}
	}

	if err := dataset_routes.ValidateDatasetRouteAvailability(tx, tableName, 0); err != nil {
		if dataset_routes.RespondNamespaceRefusal(w, err) {
			return
		}
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("error validating dataset route availability: %v", err))
		return
	}

	targetFolderID, err := resolveCreateTableFolderID(tx, req)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = dtt_3_table_create.CreateNewTableInDatabase(tx, tableName, tableColumnsOf(columnList), sanitizedForeignKeys)
	if err != nil {
		_ = tx.Rollback()
		if dataset_routes.RespondNamespaceRefusal(w, err) || writeCreateTableLangKeyError(w, err) {
			return
		}
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Errorf("error creating table: %w", err).Error())
		return
	}

	// Register only the relation this request created. A catalogue-wide repair
	// would scan and potentially change unrelated datasets under the policy lock.
	err = registerCreatedDataset(tx, tableName, targetFolderID)
	if err != nil {
		_ = tx.Rollback()
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("error updating OID values and table names: %v", err))
		return
	}

	if metaErr := dtt_2_column_update.UpdateDatasetColumnMetadata(tx, tableName); metaErr != nil {
		_ = tx.Rollback()
		log.Printf("\033[31merror: [CreateTableHandler] metadata refresh failed for %s: %v\033[0m", tableName, metaErr)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("table created but metadata refresh failed: %v", metaErr))
		return
	}

	if err := dtt_3_table_create.EnsureRowActorColumns(tx, tableName); err != nil {
		_ = tx.Rollback()
		var refusal *httpresponse.Refusal
		if errors.As(err, &refusal) {
			httpresponse.RespondWithRefusal(w, refusal)
			return
		}
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("error creating actor columns: %v", err))
		return
	}

	if err := applyColumnCardRoles(tx, tableName, dtt_3_table_create.InitialCardRoles(tableColumnsOf(columnList), cardRolesOf(columnList))); err != nil {
		_ = tx.Rollback()
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "card role assignment failed")
		return
	}

	// The dataset's text-language default and each column's own choice belong
	// to its definition, so the creation form owns them too. A request that
	// stays silent about languages leaves the metadata defaults untouched.
	if choosesColumnLanguages(req, columnList) {
		if err := configureNewColumnDefaults(
			tx, tableName, createdColumnsForLanguageDefaults(columnList), req.NewColumnsMultilingual,
		); err != nil {
			_ = tx.Rollback()
			httpresponse.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	if err := applyCreateColumnSettings(tx, tableName, columnList); err != nil {
		_ = tx.Rollback()
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("column settings failed: %v", err))
		return
	}

	if _, err := tx.Exec("UPDATE system_db_tables SET folder_id = $1 WHERE table_name = $2", targetFolderID, tableName); err != nil {
		_ = tx.Rollback()
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("table created but folder assignment failed: %v", err))
		return
	}

	// --- Update is_removable flag ---
	if req.PreventDeletion {
		_, err = tx.Exec("UPDATE system_db_tables SET is_removable = FALSE WHERE table_name = $1", tableName)
		if err != nil {
			log.Printf("\033[31merror: failed to set is_removable flag for table %s: %v\033[0m", tableName, err)
		}
	}

	// --- Oikeuksien asettaminen ---
	if err := ensureTablePermissions(tx, tableName, req.GrantUsersRead, req.GrantGuestsRead); err != nil {
		_ = tx.Rollback()
		log.Printf("\033[31merror: [ensureTablePermissions] failed to set permissions for table %s: %v\033[0m", tableName, err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("table created but permission setup failed: %v", err))
		return
	}

	// Say where the dataset went. The description is read inside the same
	// transaction, so a failure here is reported instead of a success that
	// could not be committed.
	created, err := describeCreatedDataset(tx, tableName, targetFolderID)
	if err != nil {
		_ = tx.Rollback()
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Sprintf("table created but its placement could not be read: %v", err))
		return
	}

	if err := mutation.Finish(r.Context(), int64(created.TableUID)); err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}
	// Readers must not refill a cache from the state before this commit.
	scheduleCreatedDatasetCacheInvalidation(r.Context(), tableName, invalidateDatasetReadCaches)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(created)
}

// Bridge functions delegate to the underlying column CRUD packages.
func RemoveColumnsWithBridge(
	tx *sql.Tx,
	sanitized_table_name string,
	removed_columns []string,
) error {
	return dtt_2_column_delete.RemoveColumns(tx, sanitized_table_name, removed_columns)
}

func AddNewColumnsWithBridge(
	tx *sql.Tx,
	sanitized_table_name string,
	added_columns []dtt_2_column_crud.ModifiedCol,
) error {
	return dtt_2_column_create.AddNewColumns(tx, sanitized_table_name, added_columns)
}

type ModifyColumnsRequest struct {
	TableName              string                          `json:"dataset_name"`
	ModifiedCols           []dtt_2_column_crud.ModifiedCol `json:"modified_columns"`
	AddedCols              []dtt_2_column_crud.ModifiedCol `json:"added_columns"`
	RemovedCols            []string                        `json:"removed_columns"`
	NewColumnsMultilingual *bool                           `json:"new_columns_multilingual,omitempty"`
	// ColumnCardRoles sets how each named column is presented on a card, the
	// same choice the creation form offers, so both forms describe a dataset
	// with one vocabulary.
	ColumnCardRoles map[string]string `json:"column_card_roles,omitempty"`
	// PreventDeletion carries the deletion-protection switch the creation form
	// already offers. An omitted switch leaves the dataset's protection alone.
	PreventDeletion *bool `json:"prevent_deletion,omitempty"`
}

type SimpleQueryTableRequest struct {
	Table string `json:"table"`
	Limit int    `json:"limit,omitempty"`
}

func SimpleQueryTableHandler(w http.ResponseWriter, r *http.Request) {

	var req SimpleQueryTableRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, fmt.Errorf("invalid input: %w", err).Error())
		return
	}

	tableName, err := security.SanitizeIdentifier(req.Table)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Oletus limit 100, jos ei annettu
	limit := req.Limit
	if limit <= 0 || limit > 1000 {
		limit = 100
	}

	// Suorita kysely
	query := fmt.Sprintf("SELECT * FROM %s LIMIT %d", tableName, limit)
	rows, err := backend.Db.Query(query)
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Errorf("error executing query: %w", err).Error())
		return
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Errorf("error fetching columns: %w", err).Error())
		return
	}

	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Errorf("error reading row: %w", err).Error())
			return
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			if b, ok := val.([]byte); ok {
				val = string(b)
			}
			row[col] = val
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, fmt.Errorf("error processing rows: %w", err).Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"table": tableName,
		"rows":  results,
		"count": len(results),
	})
}
