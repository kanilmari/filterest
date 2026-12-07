// permissions_reader.go
// Provides shared types and query helpers for permission management operations.
// Bridges permission handlers, cleanup routines, and the underlying rights tables.
// Exists to centralise reusable permission lookups so permission flows share one helper layer.

package backend

import (
	"database/sql"
	"fmt"
	"log"

	"easelect/backend/core_components/administrator_rule"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/update_capability"
)

type rowQueryer interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

type Permission struct {
	AuthUserGroupID  int    `json:"user_group_id"`
	FunctionID       int    `json:"function_id"`
	FunctionRoute    string `json:"function_route,omitempty"` // Read-only route identity for group view warnings.
	TargetSchemaName string `json:"target_schema_name"`
	TargetTableName  string `json:"target_dataset_name"`
	TargetTableUID   int    `json:"target_table_uid"`
}

// getTableUIDByName returns the table_uid for a given table name.
func getTableUIDByName(name string, q rowQueryer) (int, error) {
	var uid int
	err := q.QueryRow(`SELECT table_uid FROM system_db_tables WHERE table_name = $1`, name).Scan(&uid)
	if err != nil {
		return 0, err
	}
	return uid, nil
}

func insertPermission(q dbutils.Querier, p Permission) (bool, error) {
	if p.TargetSchemaName == "" {
		p.TargetSchemaName = "public"
	}
	// Bind each parameter to the application's declared column type. In an
	// INSERT ... SELECT, COALESCE's integer literal otherwise infers $4 before
	// the destination column (which older snapshots can store as bigint).
	query := `
    INSERT INTO system_group_table_func_rights
        (user_group_id,
         function_id,
         target_schema_name,
         target_table_uid)
    SELECT $1::integer, $2::integer, $3::text,
           $4::integer
    WHERE NOT EXISTS (
        SELECT 1
        FROM system_group_table_func_rights
        WHERE user_group_id = $1::integer
          AND function_id = $2::integer
          AND COALESCE(target_schema_name, '') = COALESCE($3::text, '')
          AND COALESCE(target_table_uid, 0) = COALESCE($4::integer, 0)
    )
    `

	var uid sql.NullInt64
	if p.TargetTableUID != 0 {
		uid = sql.NullInt64{Int64: int64(p.TargetTableUID), Valid: true}
	}

	res, err := q.Exec(query,
		p.AuthUserGroupID,
		p.FunctionID,
		sql.NullString{String: p.TargetSchemaName, Valid: p.TargetSchemaName != ""},
		uid,
	)
	if err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
		return false, fmt.Errorf("insert error: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
		return false, fmt.Errorf("rows affected error: %w", err)
	}
	return rows > 0, nil
}

// EnsureAdminPermissions grants admin group (user_group_id=1, schema='public')
// access to non-table-specific functions except the explicit-only update capability.
// Administrators receive ordinary route visibility, never automatic update authority.
// It grants functions that they do not
// already have. This is an idempotent startup hook ensuring that newly
// registered routes are immediately accessible to admins without manual
// permission grants through the UI.
func EnsureAdminPermissions(db *sql.DB) error {
	adminGroupID := administrator_rule.GroupID

	result, err := db.Exec(`
		INSERT INTO system_group_table_func_rights
		       (user_group_id, function_id, target_schema_name, target_table_uid)
		SELECT $1, sf.id, 'public', NULL
		  FROM system_functions sf
		 WHERE sf.disabled = false
		   AND sf.specific_table_related = false
		   AND sf.name <> $2
		   AND NOT EXISTS (
		       SELECT 1
		         FROM system_group_table_func_rights gf
		        WHERE gf.user_group_id  = $1
		          AND gf.function_id    = sf.id
		          AND gf.target_schema_name = 'public'
		          AND gf.target_table_uid IS NULL
		   )
	`, adminGroupID, update_capability.Name)
	if err != nil {
		return fmt.Errorf("EnsureAdminPermissions: %w", err)
	}
	if n, _ := result.RowsAffected(); n > 0 {
		log.Printf("EnsureAdminPermissions: granted %d new tableless permission(s) to admin group", n)
	}
	return nil
}

// EnsureAdminTablePermissions grants the admin group table-specific access to
// every registered dataset/function pair that is missing a permission row.
// This acts as a startup safety net for tables introduced by migrations or
// other metadata registration flows outside the runtime create-table handlers.
func EnsureAdminTablePermissions(db *sql.DB) error {
	adminGroupID := administrator_rule.GroupID

	result, err := db.Exec(`
		INSERT INTO system_group_table_func_rights
		       (user_group_id, function_id, target_schema_name, target_table_uid)
		SELECT $1,
		       sf.id,
		       COALESCE(sdt.schema_name, 'public'),
		       sdt.table_uid
		  FROM system_functions sf
		  JOIN system_db_tables sdt ON true
		 WHERE sf.disabled = false
		   AND COALESCE(sf.specific_table_related, true) = true
		   AND sf.name <> $2
		   AND NOT EXISTS (
		       SELECT 1
		         FROM system_group_table_func_rights gf
		        WHERE gf.user_group_id = $1
		          AND gf.function_id = sf.id
		          AND COALESCE(gf.target_schema_name, 'public') = COALESCE(sdt.schema_name, 'public')
		          AND gf.target_table_uid = sdt.table_uid
		   )
	`, adminGroupID, update_capability.Name)
	if err != nil {
		return fmt.Errorf("EnsureAdminTablePermissions: %w", err)
	}
	if n, _ := result.RowsAffected(); n > 0 {
		log.Printf("EnsureAdminTablePermissions: granted %d new table-specific permission(s) to admin group", n)
	}
	return nil
}
