// data_retention_row_remover.go
// Previews and prunes rows according to validated data-retention policies.
// Bridges the policy registry, allowed table strategies, and DB-backed maintenance execution.
// Exists so automatic and manual retention runs share one safe deletion engine.
package system_table_tools

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/runtime_grants"
	"easelect/backend/core_components/shutdown_jobs"
	"easelect/backend/core_components/storagecleanup"

	"github.com/lib/pq"
)

const (
	dataRetentionDeleteStrategyGeneric        = "generic"
	dataRetentionDeleteStrategyTickets        = "ticket_with_related_comments"
	dataRetentionDeleteStrategyLogBatch       = "log_batch"
	dataRetentionAutomaticInterval            = 24 * time.Hour
	dataRetentionAutomaticInitialDelay        = 90 * time.Second
	dataRetentionAdvisoryLockKey        int64 = 80428021
	// dataRetentionFileSweepLockKey keeps two servers sharing one deleted-files
	// archive from sweeping it at once.
	dataRetentionFileSweepLockKey int64 = 80428022
)

var automaticDataRetentionLoopOnce sync.Once

type DataRetentionPolicyResult struct {
	PolicyName      string `json:"policy_name"`
	TableName       string `json:"table_name"`
	TimestampColumn string `json:"timestamp_column"`
	FilterColumn    string `json:"filter_column,omitempty"`
	FilterValue     string `json:"filter_value,omitempty"`
	Mode            string `json:"mode"`
	KeepYears       int    `json:"keep_years"`
	KeepDays        int    `json:"keep_days,omitempty"`
	Cutoff          string `json:"cutoff"`
	Present         bool   `json:"present"`
	Enabled         bool   `json:"enabled"`
	MatchedRows     int64  `json:"matched_rows"`
	DeletedRows     int64  `json:"deleted_rows"`
	SkippedReason   string `json:"skipped_reason,omitempty"`
	PolicyNote      string `json:"policy_note,omitempty"`
}

type DataRetentionResponse struct {
	DryRun       bool                        `json:"dry_run"`
	RanAt        string                      `json:"ran_at"`
	Results      []DataRetentionPolicyResult `json:"results"`
	TotalMatched int64                       `json:"total_matched"`
	TotalDeleted int64                       `json:"total_deleted"`
}

// StartAutomaticDataRetentionLoop starts the background retention loop exactly once.
func StartAutomaticDataRetentionLoop(db *sql.DB) {
	if db == nil {
		return
	}

	automaticDataRetentionLoopOnce.Do(func() {
		go func() {
			timer := time.NewTimer(dataRetentionAutomaticInitialDelay)
			defer timer.Stop()
			<-timer.C
			runAutomaticDataRetentionPass(db)

			ticker := time.NewTicker(dataRetentionAutomaticInterval)
			defer ticker.Stop()
			for range ticker.C {
				runAutomaticDataRetentionPass(db)
			}
		}()
	})
}

func runAutomaticDataRetentionPass(db *sql.DB) {
	// An application stop refuses new passes and waits for one already running.
	done, ok := shutdown_jobs.BeginPass("data retention")
	if !ok {
		return
	}
	defer done()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	err := runDrainedDataRetentionPass(ctx, db)
	if err != nil {
		log.Printf("[data-retention] admission/prune failed: %v", err)
	}
}

func runDrainedDataRetentionPass(ctx context.Context, db *sql.DB) error {
	return runDrainedDataRetentionPassAt(ctx, db, time.Now())
}

func runDrainedDataRetentionPassAt(ctx context.Context, db *sql.DB, now time.Time) error {
	ran, err := runDatabaseRetentionAt(ctx, db, now)
	// The file sweep needs a session of its own. It starts once the database
	// round has returned its session to the pool, so a site that limits the
	// administrator pool to one connection is served too. Files run outside the
	// database round's 20-second budget.
	if ran {
		runDeletedStorageRetentionUnderItsLock(db, now)
	}
	return err
}

