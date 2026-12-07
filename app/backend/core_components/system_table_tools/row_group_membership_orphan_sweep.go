// row_group_membership_orphan_sweep.go
// Removes, in the daily retention round, row-group memberships and row-access rules whose row no
// longer exists (the latter through public.app_prune_orphan_row_access_rules(), migration 20261207011142).
// Bridges the round and public.app_prune_orphan_row_group_memberships(), the one definition of an
// orphan that the migration 20261207011140 also runs once.
// Exists because a membership points to its row by number only: deletes by a limited pool,
// foreign-key cascades and other delete paths leave memberships the generic delete cannot remove.
package system_table_tools

import (
	"context"
	"database/sql"
	"log"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/runtime_grants"
)

// runRowGroupMembershipOrphanSweep removes the memberships, and then the
// row-access rules, of rows that no longer exist.
func runRowGroupMembershipOrphanSweep(ctx context.Context, conn *sql.Conn) {
	runOrphanRowRecordSweep(ctx, conn, "app_prune_orphan_row_group_memberships", "row-group membership(s)")
	runOrphanRowRecordSweep(ctx, conn, "app_prune_orphan_row_access_rules", "row-access rule(s)")
}

// runOrphanRowRecordSweep runs one orphan function in one short transaction. A
// busy table makes it wait for the next round; it never blocks the round. The
// function name is a fixed identifier from this file, never request input.
func runOrphanRowRecordSweep(ctx context.Context, conn *sql.Conn, function, what string) {
	sweepCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	var removed int64
	err := runtime_grants.WithRequestBarrier(sweepCtx, backend.DbLifecycle, func(ctx context.Context) error {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, `SET LOCAL lock_timeout = '100ms'; SET LOCAL statement_timeout = '5s'`); err != nil {
			return err
		}
		var present bool
		if err := tx.QueryRowContext(ctx, `SELECT to_regprocedure('public.`+function+`()') IS NOT NULL`).Scan(&present); err != nil || !present {
			return err
		}
		if err := tx.QueryRowContext(ctx, `SELECT public.`+function+`()`).Scan(&removed); err != nil {
			return err
		}
		return tx.Commit()
	})
	if err != nil {
		log.Printf("[data-retention] removing %s of deleted rows failed: %v", what, err)
		return
	}
	if removed > 0 {
		log.Printf("[data-retention] removed %d %s of deleted rows", removed, what)
	}
}
