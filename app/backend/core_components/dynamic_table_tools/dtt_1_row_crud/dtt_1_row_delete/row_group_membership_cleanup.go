// row_group_membership_cleanup.go
// Removes the row-group memberships of rows the generic delete has just removed.
// Bridges the generic row delete and the polymorphic system_row_group_memberships table,
// which points to a row by number only, so the database cannot cascade the delete itself.
// Exists so a deleted row leaves no membership (with its adder's id) behind.
package dtt_1_row_delete

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

// removeRowGroupMembershipsOfDeletedRows runs in the deleting transaction after
// the DELETE was verified, so a failure rolls the whole request back. Only the
// administrator pool may delete memberships; for the basic and guest pools,
// which also serve the policy-only administrator pilot, the rows are deleted
// without them and the daily retention round's orphan sweep
// (app_prune_orphan_row_group_memberships) removes their memberships instead.
// The same sweep covers rows removed by a foreign-key cascade.
func removeRowGroupMembershipsOfDeletedRows(tx *sql.Tx, tableName string, ids []int) error {
	var tableUID int64
	var mayDelete bool
	err := tx.QueryRow(`SELECT t.table_uid,
	        COALESCE(has_table_privilege(to_regclass('public.system_row_group_memberships'), 'DELETE'), false)
	   FROM public.system_db_tables AS t
	  WHERE t.table_name = $1 AND COALESCE(NULLIF(t.schema_name, ''), 'public') = 'public'`, tableName).Scan(&tableUID, &mayDelete)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("error checking row-group memberships of %s: %w", tableName, err)
	}
	if !mayDelete {
		return nil
	}
	query := `DELETE FROM public.system_row_group_memberships AS memberships
	  WHERE memberships.table_uid = $1 AND memberships.row_id = ANY($2::bigint[])`
	if tableName == "system_config" {
		// A setting's membership also names the setting's key, and a restored
		// setting may carry a stale row number: a keyed membership belongs to
		// its key, not its number (the same rule as the daily sweep).
		query = `DELETE FROM public.system_row_group_memberships AS memberships
		  WHERE memberships.table_uid = $1 AND (
		    (memberships.target_stable_key IS NULL AND memberships.row_id = ANY($2::bigint[]))
		    OR (memberships.target_stable_key IS NOT NULL AND NOT EXISTS (
		      SELECT 1 FROM public.system_config AS settings WHERE settings.key = memberships.target_stable_key)))`
	}
	if _, err := tx.Exec(query, tableUID, pq.Array(intIDsToInt64(ids))); err != nil {
		return fmt.Errorf("error removing row-group memberships of deleted %s rows: %w", tableName, err)
	}
	return nil
}
