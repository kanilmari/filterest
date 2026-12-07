// permissions_handlers.go
// HTTP handlers for reading and managing user group permissions.
// Receives requests from the frontend permissions UI and interacts with the
// database to list, update, and validate group-level access rights.
// Exists to return complete permission snapshots and keep writes behind the existing grant workflow.
package backend

import (
	"database/sql"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/runtime_grant_mutations"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func PermissionsHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("PermissionsHandler %s %s", r.Method, r.URL.Path)
	switch r.Method {
	case http.MethodGet:
		getPermissions(w, r)
	case http.MethodPost:
		createPermissions(w, r)
	case http.MethodPatch:
		patchPermissions(w, r)
	default:
		httpresponse.RespondWithError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func getPermissions(w http.ResponseWriter, _ *http.Request) {
	query := `
       SELECT agr.user_group_id,
              agr.function_id,
              agr.target_schema_name,
              sdt.table_name AS target_table_name,
              COALESCE(agr.target_table_uid, 0) as target_table_uid,
              COALESCE(f.url_route_endpoint, '') as function_route
       FROM system_group_table_func_rights agr
       JOIN system_functions f ON f.id = agr.function_id AND f.disabled = false
       LEFT JOIN system_db_tables sdt ON sdt.table_uid = agr.target_table_uid
   `
	rows, err := Db.Query(query)
	if err != nil {
		log.Printf("\033[31merror fetching permissions: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error fetching permissions")
		return
	}
	defer rows.Close()

	var permissions []Permission
	for rows.Next() {
		var (
			authUserGroupID int
			functionID      int
			targetSchema    sql.NullString
			targetTable     sql.NullString
			targetUID       int
			functionRoute   string
		)
		if err := rows.Scan(&authUserGroupID,
			&functionID,
			&targetSchema,
			&targetTable,
			&targetUID,
			&functionRoute); err != nil {
			log.Printf("\033[31merror reading row: %v\033[0m", err)
			httpresponse.RespondWithError(w, http.StatusInternalServerError, "error reading row")
			return
		}
		p := Permission{
			AuthUserGroupID: authUserGroupID,
			FunctionID:      functionID,
			FunctionRoute:   functionRoute,
			TargetTableUID:  targetUID,
		}
		if targetSchema.Valid {
			p.TargetSchemaName = targetSchema.String
		}
		if targetTable.Valid {
			p.TargetTableName = targetTable.String
		}
		permissions = append(permissions, p)
	}

	// Never present a partial permission snapshot as a complete list of rights.
	if err := rows.Err(); err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error reading permissions")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(permissions); err != nil {
		log.Printf("\033[31merror encoding response: %v\033[0m", err)
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "error encoding response")
	}
}

// Replace only grants the editor can list; hidden grants must survive a full save.
const deleteDisplayablePermissionsSQL = `
    DELETE FROM system_group_table_func_rights agr
    WHERE agr.target_schema_name=$1
      AND agr.target_table_uid IS NOT DISTINCT FROM $2
      AND EXISTS (
          SELECT 1 FROM system_functions f
          WHERE f.id = agr.function_id AND f.disabled = false
      )
`

func createPermissions(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Permissions []Permission `json:"permissions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid data")
		return
	}
	mutation, err := runtime_grant_mutations.Begin(r.Context(), w)
	if err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}
	tx := mutation.Tx
	schema := r.URL.Query().Get("schema")
	if schema == "" {
		schema = "public"
	}
	var uid int64
	if len(payload.Permissions) > 0 {
		schema = payload.Permissions[0].TargetSchemaName
		if schema == "" {
			schema = "public"
		}
		for i, permission := range payload.Permissions {
			// A full replacement may resubmit a dataset-specific row it already
			// holds without a dataset, so it does not require one.
			permission, err = resolvePermissionScope(tx, permission, false)
			if err != nil {
				respondPermissionScopeError(w, err)
				return
			}
			if permission.TargetSchemaName == "" {
				permission.TargetSchemaName = schema
			}
			if i > 0 && (permission.TargetSchemaName != schema || permission.TargetTableUID != payload.Permissions[0].TargetTableUID) {
				httpresponse.RespondWithError(w, http.StatusBadRequest, "permission replacement must name one dataset")
				return
			}
			payload.Permissions[i] = permission
		}
		uid = int64(payload.Permissions[0].TargetTableUID)
	} else {
		if value := r.URL.Query().Get("dataset_uid"); value != "" {
			uid, err = strconv.ParseInt(value, 10, 64)
			if err != nil || uid <= 0 {
				httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid target dataset")
				return
			}
		} else if name := r.URL.Query().Get("dataset"); name != "" {
			resolved, err := getTableUIDByName(name, tx)
			if err != nil {
				httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid target dataset")
				return
			}
			uid = int64(resolved)
		}
	}
	// Begin captured old targets before replacement, including an empty save.
	var target sql.NullInt64
	if uid != 0 {
		target = sql.NullInt64{Int64: uid, Valid: true}
	}
	if _, err := tx.Exec(deleteDisplayablePermissionsSQL, schema, target); err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}
	for _, permission := range payload.Permissions {
		if _, err := insertPermission(tx, permission); err != nil {
			runtime_grant_mutations.RespondError(w, err)
			return
		}
	}
	if err := mutation.Finish(r.Context(), uid); err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}
	httpresponse.RespondWithJSON(w, http.StatusCreated, map[string]string{"message": "permissions saved successfully"})
}

func patchPermissions(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Add    []Permission `json:"add"`
		Remove []Permission `json:"remove"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "invalid data")
		return
	}
	mutation, err := runtime_grant_mutations.Begin(r.Context(), w)
	if err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}
	tx := mutation.Tx
	var targets []int64
	for _, batch := range []struct {
		permissions []Permission
		remove      bool
	}{{payload.Add, false}, {payload.Remove, true}} {
		for _, permission := range batch.permissions {
			// Additions and removals follow the same scope rule: a site-wide
			// right names no dataset, a dataset-specific right names one.
			permission, err = resolvePermissionScope(tx, permission, true)
			if err != nil {
				respondPermissionScopeError(w, err)
				return
			}
			if permission.TargetTableUID > 0 {
				targets = append(targets, int64(permission.TargetTableUID))
			}
			if batch.remove {
				_, err = tx.Exec(`DELETE FROM system_group_table_func_rights WHERE user_group_id=$1 AND function_id=$2 AND COALESCE(NULLIF(target_schema_name,''),'public')=COALESCE(NULLIF($3,''),'public') AND COALESCE(target_table_uid,0)=$4`, permission.AuthUserGroupID, permission.FunctionID, permission.TargetSchemaName, permission.TargetTableUID)
			} else {
				_, err = insertPermission(tx, permission)
			}
			if err != nil {
				runtime_grant_mutations.RespondError(w, err)
				return
			}
		}
	}
	if err := mutation.Finish(r.Context(), targets...); err != nil {
		runtime_grant_mutations.RespondError(w, err)
		return
	}
	httpresponse.RespondWithJSON(w, http.StatusOK, map[string]string{"message": "permissions updated"})
}