// runDatabaseRetentionAt runs the database rules and reports whether this
// server ran the round (automatic retention on and the round lock taken).
func runDatabaseRetentionAt(ctx context.Context, db *sql.DB, now time.Time) (bool, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	locked := false
	// A dedicated retention session prevents overlapping passes while each
	// policy commits independently and releases lifecycle admission between phases.
	defer func() {
		if !locked {
			return
		}
		releaseCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var released bool
		err := runtime_grants.WithRequestBarrier(releaseCtx, backend.DbLifecycle, func(ctx context.Context) error {
			return conn.QueryRowContext(ctx, `SELECT pg_advisory_unlock($1)`, dataRetentionAdvisoryLockKey).Scan(&released)
		})
		if err != nil || !released {
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
	}()
	var policies []dataRetentionPolicy
	var policyErr error
	err = runtime_grants.WithRequestBarrier(ctx, backend.DbLifecycle, func(ctx context.Context) error {
		q := dbutils.BindQueryContext(ctx, conn)
		enabled, err := isAutomaticDataRetentionEnabled(q)
		if err != nil || !enabled {
			return err
		}
		// A damaged policy setting stops only the configured policies: the fixed
		// privacy rounds below still run while automatic retention is on.
		policies, policyErr = loadDataRetentionPolicies(q)
		return conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, dataRetentionAdvisoryLockKey).Scan(&locked)
	})
	if err != nil || !locked {
		return false, err
	}
	// Fixed privacy rules come first, so a long policy backlog cannot use up the
	// shared budget before them.
	runDeletionLogDeleterRetention(ctx, conn, now)
	runRowGroupMembershipOrphanSweep(ctx, conn)
	runExpiredVerificationCodeRetention(ctx, now)
	if err := runAutomaticDataRetentionPolicies(ctx, conn, policies, now); err != nil && policyErr == nil {
		policyErr = err
	}
	return true, policyErr
}

func runAutomaticDataRetentionPolicies(ctx context.Context, conn *sql.Conn, policies []dataRetentionPolicy, now time.Time) error {
	var totalDeleted int64
	defer func() {
		if totalDeleted > 0 {
			log.Printf("[data-retention] automatic prune deleted %d row(s)", totalDeleted)
		}
	}()
	for _, policy := range policies {
		if !policy.Enabled {
			continue
		}
		batchLimit := 1
		if dataRetentionTableSpecs[policy.TableName].DeleteStrategy == dataRetentionDeleteStrategyLogBatch {
			batchLimit = dataRetentionLogBatchesPerPass
		}
		for batch := 0; batch < batchLimit; batch++ {
			deleted, err := runAutomaticDataRetentionBatch(ctx, conn, policy, now)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				// A busy optional log must not prevent other policies making progress.
				log.Printf("[data-retention] policy %s batch failed: %v", policy.Name, err)
				break
			}
			totalDeleted += deleted
			if deleted < dataRetentionLogBatchSize {
				break
			}
		}
	}
	return nil
}

// pruneExpiredDeletedStorage is the deleted-media sweep (K112); tests replace it.
var pruneExpiredDeletedStorage = storagecleanup.PruneExpiredDeletedStorage

// runDeletedStorageRetentionUnderItsLock sweeps the archive while a session of
// its own holds the file-sweep lock, so two servers sharing one archive never
// sweep it at once. That session runs nothing else during the sweep, and its
// lock query carries no deadline: a deadline's cancellation could otherwise end
// the session, and the lock with it, after the lock was granted.
func runDeletedStorageRetentionUnderItsLock(db *sql.DB, now time.Time) {
	acquireCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := db.Conn(acquireCtx)
	if err != nil {
		log.Printf("[data-retention] deleted-files archive round skipped: %v", err)
		return
	}
	defer conn.Close()
	locked := false
	err = runtime_grants.WithRequestBarrier(acquireCtx, backend.DbLifecycle, func(ctx context.Context) error {
		return conn.QueryRowContext(context.WithoutCancel(ctx), `SELECT pg_try_advisory_lock($1)`, dataRetentionFileSweepLockKey).Scan(&locked)
	})
	if locked {
		// Installed before anything else can return, so the lock never goes
		// back to the pool with the session.
		defer releaseDeletedStorageSweepLock(conn)
	}
	if err != nil {
		log.Printf("[data-retention] deleted-files archive round skipped: %v", err)
		return
	}
	if !locked {
		// Another server is sweeping the shared archive.
		return
	}
	runDeletedStorageRetention(now)
}

// releaseDeletedStorageSweepLock unlocks the file-sweep lock; if that fails, the
// session is discarded, which releases the lock instead.
func releaseDeletedStorageSweepLock(conn *sql.Conn) {
	unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var released bool
	err := runtime_grants.WithRequestBarrier(unlockCtx, backend.DbLifecycle, func(ctx context.Context) error {
		return conn.QueryRowContext(ctx, `SELECT pg_advisory_unlock($1)`, dataRetentionFileSweepLockKey).Scan(&released)
	})
	if err != nil || !released {
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}
}

