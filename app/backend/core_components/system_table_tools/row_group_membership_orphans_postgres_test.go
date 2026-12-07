// row_group_membership_orphans_postgres_test.go
// Proves that memberships of deleted rows are removed and that live ones survive (bug fix, 7.12.2026).
// Uses the existing opt-in disposable PostgreSQL fixture, the shipped bootstrap and its migration.
// Exists because a membership points to its row by number only and nothing else removes it.
package system_table_tools

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const rowGroupOrphanMigration = "20261207011140_remove_row_group_memberships_of_deleted_rows.sql"

func TestOrphanRowGroupMembershipsAreRemovedAndLiveOnesKeptPostgres(t *testing.T) {
	db, run := privacyRetentionDB(t)
	stubDeletedStorageSweep(t)
	frontPageExec(t, db, `
	 INSERT INTO system_row_groups(id,slug,title) VALUES(9101,'bug-orphans','{"en":"Orphans"}');
	 CREATE TABLE public.orphan_rows(id bigint PRIMARY KEY);
	 CREATE TABLE public.orphan_text_rows(id text PRIMARY KEY);
	 CREATE TABLE public.orphan_rls_rows(id integer PRIMARY KEY);
	 INSERT INTO public.orphan_rows VALUES (1),(2);
	 INSERT INTO public.orphan_rls_rows VALUES (7);
	 INSERT INTO system_db_tables(table_uid,table_name,schema_name,folder_id) VALUES
	  (9101,'orphan_rows','public',1),(9102,'orphan_text_rows','public',1),
	  (9103,'orphan_rls_rows','public',1),(9104,'orphan_missing_rows','public',1);
	 INSERT INTO system_row_group_memberships(group_id,table_uid,row_id) VALUES
	  (9101,9101,1),(9101,9101,3),(9101,9102,5),(9101,9103,7),(9101,9104,8);
	 INSERT INTO system_config(key,boolean_value,value_type) VALUES('bug_orphan_setting',true,2);
	 INSERT INTO system_row_group_memberships(group_id,table_uid,row_id,target_stable_key)
	  SELECT 9101,table_uid,987654,'bug_orphan_setting' FROM system_db_tables WHERE table_name='system_config';
	 INSERT INTO system_row_group_memberships(group_id,table_uid,row_id,target_stable_key)
	  SELECT 9101,table_uid,987655,'bug_removed_setting' FROM system_db_tables WHERE table_name='system_config';
	 INSERT INTO system_row_group_memberships(group_id,table_uid,row_id)
	  SELECT 9101,table_uid,987656 FROM system_db_tables WHERE table_name='system_config';
	 INSERT INTO system_row_groups(id,slug,title) VALUES(9102,'bug-orphans-2','{"en":"Orphans 2"}');
	 INSERT INTO system_row_group_memberships(group_id,table_uid,row_id,target_stable_key)
	  SELECT 9102,t.table_uid,c.id,'bug_gone_key' FROM system_db_tables t, system_config c
	  WHERE t.table_name='system_config' AND c.key='bug_orphan_setting';`)
	remaining := func() map[string]bool {
		t.Helper()
		rows, err := db.Query(`SELECT m.table_uid::text||':'||m.row_id::text FROM system_row_group_memberships m WHERE m.group_id=9101`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		got := map[string]bool{}
		for rows.Next() {
			var key string
			if err := rows.Scan(&key); err != nil {
				t.Fatal(err)
			}
			got[key] = true
		}
		return got
	}
	var settingsUID string
	if err := db.QueryRow(`SELECT table_uid::text FROM system_db_tables WHERE table_name='system_config'`).Scan(&settingsUID); err != nil {
		t.Fatal(err)
	}

	// Automatic retention off: the daily round leaves everything.
	frontPageExec(t, db, `UPDATE system_config SET boolean_value=false WHERE key='automatic_data_retention_enabled'`)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	run(now)
	if got := remaining(); len(got) != 8 || frontPageCount(t, db, `SELECT count(*) FROM system_row_group_memberships WHERE group_id=9102`) != 1 {
		t.Fatal("memberships changed while automatic retention was off", got)
	}

	frontPageExec(t, db, `UPDATE system_config SET boolean_value=true WHERE key='automatic_data_retention_enabled'`)
	run(now)
	got := remaining()
	if count := frontPageCount(t, db, `SELECT count(*) FROM system_row_group_memberships WHERE group_id=9102`); count != 0 {
		t.Fatal("a keyed settings membership whose key is gone survived because its row number exists")
	}
	for key, want := range map[string]bool{
		"9101:1":                true,  // live row
		"9103:7":                true,  // live row
		"9101:3":                false, // deleted row
		"9102:5":                true,  // text id: cannot be compared, kept
		"9104:8":                true,  // registered table missing: cannot prove the row is gone
		settingsUID + ":987654": true,  // setting named by key still exists (restored with a new number)
		settingsUID + ":987655": false, // its key names no setting any more
		settingsUID + ":987656": false, // no key, no row
	} {
		if got[key] != want {
			t.Fatalf("membership %s present=%v, want %v (all: %v)", key, got[key], want, got)
		}
	}
	// Row-level security that hides rows from the caller keeps that table's memberships.
	frontPageExec(t, db, `CREATE ROLE orphan_sweeper;
	 GRANT SELECT, DELETE ON system_row_group_memberships TO orphan_sweeper;
	 GRANT SELECT ON system_db_tables, system_config, orphan_rows, orphan_text_rows, orphan_rls_rows TO orphan_sweeper;
	 GRANT EXECUTE ON FUNCTION public.app_prune_orphan_row_group_memberships() TO orphan_sweeper;
	 ALTER TABLE orphan_rls_rows ENABLE ROW LEVEL SECURITY;
	 INSERT INTO system_row_group_memberships(group_id,table_uid,row_id) VALUES (9101,9103,70)`)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var removed int64
	if _, err := tx.Exec(`SET LOCAL ROLE orphan_sweeper`); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(`SELECT public.app_prune_orphan_row_group_memberships()`).Scan(&removed); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := remaining(); !got["9103:7"] || !got["9103:70"] || removed != 0 {
		t.Fatal("rows hidden by row-level security were treated as deleted", removed, got)
	}

	// The migration's one-time sweep replays safely.
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "migrations", rowGroupOrphanMigration))
	if err != nil {
		t.Fatal(err)
	}
	frontPageExec(t, db, `INSERT INTO system_row_group_memberships(group_id,table_uid,row_id) VALUES (9101,9101,4)`)
	for i := 0; i < 2; i++ {
		frontPageExec(t, db, string(content))
	}
	if got := remaining(); got["9101:4"] || !got["9101:1"] {
		t.Fatal("migration did not remove an orphan or removed a live membership", got)
	}
	if count := frontPageCount(t, db, `SELECT count(*) FROM system_data_repair_records WHERE migration='row_group_memberships_of_deleted_rows'`); count != 1 {
		t.Fatalf("repair record written %d times", count)
	}
}