// permissionScopeError is a rights row the caller must correct; it answers 400
// with its own message. Any other error from resolvePermissionScope is a
// database failure.
type permissionScopeError struct{ message string }

func (e *permissionScopeError) Error() string { return e.message }

// respondPermissionScopeError answers a refused rights row plainly and leaves
// database failures to the shared grant-mutation error answer.
func respondPermissionScopeError(w http.ResponseWriter, err error) {
	var scopeErr *permissionScopeError
	if errors.As(err, &scopeErr) {
		httpresponse.RespondWithError(w, http.StatusBadRequest, scopeErr.message)
		return
	}
	runtime_grant_mutations.RespondError(w, err)
}

// resolvePermissionScope reads whether the row's function is dataset-specific
// (system_functions.specific_table_related; NULL counts as dataset-specific)
// and applies checkPermissionScope inside the request's transaction.
func resolvePermissionScope(q rowQueryer, p Permission, requireDataset bool) (Permission, error) {
	var datasetSpecific bool
	err := q.QueryRow(`SELECT COALESCE(specific_table_related,true) FROM system_functions WHERE id=$1`, p.FunctionID).Scan(&datasetSpecific)
	if errors.Is(err, sql.ErrNoRows) {
		return p, &permissionScopeError{fmt.Sprintf("function %d does not exist", p.FunctionID)}
	}
	if err != nil {
		return p, err
	}
	return checkPermissionScope(p, datasetSpecific, requireDataset, func(name string) (int, error) {
		return getTableUIDByName(name, q)
	})
}

// checkPermissionScope is the one dataset-scope rule every rights write shares
// (the POST replacement and both PATCH additions and removals):
//   - a site-wide function (ui.view.article_view, for example) never names a
//     dataset, so its row has no target_table_uid and no target_dataset_name;
//   - a dataset named only by target_dataset_name must exist, and its uid is
//     filled in.
//
// requireDataset also refuses a dataset-specific function without a dataset.
// PATCH sets it: it changes single rows, and such a row is the scope mismatch
// the permission cleanup reports (permissions_cleanup.go). A POST replacement
// leaves it off, because the editor resubmits every row it already holds.
func checkPermissionScope(p Permission, datasetSpecific, requireDataset bool, lookup func(string) (int, error)) (Permission, error) {
	namesDataset := p.TargetTableUID != 0 || p.TargetTableName != ""
	if !datasetSpecific {
		if namesDataset {
			return p, &permissionScopeError{fmt.Sprintf("function %d applies to the whole site and cannot name a target dataset", p.FunctionID)}
		}
		return p, nil
	}
	if !namesDataset {
		if requireDataset {
			return p, &permissionScopeError{fmt.Sprintf("function %d is dataset-specific and needs a target dataset (target_table_uid or target_dataset_name)", p.FunctionID)}
		}
		return p, nil
	}
	if p.TargetTableUID != 0 {
		return p, nil
	}
	uid, err := lookup(p.TargetTableName)
	if errors.Is(err, sql.ErrNoRows) {
		return p, &permissionScopeError{fmt.Sprintf("target dataset %q does not exist", p.TargetTableName)}
	}
	if err != nil {
		return p, err
	}
	p.TargetTableUID = uid
	return p, nil
}