// runDeletedStorageRetention removes media archived more than 90 days ago. It
// logs counts only, never file names or contents.
func runDeletedStorageRetention(now time.Time) {
	result, err := pruneExpiredDeletedStorage(now)
	if err != nil {
		log.Printf("[data-retention] deleted-files archive round failed: %v", err)
	}
	if result != (storagecleanup.DeletedStorageRetentionResult{}) {
		log.Printf("[data-retention] deleted-files archive: removed %d file(s) and %d empty folder(s); skipped %d link(s) or special file(s); %d failure(s)",
			result.RemovedFiles, result.RemovedFolders, result.SkippedEntries, result.Failures)
	}
}

func tryAcquireDataRetentionAdvisoryLock(q dbutils.Querier) (bool, error) {
	var locked bool
	if err := q.QueryRow(`SELECT pg_try_advisory_xact_lock($1)`, dataRetentionAdvisoryLockKey).Scan(&locked); err != nil {
		return false, err
	}
	return locked, nil
}

func parseDataRetentionPoliciesQuery(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, ",")
}

func runDataRetentionAt(q dbutils.Querier, policies []dataRetentionPolicy, dryRun bool, now time.Time) (DataRetentionResponse, error) {
	response := DataRetentionResponse{
		DryRun:  dryRun,
		RanAt:   now.Format(time.RFC3339),
		Results: make([]DataRetentionPolicyResult, 0, len(policies)),
	}

	for _, policy := range policies {
		if err := validateDataRetentionExecutionPolicy(policy); err != nil {
			return response, err
		}
		spec := dataRetentionTableSpecs[policy.TableName]
		result := DataRetentionPolicyResult{
			PolicyName:      policy.Name,
			TableName:       policy.TableName,
			TimestampColumn: policy.TimestampColumn,
			FilterColumn:    policy.FilterColumn,
			FilterValue:     policy.FilterValueLabel,
			Mode:            policy.Mode,
			KeepYears:       policy.KeepYears,
			KeepDays:        policy.KeepDays,
			Cutoff:          resolveDataRetentionPolicyCutoff(policy, now).Format(time.RFC3339),
			Enabled:         policy.Enabled,
			PolicyNote:      policy.Description,
		}

		if !policy.Enabled {
			result.SkippedReason = "policy disabled"
			response.Results = append(response.Results, result)
			continue
		}

		exists, err := logRetentionTableExists(q, spec.TableName)
		if err != nil {
			return response, err
		}
		if !exists {
			result.SkippedReason = "table missing in current instance"
			response.Results = append(response.Results, result)
			continue
		}
		result.Present = true

		cutoff := resolveDataRetentionPolicyCutoff(policy, now)
		matchedRows, err := countRowsForDataRetentionPolicy(q, policy, cutoff)
		if err != nil {
			return response, err
		}
		result.MatchedRows = matchedRows
		response.TotalMatched += matchedRows

		if !dryRun && matchedRows > 0 {
			deletedRows, err := deleteRowsForDataRetentionPolicy(q, policy, cutoff)
			if err != nil {
				return response, err
			}
			result.DeletedRows = deletedRows
			response.TotalDeleted += deletedRows
		}

		response.Results = append(response.Results, result)
	}

	return response, nil
}

func countRowsForDataRetentionPolicy(q dbutils.Querier, policy dataRetentionPolicy, cutoff time.Time) (int64, error) {
	spec := dataRetentionTableSpecs[policy.TableName]
	switch spec.DeleteStrategy {
	case dataRetentionDeleteStrategyTickets:
		return countTicketRowsForDataRetention(q, policy, cutoff)
	default:
		return countGenericRowsForDataRetention(q, policy, cutoff)
	}
}

func deleteRowsForDataRetentionPolicy(q dbutils.Querier, policy dataRetentionPolicy, cutoff time.Time) (int64, error) {
	spec := dataRetentionTableSpecs[policy.TableName]
	switch spec.DeleteStrategy {
	case dataRetentionDeleteStrategyLogBatch:
		return deleteLogRowsForDataRetentionBatch(q, policy, cutoff)
	case dataRetentionDeleteStrategyTickets:
		return deleteTicketRowsForDataRetention(q, policy, cutoff)
	default:
		return deleteGenericRowsForDataRetention(q, policy, cutoff)
	}
}

