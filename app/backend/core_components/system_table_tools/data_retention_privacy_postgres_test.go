// data_retention_privacy_postgres_test.go
// Proves the daily retention round's fixed privacy rules on the shipped bootstrap.
// Uses the existing opt-in disposable PostgreSQL fixture; never an operator's database.
// Exists because the privacy notices quote these rules (owner decisions K112-K113).
package system_table_tools

import (
	"context"
	"database/sql"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/storagecleanup"
)

func privacyRetentionDB(t *testing.T) (*sql.DB, func(time.Time)) {
	t.Helper()
	db := frontPageDisposableDB(t)
	oldLifecycle := backend.DbLifecycle
	backend.DbLifecycle = db
	t.Cleanup(func() { backend.DbLifecycle = oldLifecycle })
	run := func(now time.Time) {
		t.Helper()
		if err := runDrainedDataRetentionPassAt(context.Background(), db, now); err != nil {
			t.Fatal(err)
		}
	}
	return db, run
}

// The deleted-files sweep runs with the daily round and follows its switch.
func TestDailyRetentionSweepsDeletedFilesOnlyWhenAutomaticRetentionIsOnPostgres(t *testing.T) {
	db, run := privacyRetentionDB(t)
	var calls []time.Time
	original := pruneExpiredDeletedStorage
	pruneExpiredDeletedStorage = func(now time.Time) (storagecleanup.DeletedStorageRetentionResult, error) {
		calls = append(calls, now)
		return storagecleanup.DeletedStorageRetentionResult{}, nil
	}
	t.Cleanup(func() { pruneExpiredDeletedStorage = original })
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	frontPageExec(t, db, `UPDATE system_config SET boolean_value=false WHERE key='automatic_data_retention_enabled'`)
	run(now)
	if len(calls) != 0 {
		t.Fatal("deleted files were swept while automatic retention was off")
	}
	// No configured policies must not stop the fixed rules.
	frontPageExec(t, db, `UPDATE system_config SET boolean_value=true WHERE key='automatic_data_retention_enabled';
	 UPDATE system_config SET json_value='[]'::jsonb WHERE key='data_retention_policies'`)
	run(now)
	if len(calls) != 1 || !calls[0].Equal(now) {
		t.Fatal("deleted files were not swept by the daily round", calls)
	}
}

// The file sweep holds its own lock in a session that runs nothing else, so no
// cancelled database batch can end it mid-sweep, and two servers sharing one
// archive never sweep it at once (Codex review round 2, P1).
func TestDeletedFilesSweepRunsOnlyUnderItsOwnLockPostgres(t *testing.T) {
	db, run := privacyRetentionDB(t)
	var calls int
	original := pruneExpiredDeletedStorage
	pruneExpiredDeletedStorage = func(time.Time) (storagecleanup.DeletedStorageRetentionResult, error) {
		calls++
		return storagecleanup.DeletedStorageRetentionResult{}, nil
	}
	t.Cleanup(func() { pruneExpiredDeletedStorage = original })
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	// Another server is sweeping the shared archive.
	other, err := db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	var locked bool
	if err := other.QueryRowContext(context.Background(), `SELECT pg_try_advisory_lock($1)`, dataRetentionFileSweepLockKey).Scan(&locked); err != nil || !locked {
		t.Fatal("could not take the file-sweep lock", err)
	}
	run(now)
	if calls != 0 {
		t.Fatal("the archive was swept while another session held its lock")
	}
	if _, err := other.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, dataRetentionFileSweepLockKey); err != nil {
		t.Fatal(err)
	}
	run(now)
	if calls != 1 {
		t.Fatal("the archive was not swept once its lock was free", calls)
	}
	// The round leaves the lock free for the next one.
	if err := other.QueryRowContext(context.Background(), `SELECT pg_try_advisory_lock($1)`, dataRetentionFileSweepLockKey).Scan(&locked); err != nil || !locked {
		t.Fatal("the round kept the file-sweep lock", err)
	}
}

