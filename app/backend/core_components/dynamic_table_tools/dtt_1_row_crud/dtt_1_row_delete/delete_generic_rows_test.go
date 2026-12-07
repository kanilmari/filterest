// delete_generic_rows_test.go
// Unit tests for the dtt_1_row_delete package.
// Uses httptest for handler guard branches and a database/sql driver double for the extracted transaction-level helpers.
// Keeps exact counts, savepoint rollback and logging regressions together.
package dtt_1_row_delete

import (
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"github.com/lib/pq"
)

func TestDeleteGenericRowsHappyPath(t *testing.T) {
	_, tx, state := openDelRowTx(t, membershipCleanupDenied(), []queuedExec{
		{},                                       // generic delete SAVEPOINT
		{rowsAffected: 2, setRowsAffected: true}, // DELETE FROM table
		{},                                       // generic delete RELEASE SAVEPOINT
		{},                                       // deletion log SAVEPOINT
		{},                                       // logDeletionsToLog INSERT
		{},                                       // deletion log RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, "users", []int{10, 20}, "42", "admin", 42)
	if err != nil {
		t.Fatalf("deleteGenericRows returned error: %v", err)
	}
	if len(state.execCalls) != 6 {
		t.Fatalf("exec calls = %d, want 6", len(state.execCalls))
	}
	if state.execCalls[0] != "SAVEPOINT generic_row_delete" {
		t.Fatalf("exec[0] = %q, want generic delete SAVEPOINT", state.execCalls[0])
	}
	if !strings.Contains(state.execCalls[1], `DELETE FROM "users" WHERE "users"."id" IN`) {
		t.Fatalf("exec[1] = %q, want DELETE statement", state.execCalls[1])
	}
	if state.execCalls[2] != "RELEASE SAVEPOINT generic_row_delete" {
		t.Fatalf("exec[2] = %q, want generic delete RELEASE before logging", state.execCalls[2])
	}
	if state.execCalls[3] != "SAVEPOINT deletion_log_insert" {
		t.Fatalf("exec[3] = %q, want deletion log SAVEPOINT", state.execCalls[3])
	}
	if !strings.Contains(state.execCalls[4], "INSERT INTO deletion_log") {
		t.Fatalf("exec[4] = %q, want deletion log INSERT", state.execCalls[4])
	}
}

func TestDeleteGenericRowsRepeatsLegacyMutationPolicyInDelete(t *testing.T) {
	_, tx, state := openDelRowTx(t, []queuedQuery{
		{cols: []string{"column_name"}, rows: [][]driver.Value{{"published"}}},
		{cols: []string{"exists"}, rows: [][]driver.Value{{true}}},
		{cols: []string{"row_policy_owner_column"}, rows: [][]driver.Value{{"user_id"}}},
		{cols: []string{"column_name"}, rows: [][]driver.Value{{"id"}, {"user_id"}, {"published"}}},
		membershipCleanupDenied()[0],
	}, []queuedExec{
		{}, // generic delete SAVEPOINT
		{}, // DELETE
		{}, // generic delete RELEASE SAVEPOINT
		{}, // deletion log SAVEPOINT
		{}, // deletion log INSERT
		{}, // deletion log RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, "articles", []int{7}, "42", "basic", 42)
	if err != nil {
		t.Fatalf("deleteGenericRows returned error: %v", err)
	}
	if len(state.execCalls) < 2 {
		t.Fatalf("exec calls = %#v, want guarded DELETE", state.execCalls)
	}
	deleteQuery := state.execCalls[1]
	if !strings.Contains(deleteQuery, `("articles"."published" = TRUE OR "articles"."user_id" = $2)`) {
		t.Fatalf("delete query = %q, want legacy flag-or-owner predicate", deleteQuery)
	}
}

func TestDeleteGenericRowsPropagatesExecError(t *testing.T) {
	wantErr := errors.New("delete boom")
	_, tx, state := openDelRowTx(t, nil, []queuedExec{
		{},             // SAVEPOINT
		{err: wantErr}, // DELETE fails
		{},             // ROLLBACK TO SAVEPOINT
		{},             // RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, "users", []int{1}, "system", "admin", 2)
	if err == nil || !strings.Contains(err.Error(), "error deleting rows") {
		t.Fatalf("err = %v, want wrapped delete error", err)
	}
	if len(state.execCalls) != 4 || state.execCalls[2] != "ROLLBACK TO SAVEPOINT generic_row_delete" || state.execCalls[3] != "RELEASE SAVEPOINT generic_row_delete" {
		t.Fatalf("exec calls = %#v, want failed DELETE rolled back and savepoint released", state.execCalls)
	}
	for _, call := range state.execCalls {
		if strings.Contains(call, "deletion_log") {
			t.Fatalf("deletion log call after failed DELETE: %q", call)
		}
	}
}

func TestDeleteGenericRowsPreservesForeignKeyViolationAfterRollback(t *testing.T) {
	databaseErr := &pq.Error{Code: "23503", Constraint: "child_parent_id_fkey"}
	_, tx, state := openDelRowTx(t, nil, []queuedExec{
		{},                 // SAVEPOINT
		{err: databaseErr}, // DELETE fails due to a referencing row
		{},                 // ROLLBACK TO SAVEPOINT
		{},                 // RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, "users", []int{1}, "system", "admin", 2)
	var gotDatabaseErr *pq.Error
	if !errors.As(err, &gotDatabaseErr) || gotDatabaseErr.Code != "23503" {
		t.Fatalf("err = %v, want preserved PostgreSQL 23503 error", err)
	}
	if len(state.execCalls) != 4 || state.execCalls[2] != "ROLLBACK TO SAVEPOINT generic_row_delete" || state.execCalls[3] != "RELEASE SAVEPOINT generic_row_delete" {
		t.Fatalf("exec calls = %#v, want failed DELETE rolled back and savepoint released", state.execCalls)
	}
}

func TestDeleteGenericRowsRollsBackWhenRowsAffectedFails(t *testing.T) {
	wantErr := errors.New("rows affected unavailable")
	_, tx, state := openDelRowTx(t, nil, []queuedExec{
		{},                         // SAVEPOINT
		{rowsAffectedErr: wantErr}, // DELETE result cannot be verified
		{},                         // ROLLBACK TO SAVEPOINT
		{},                         // RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, "users", []int{1}, "system", "admin", 2)
	if err == nil || !strings.Contains(err.Error(), "error verifying deleted rows") {
		t.Fatalf("err = %v, want wrapped RowsAffected error", err)
	}
	if len(state.execCalls) != 4 || state.execCalls[2] != "ROLLBACK TO SAVEPOINT generic_row_delete" || state.execCalls[3] != "RELEASE SAVEPOINT generic_row_delete" {
		t.Fatalf("exec calls = %#v, want unverifiable DELETE rolled back and savepoint released", state.execCalls)
	}
	for _, call := range state.execCalls {
		if strings.Contains(call, "deletion_log") {
			t.Fatalf("deletion log call after unverifiable DELETE: %q", call)
		}
	}
}

func TestDeleteGenericRowsContinuesWhenDeletionLogInsertFails(t *testing.T) {
	_, tx, state := openDelRowTx(t, membershipCleanupDenied(), []queuedExec{
		{},                        // generic delete SAVEPOINT
		{},                        // DELETE FROM table
		{},                        // generic delete RELEASE SAVEPOINT
		{},                        // deletion log SAVEPOINT
		{err: errors.New("boom")}, // deletion log INSERT
		{},                        // deletion log ROLLBACK TO SAVEPOINT
		{},                        // deletion log RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, "users", []int{10}, "42", "admin", 42)
	if err != nil {
		t.Fatalf("deleteGenericRows returned error: %v", err)
	}
	if len(state.execCalls) != 7 {
		t.Fatalf("exec calls = %d, want 7", len(state.execCalls))
	}
	if state.execCalls[2] != "RELEASE SAVEPOINT generic_row_delete" {
		t.Fatalf("exec[2] = %q, want generic delete RELEASE", state.execCalls[2])
	}
	if state.execCalls[3] != "SAVEPOINT deletion_log_insert" {
		t.Fatalf("exec[3] = %q, want deletion log SAVEPOINT", state.execCalls[3])
	}
	if state.execCalls[5] != "ROLLBACK TO SAVEPOINT deletion_log_insert" {
		t.Fatalf("exec[5] = %q, want deletion log ROLLBACK TO SAVEPOINT", state.execCalls[5])
	}
}

func TestDeleteGenericRowsSkipsDeletionLogForSystemTable(t *testing.T) {
	// When tableName is a system table, logDeletionsToLog skips after the guarded DELETE.
	_, tx, state := openDelRowTx(t, membershipCleanupDenied(), []queuedExec{
		{}, // SAVEPOINT
		{}, // DELETE
		{}, // RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, "system_db_tables", []int{1}, "system", "admin", 2)
	if err != nil {
		t.Fatalf("deleteGenericRows returned error: %v", err)
	}
	if len(state.execCalls) != 3 {
		t.Fatalf("exec calls = %d, want 3 (guarded DELETE only)", len(state.execCalls))
	}
}

func TestDeleteGenericRowsExcludesArticleSettingAndRollsBackMixedDelete(t *testing.T) {
	_, tx, state := openDelRowTx(t, nil, []queuedExec{
		{},                                       // SAVEPOINT
		{rowsAffected: 1, setRowsAffected: true}, // only the ordinary setting matched
		{},                                       // ROLLBACK TO SAVEPOINT
		{},                                       // RELEASE SAVEPOINT
	})
	err := deleteGenericRows(tx, "system_config", []int{10, 20, 20}, "42", "admin", 42)
	var forbidden *forbiddenError
	if !errors.As(err, &forbidden) {
		t.Fatal("protected setting did not refuse the whole request", err)
	}
	if len(state.execCalls) != 4 || !strings.Contains(state.execCalls[1], `AND "system_config".key IS DISTINCT FROM $4`) ||
		state.execCalls[2] != "ROLLBACK TO SAVEPOINT generic_row_delete" || state.execCalls[3] != "RELEASE SAVEPOINT generic_row_delete" {
		t.Fatal("final DELETE protection or partial rollback missing", state.execCalls)
	}
}

func TestDeleteGenericRowsRlsPilotRejectsPartialDelete(t *testing.T) {
	_, tx, state := openDelRowTx(t, nil, []queuedExec{
		{},                                       // SAVEPOINT
		{rowsAffected: 1, setRowsAffected: true}, // partial DELETE
		{},                                       // ROLLBACK TO SAVEPOINT
		{},                                       // RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, deleteRLSPilotTableName, []int{10, 20}, "42", "basic", 42)
	if err == nil {
		t.Fatalf("deleteGenericRows returned nil, want forbidden error")
	}
	var fe *forbiddenError
	if !errors.As(err, &fe) {
		t.Fatalf("err = %v, want forbiddenError", err)
	}
	if len(state.execCalls) != 4 {
		t.Fatalf("exec calls = %d, want SAVEPOINT, DELETE, ROLLBACK TO, RELEASE", len(state.execCalls))
	}
	if state.execCalls[0] != "SAVEPOINT generic_row_delete" ||
		!strings.Contains(state.execCalls[1], `DELETE FROM "app_service_catalog" WHERE "app_service_catalog"."id" IN`) ||
		!strings.Contains(state.execCalls[1], `"app_service_catalog"."user_id" = $3`) ||
		state.execCalls[2] != "ROLLBACK TO SAVEPOINT generic_row_delete" ||
		state.execCalls[3] != "RELEASE SAVEPOINT generic_row_delete" {
		t.Fatalf("exec calls = %#v, want partial DELETE fully rolled back", state.execCalls)
	}
	for _, call := range state.execCalls {
		if strings.Contains(call, "deletion_log") {
			t.Fatalf("deletion log call after partial DELETE: %q", call)
		}
	}
}

func TestDeleteGenericRowsRlsPilotAllowsExactDeleteAndLogsAfterward(t *testing.T) {
	_, tx, state := openDelRowTx(t, membershipCleanupDenied(), []queuedExec{
		{},                                       // generic delete SAVEPOINT
		{rowsAffected: 2, setRowsAffected: true}, // DELETE
		{},                                       // generic delete RELEASE SAVEPOINT
		{},                                       // deletion log SAVEPOINT
		{},                                       // deletion log INSERT
		{},                                       // deletion log RELEASE SAVEPOINT
	})

	err := deleteGenericRows(tx, deleteRLSPilotTableName, []int{10, 20}, "42", "basic", 42)
	if err != nil {
		t.Fatalf("deleteGenericRows returned error: %v", err)
	}
	if len(state.execCalls) != 6 {
		t.Fatalf("exec calls = %d, want 6", len(state.execCalls))
	}
	if state.execCalls[0] != "SAVEPOINT generic_row_delete" {
		t.Fatalf("exec[0] = %q, want generic delete SAVEPOINT", state.execCalls[0])
	}
	if !strings.Contains(state.execCalls[1], `DELETE FROM "app_service_catalog" WHERE "app_service_catalog"."id" IN`) ||
		!strings.Contains(state.execCalls[1], `"app_service_catalog"."user_id" = $3`) {
		t.Fatalf("exec[1] = %q, want DELETE statement", state.execCalls[1])
	}
	if state.execCalls[2] != "RELEASE SAVEPOINT generic_row_delete" {
		t.Fatalf("exec[2] = %q, want generic delete RELEASE", state.execCalls[2])
	}
	if state.execCalls[3] != "SAVEPOINT deletion_log_insert" || !strings.Contains(state.execCalls[4], "INSERT INTO deletion_log") {
		t.Fatalf("exec calls = %#v, want deletion log only after generic delete RELEASE", state.execCalls)
	}
}

// ── revokeColumnPrivileges tests ───────────────────────────────────────

// membershipCleanupDenied answers the row-group membership privilege check for
// a pool that may not remove memberships (basic or guest).
func membershipCleanupDenied() []queuedQuery {
	return []queuedQuery{{cols: []string{"table_uid", "may_delete"}, rows: [][]driver.Value{{int64(104), false}}}}
}

// A deleted row's row-group memberships go in the same transaction when the
// pool may remove them (the administrator pool).
func TestDeleteGenericRowsRemovesRowGroupMembershipsOfDeletedRows(t *testing.T) {
	_, tx, state := openDelRowTx(t, []queuedQuery{
		{cols: []string{"table_uid", "may_delete"}, rows: [][]driver.Value{{int64(104), true}}},
	}, []queuedExec{
		{},                                       // generic delete SAVEPOINT
		{rowsAffected: 2, setRowsAffected: true}, // DELETE FROM table
		{},                                       // generic delete RELEASE SAVEPOINT
		{},                                       // row-group memberships DELETE
		{},                                       // deletion log SAVEPOINT
		{},                                       // deletion log INSERT
		{},                                       // deletion log RELEASE SAVEPOINT
	})

	if err := deleteGenericRows(tx, "users", []int{10, 20}, "42", "admin", 42); err != nil {
		t.Fatalf("deleteGenericRows returned error: %v", err)
	}
	if len(state.queryCalls) != 1 || !strings.Contains(state.queryCalls[0], "has_table_privilege") {
		t.Fatalf("query calls = %#v, want the membership privilege check", state.queryCalls)
	}
	if len(state.execCalls) != 7 || !strings.Contains(state.execCalls[3], "DELETE FROM public.system_row_group_memberships") {
		t.Fatalf("exec calls = %#v, want memberships removed after the verified DELETE", state.execCalls)
	}
}

// A pool without the right to remove memberships still deletes the row; the
// daily retention round removes its memberships instead.
func TestDeleteGenericRowsLeavesMembershipsToTheDailyRoundForLimitedPools(t *testing.T) {
	_, tx, state := openDelRowTx(t, membershipCleanupDenied(), []queuedExec{
		{}, {rowsAffected: 1, setRowsAffected: true}, {}, {}, {}, {},
	})
	// The role decides the row predicate; the pool's database privilege decides the cleanup.
	if err := deleteGenericRows(tx, "users", []int{10}, "42", "admin", 42); err != nil {
		t.Fatalf("deleteGenericRows returned error: %v", err)
	}
	if len(state.queryCalls) != 1 || len(state.execCalls) != 6 {
		t.Fatalf("calls = %#v / %#v, want one privilege check and no membership DELETE", state.queryCalls, state.execCalls)
	}
	for _, call := range state.execCalls {
		if strings.Contains(call, "system_row_group_memberships") {
			t.Fatalf("limited pool tried to remove memberships: %q", call)
		}
	}
}

// A setting's membership also names the setting's key, and a restored setting
// can carry a stale row number. A keyed membership therefore goes when its key
// no longer names a setting, whatever its number says.
func TestDeleteGenericRowsKeepsMembershipsOfSettingsThatStillExist(t *testing.T) {
	_, tx, state := openDelRowTx(t, []queuedQuery{
		{cols: []string{"table_uid", "may_delete"}, rows: [][]driver.Value{{int64(7), true}}},
	}, []queuedExec{
		{}, {rowsAffected: 1, setRowsAffected: true}, {}, {}, {}, {}, {},
	})
	if err := deleteGenericRows(tx, "system_config", []int{10}, "42", "admin", 42); err != nil {
		t.Fatalf("deleteGenericRows returned error: %v", err)
	}
	cleanup := state.execCalls[3]
	if !strings.Contains(cleanup, "DELETE FROM public.system_row_group_memberships") ||
		!strings.Contains(cleanup, "memberships.target_stable_key IS NULL AND memberships.row_id = ANY($2::bigint[])") ||
		!strings.Contains(cleanup, "memberships.target_stable_key IS NOT NULL AND NOT EXISTS") {
		t.Fatalf("settings cleanup = %q, want keyed memberships decided by their key", cleanup)
	}
}