func countGenericRowsForDataRetention(q dbutils.Querier, policy dataRetentionPolicy, cutoff time.Time) (int64, error) {
	whereClause, args := buildGenericDataRetentionWhereClause(policy, cutoff)
	query := fmt.Sprintf(`SELECT COUNT(*) FROM "%s" WHERE %s`, policy.TableName, whereClause)

	var count int64
	if err := q.QueryRow(query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("generic data retention count failed for %s: %w", policy.TableName, err)
	}
	return count, nil
}

func deleteGenericRowsForDataRetention(q dbutils.Querier, policy dataRetentionPolicy, cutoff time.Time) (int64, error) {
	whereClause, args := buildGenericDataRetentionWhereClause(policy, cutoff)
	query := fmt.Sprintf(`DELETE FROM "%s" WHERE %s`, policy.TableName, whereClause)

	result, err := q.Exec(query, args...)
	if err != nil {
		return 0, fmt.Errorf("generic data retention delete failed for %s: %w", policy.TableName, err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("generic data retention rows-affected failed for %s: %w", policy.TableName, err)
	}
	return deleted, nil
}

func buildGenericDataRetentionWhereClause(policy dataRetentionPolicy, cutoff time.Time) (string, []any) {
	clauses := []string{fmt.Sprintf(`"%s" < $1`, policy.TimestampColumn)}
	args := []any{cutoff}
	if policy.TableName == "dev_agent_task_runs" {
		// Active runs and pending reviews are work, not disposable history.
		clauses = append(clauses, `status IN ('succeeded', 'failed', 'canceled') AND finished_at < $1`)
	}

	if policy.FilterColumn != "" {
		clauses = append(clauses, fmt.Sprintf(`"%s" = $%d`, policy.FilterColumn, len(args)+1))
		args = append(args, policy.FilterValue)
	}

	return strings.Join(clauses, " AND "), args
}

func countTicketRowsForDataRetention(q dbutils.Querier, policy dataRetentionPolicy, cutoff time.Time) (int64, error) {
	whereClause, args := buildTicketDataRetentionWhereClause(policy, cutoff)
	query := fmt.Sprintf(`SELECT COUNT(*) FROM "dev_agent_tasks" WHERE %s`, whereClause)

	var count int64
	if err := q.QueryRow(query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("ticket data retention count failed: %w", err)
	}
	return count, nil
}

func deleteTicketRowsForDataRetention(q dbutils.Querier, policy dataRetentionPolicy, cutoff time.Time) (int64, error) {
	whereClause, args := buildTicketDataRetentionWhereClause(policy, cutoff)
	selectQuery := fmt.Sprintf(`SELECT id FROM "dev_agent_tasks" WHERE %s`, whereClause)

	rows, err := q.Query(selectQuery, args...)
	if err != nil {
		return 0, fmt.Errorf("ticket data retention candidate query failed: %w", err)
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return 0, fmt.Errorf("ticket data retention candidate scan failed: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("ticket data retention candidate rows failed: %w", err)
	}
	if len(ids) == 0 {
		return 0, nil
	}

	if _, err := q.Exec(`
		DELETE FROM system_comments
		WHERE `+dbutils.DatasetRecordMatchSQL("table_uid", "table_name", "$2")+`
		  AND row_id = ANY($1)
	`, pq.Array(ids), "dev_agent_tasks"); err != nil {
		return 0, fmt.Errorf("ticket comment retention delete failed: %w", err)
	}

	result, err := q.Exec(`
		DELETE FROM dev_agent_tasks
		WHERE id = ANY($1)
	`, pq.Array(ids))
	if err != nil {
		return 0, fmt.Errorf("ticket row retention delete failed: %w", err)
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("ticket row retention rows-affected failed: %w", err)
	}
	return deleted, nil
}

func buildTicketDataRetentionWhereClause(policy dataRetentionPolicy, cutoff time.Time) (string, []any) {
	args := []any{
		cutoff,
		pq.Array([]string{"done", "rejected", "archived", "to_be_deleted"}),
	}
	clauses := []string{
		fmt.Sprintf(`"%s" < $1`, policy.TimestampColumn),
		`status = ANY($2)`,
	}

	if policy.FilterColumn != "" {
		clauses = append(clauses, fmt.Sprintf(`"%s" = $%d`, policy.FilterColumn, len(args)+1))
		args = append(args, policy.FilterValue)
	}

	return strings.Join(clauses, " AND "), args
}