// A site may limit the administrator pool to one connection. The file sweep's
// own session is taken only after the database round has returned its session
// to the pool (Codex delta check 2, P2).
func TestDeletedFilesSweepRunsWithAOneConnectionPoolPostgres(t *testing.T) {
	db := frontPageDisposableDB(t)
	var socket string
	if err := db.QueryRow(`SELECT setting FROM pg_settings WHERE name='unix_socket_directories'`).Scan(&socket); err != nil {
		t.Fatal(err)
	}
	// Production keeps a separate lifecycle pool; here it must not share the
	// one-connection limit either.
	lifecycle, err := sql.Open("postgres", "host="+socket+" port=15491 user=fixture_owner dbname=postgres sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { lifecycle.Close() })
	oldLifecycle := backend.DbLifecycle
	backend.DbLifecycle = lifecycle
	t.Cleanup(func() { backend.DbLifecycle = oldLifecycle })
	db.SetMaxOpenConns(1)
	var calls int
	original := pruneExpiredDeletedStorage
	pruneExpiredDeletedStorage = func(time.Time) (storagecleanup.DeletedStorageRetentionResult, error) {
		calls++
		return storagecleanup.DeletedStorageRetentionResult{}, nil
	}
	t.Cleanup(func() { pruneExpiredDeletedStorage = original })
	if err := runDrainedDataRetentionPassAt(context.Background(), db, time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("the archive was not swept with a one-connection pool", calls)
	}
}

func stubDeletedStorageSweep(t *testing.T) {
	t.Helper()
	original := pruneExpiredDeletedStorage
	pruneExpiredDeletedStorage = func(time.Time) (storagecleanup.DeletedStorageRetentionResult, error) {
		return storagecleanup.DeletedStorageRetentionResult{}, nil
	}
	t.Cleanup(func() { pruneExpiredDeletedStorage = original })
}

func deletionLogDeleters(t *testing.T, db *sql.DB) map[string]sql.NullString {
	t.Helper()
	rows, err := db.Query(`SELECT record_id, deleted_by FROM deletion_log WHERE table_name='k113_rows'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	deleters := map[string]sql.NullString{}
	for rows.Next() {
		var id string
		var deleter sql.NullString
		if err := rows.Scan(&id, &deleter); err != nil {
			t.Fatal(err)
		}
		deleters[id] = deleter
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return deleters
}

// K113: after 90 days the record says only that the row was deleted, not who did it.
func TestDailyRetentionClearsTheDeleterAfter90DaysAndKeepsTheRecordPostgres(t *testing.T) {
	db, run := privacyRetentionDB(t)
	stubDeletedStorageSweep(t)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	cutoff := now.Add(-90 * 24 * time.Hour)
	if _, err := db.Exec(`INSERT INTO deletion_log(table_name,record_id,deleted_at,deleted_by) VALUES
	 ('k113_rows','old',$1::timestamptz - interval '1 second','42'),
	 ('k113_rows','edge',$1::timestamptz,'43'),
	 ('k113_rows','fresh',$1::timestamptz + interval '1 day','44'),
	 ('k113_rows','system',$1::timestamptz - interval '200 days','system'),
	 ('k113_rows','held',$1::timestamptz - interval '10 days','45')`, cutoff); err != nil {
		t.Fatal(err)
	}

	frontPageExec(t, db, `UPDATE system_config SET boolean_value=false WHERE key='automatic_data_retention_enabled'`)
	run(now)
	if got := deletionLogDeleters(t, db); got["old"].String != "42" {
		t.Fatal("deleter cleared while automatic retention was off", got)
	}

	frontPageExec(t, db, `UPDATE system_config SET boolean_value=true WHERE key='automatic_data_retention_enabled'`)
	// A record locked by another transaction waits for a later round.
	locked, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer locked.Rollback()
	if _, err := locked.Exec(`SELECT 1 FROM deletion_log WHERE table_name='k113_rows' AND record_id='held' FOR UPDATE`); err != nil {
		t.Fatal(err)
	}
	run(now)
	got := deletionLogDeleters(t, db)
	if len(got) != 5 {
		t.Fatal("a deletion record itself was removed", got)
	}
	for id, want := range map[string]string{"edge": "43", "fresh": "44", "held": "45"} {
		if !got[id].Valid || got[id].String != want {
			t.Fatal("a deleter within 90 days or a locked record changed", id, got[id])
		}
	}
	for _, id := range []string{"old", "system"} {
		if got[id].Valid {
			t.Fatal("deleter kept after 90 days", id, got[id])
		}
	}
	if err := locked.Rollback(); err != nil {
		t.Fatal(err)
	}
	run(now.Add(11 * 24 * time.Hour))
	if got := deletionLogDeleters(t, db); got["held"].Valid {
		t.Fatal("the released record was not cleared on a later round", got["held"])
	}
}

func signInCodeOwners(t *testing.T, db *sql.DB) map[int]bool {
	t.Helper()
	rows, err := db.Query(`SELECT user_id FROM restricted.verification_codes WHERE user_id BETWEEN 9901 AND 9905`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	owners := map[int]bool{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		owners[id] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return owners
}

// A one-time code is usable for five minutes, but its row, with the address it
// was sent to, stayed for good: nothing called the cleanup. The daily round now
// removes codes that expired more than an hour ago, and keeps a code whose
// delivery is still under way (it carries no expiry until the e-mail is sent).
func TestDailyRetentionRemovesExpiredSignInCodesPostgres(t *testing.T) {
	db, run := privacyRetentionDB(t)
	stubDeletedStorageSweep(t)
	oldConfidential := backend.DbConfidential
	backend.DbConfidential = db
	t.Cleanup(func() { backend.DbConfidential = oldConfidential })
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	if _, err := db.Exec(`INSERT INTO restricted.verification_codes
	 (user_id, purpose, code_hash, target_email, created_at, expires_at) VALUES
	 (9901, 'login', 'h', 'expired@example.invalid', $1::timestamptz - interval '2 hours', $1::timestamptz - interval '115 minutes'),
	 (9902, 'login', 'h', 'recent@example.invalid', $1::timestamptz - interval '15 minutes', $1::timestamptz - interval '10 minutes'),
	 (9903, 'login', 'h', 'sending@example.invalid', $1::timestamptz - interval '1 minute', '-infinity'),
	 (9904, 'login', 'h', 'never-sent@example.invalid', $1::timestamptz - interval '2 hours', '-infinity'),
	 (9905, 'password_reset', 'h', 'active@example.invalid', $1::timestamptz - interval '1 minute', $1::timestamptz + interval '4 minutes')`, now); err != nil {
		t.Fatal(err)
	}

	frontPageExec(t, db, `UPDATE system_config SET boolean_value=false WHERE key='automatic_data_retention_enabled'`)
	run(now)
	if got := signInCodeOwners(t, db); len(got) != 5 {
		t.Fatal("codes removed while automatic retention was off", got)
	}

	frontPageExec(t, db, `UPDATE system_config SET boolean_value=true WHERE key='automatic_data_retention_enabled'`)
	run(now)
	got := signInCodeOwners(t, db)
	if got[9901] || got[9904] {
		t.Fatal("a code expired or left undelivered over an hour ago was kept", got)
	}
	if !got[9902] || !got[9903] || !got[9905] {
		t.Fatal("a recent, still sending or active code was removed", got)
	}
}

// Code-send and failed-attempt events were pruned only when the same account
// acted again. The daily round removes those older than 48 hours, past every
// limiter window, and keeps the recent ones the limits still count.
func TestDailyRetentionRemovesStaleCodeSendEventsPostgres(t *testing.T) {
	db, run := privacyRetentionDB(t)
	stubDeletedStorageSweep(t)
	oldConfidential := backend.DbConfidential
	backend.DbConfidential = db
	t.Cleanup(func() { backend.DbConfidential = oldConfidential })
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	var userID int
	if err := db.QueryRow(`SELECT id FROM system_users ORDER BY id LIMIT 1`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO restricted.otp_send_events (user_id, purpose, requested_at) VALUES
	 ($1, 'k8_old', $2::timestamptz - interval '3 days'),
	 ($1, 'k8_day', $2::timestamptz - interval '30 hours'),
	 ($1, 'k8_new', $2::timestamptz - interval '1 minute')`, userID, now); err != nil {
		t.Fatal(err)
	}
	purposes := func() map[string]bool {
		rows, err := db.Query(`SELECT purpose FROM restricted.otp_send_events WHERE purpose LIKE 'k8_%'`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		got := map[string]bool{}
		for rows.Next() {
			var purpose string
			if err := rows.Scan(&purpose); err != nil {
				t.Fatal(err)
			}
			got[purpose] = true
		}
		return got
	}
	frontPageExec(t, db, `UPDATE system_config SET boolean_value=false WHERE key='automatic_data_retention_enabled'`)
	run(now)
	if len(purposes()) != 3 {
		t.Fatal("events removed while automatic retention was off")
	}
	frontPageExec(t, db, `UPDATE system_config SET boolean_value=true WHERE key='automatic_data_retention_enabled'`)
	run(now)
	if got := purposes(); got["k8_old"] || !got["k8_day"] || !got["k8_new"] {
		t.Fatal("stale event kept or a counted event removed", got)
	}
}
