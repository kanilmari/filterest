// deletion_log_deleter_retention.go
// Clears who deleted a row from deletion records older than 90 days (owner decision K113).
// Bridges the daily automatic retention round and the deletion log the generic row delete writes.
// Exists because the record must outlive the deleter's identity: it keeps old exports from
// restoring intentionally deleted rows, and for that the row's identity alone is enough.
package system_table_tools

import (
	"context"
	"database/sql"
	"log"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/runtime_grants"
)

// deletionLogDeleterRetention is fixed, not a configurable policy: the privacy
// notices quote it. The automatic retention switch is the only way to stop it.
const deletionLogDeleterRetention = 90 * 24 * time.Hour

// runDeletionLogDeleterRetention empties deleted_by on records whose deletion is
// strictly older than the cutoff. Table, record id, time and reason stay.
func runDeletionLogDeleterRetention(ctx context.Context, conn *sql.Conn, now time.Time) {
	cutoff := now.Add(-deletionLogDeleterRetention)
	var total int64
	for batch := 0; batch < dataRetentionLogBatchesPerPass; batch++ {
		cleared, err := clearDeletionLogDeleterBatch(ctx, conn, cutoff)
		total += cleared
		if err != nil {
			log.Printf("[data-retention] clearing deleters from old deletion records failed: %v", err)
			break
		}
		if cleared < dataRetentionLogBatchSize {
			break
		}
	}
	if total > 0 {
		log.Printf("[data-retention] cleared the deleting user from %d deletion record(s) older than 90 days", total)
	}
}

// clearDeletionLogDeleterBatch follows the log batches' limits: one short
// transaction, locked rows skipped for a later round.
func clearDeletionLogDeleterBatch(ctx context.Context, conn *sql.Conn, cutoff time.Time) (int64, error) {
	batchCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	var cleared int64
	err := runtime_grants.WithRequestBarrier(batchCtx, backend.DbLifecycle, func(ctx context.Context) error {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, `SET LOCAL lock_timeout = '100ms'; SET LOCAL statement_timeout = '750ms'`); err != nil {
			return err
		}
		exists, err := logRetentionTableExists(dbutils.BindQueryContext(ctx, tx), "deletion_log")
		if err != nil || !exists {
			return err
		}
		result, err := tx.ExecContext(ctx, `WITH candidates AS (
			SELECT ctid FROM public.deletion_log
			WHERE deleted_by IS NOT NULL AND deleted_at < $1
			LIMIT $2 FOR UPDATE SKIP LOCKED
		)
		UPDATE public.deletion_log AS target SET deleted_by = NULL
		FROM candidates WHERE target.ctid = candidates.ctid`, cutoff, dataRetentionLogBatchSize)
		if err != nil {
			return err
		}
		if cleared, err = result.RowsAffected(); err != nil {
			return err
		}
		return tx.Commit()
	})
	return cleared, err
}
