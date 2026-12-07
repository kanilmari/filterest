// row_group_membership_orphan_sweep.go
// Removes, in the daily retention round, row-group memberships whose row no longer exists.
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

// runRowGroupMembershipOrphanSweep runs the sweep in one short transaction. A
// busy table makes it wait for the next round; it never blocks the round.
func runRowGroupMembershipOrphanSweep(ctx context.Context, conn *sql.Conn) {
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
		if err := tx.QueryRowContext(ctx, `SELECT to_regprocedure('public.app_prune_orphan_row_group_memberships()') IS NOT NULL`).Scan(&present); err != nil || !present {
			return err
		}
		if err := tx.QueryRowContext(ctx, `SELECT public.app_prune_orphan_row_group_memberships()`).Scan(&removed); err != nil {
			return err
		}
		return tx.Commit()
	})
	if err != nil {
		log.Printf("[data-retention] removing row-group memberships of deleted rows failed: %v", err)
		return
	}
	if removed > 0 {
		log.Printf("[data-retention] removed %d row-group membership(s) of deleted rows", removed)
	}
}
