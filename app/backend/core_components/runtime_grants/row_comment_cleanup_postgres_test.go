// row_comment_cleanup_postgres_test.go
// Exercises the actual additive migration with disposable PostgreSQL identities.
package runtime_grants

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"easelect/backend/core_components/migrations"
	"github.com/lib/pq"
)

const rowCommentMigration = "../../../server_tools/migrations/20261211012400_delete_comments_with_parent_rows.sql"

func TestDeletedRowCommentsPostgres(t *testing.T) {
	db, open := grantDisposableDB(t)
	fixtureExec(t, db, `CREATE TABLE public.system_db_tables(table_uid integer PRIMARY KEY,table_name text UNIQUE,schema_name text);
CREATE TABLE public.system_comments(id int PRIMARY KEY,table_uid int,row_id int,table_name text);
CREATE TABLE public.system_data_repair_records(migration text,action text,detail jsonb);
CREATE TABLE public.ai_chat_conversations(table_uid int,dataset text);
CREATE TABLE public.notes(id bigint PRIMARY KEY);
CREATE TABLE public.other_notes(id integer PRIMARY KEY);
CREATE SCHEMA other_schema;
CREATE TABLE other_schema.notes(id bigint PRIMARY KEY);
CREATE TABLE public.composite_notes(id bigint, part integer, PRIMARY KEY(id,part));
CREATE TABLE public.note_references(id integer PRIMARY KEY,note_id bigint REFERENCES public.notes);
INSERT INTO public.system_db_tables VALUES (10,'notes','public'),(20,'other_notes','public'),(40,'composite_notes','public');
INSERT INTO public.notes VALUES (1),(2),(3),(4),(5);
INSERT INTO public.other_notes VALUES (1);
INSERT INTO other_schema.notes VALUES (1);
INSERT INTO public.composite_notes VALUES (1,1),(1,2);
INSERT INTO public.note_references VALUES(1,3);
INSERT INTO public.ai_chat_conversations VALUES (10,'notes'),(20,'other_notes');
INSERT INTO public.system_comments VALUES
    (1,10,1,'old_name'),(2,20,1,'other_notes'),(3,10,2,'notes'),(4,NULL,1,'notes'),
    (5,99,1,'notes'),(6,10,3,'notes'),(7,10,4,'notes'),(8,10,999,'notes'),(12,40,1,'composite_notes');
CREATE ROLE comment_cleanup_basic LOGIN;
GRANT SELECT, DELETE ON public.notes TO comment_cleanup_basic;
ALTER TABLE public.notes ENABLE ROW LEVEL SECURITY;
CREATE POLICY visible_notes ON public.notes USING(id<>5);`)
	migration, err := os.ReadFile(rowCommentMigration)
	if err != nil {
		t.Fatal(err)
	}
	fixtureExec(t, db, string(migration))
	assertIDs := func(want string) {
		t.Helper()
		var ids string
		if err := db.QueryRow(`SELECT string_agg(id::text,',' ORDER BY id) FROM public.system_comments`).Scan(&ids); err != nil || ids != want {
			t.Fatalf("comments %q, want %q (%v)", ids, want, err)
		}
	}
	assertIDs("1,2,3,4,5,6,7,8,12") // No retroactive sweep, including a known older orphan.
	fixtureExec(t, db, `DELETE FROM other_schema.notes WHERE id=1;
 DELETE FROM public.composite_notes WHERE id=1 AND part=1`)
	assertIDs("1,2,3,4,5,6,7,8,12") // Neither another schema nor a composite identity is a target.

	basic := open("comment_cleanup_basic")
	if _, err := basic.Exec(`DELETE FROM public.system_comments WHERE id=2`); !isRowCommentError(err, "42501", "") {
		t.Fatalf("limited direct comment delete should be denied: %v", err)
	}
	var executable bool
	if err := basic.QueryRow(`SELECT has_function_privilege('public.app_remove_deleted_row_comments()', 'EXECUTE')`).Scan(&executable); err != nil || executable {
		t.Fatalf("cleanup function is directly executable: %v, %v", executable, err)
	}
	if _, err := basic.Exec(`DELETE FROM public.notes WHERE id=3`); !isRowCommentError(err, "23503", "") {
		t.Fatalf("foreign-key-restricted delete should fail: %v", err)
	}
	assertIDs("1,2,3,4,5,6,7,8,12")

	// A forced cleanup error must not leave the authorized parent deleted.
	fixtureExec(t, db, `CREATE TABLE public.comment_test_reference(id int REFERENCES public.system_comments);
 INSERT INTO public.comment_test_reference VALUES(7)`)
	if _, err := basic.Exec(`DELETE FROM public.notes WHERE id=4`); !isRowCommentError(err, "23503", "") {
		t.Fatalf("comment cleanup failure should roll back its parent delete: %v", err)
	}
	var parentStillPresent bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM public.notes WHERE id=4)`).Scan(&parentStillPresent); err != nil || !parentStillPresent {
		t.Fatalf("cleanup failure lost the parent: %v, %v", parentStillPresent, err)
	}
	assertIDs("1,2,3,4,5,6,7,8,12")
	fixtureExec(t, db, `DROP TABLE public.comment_test_reference`)

	tx, err := basic.Begin()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	if _, err := tx.Exec(`SAVEPOINT guarded_delete`); err != nil {
		t.Fatal(err)
	}
	result, err := tx.Exec(`DELETE FROM public.notes WHERE id IN (4,5)`)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		t.Fatalf("RLS should allow exactly one of two rows: %d (%v)", n, err)
	}
	// The generic application path rolls a mixed-permission delete back to its savepoint.
	if _, err := tx.Exec(`ROLLBACK TO SAVEPOINT guarded_delete; RELEASE SAVEPOINT guarded_delete`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	assertIDs("1,2,3,4,5,6,7,8,12")

	fixtureExec(t, db, `ALTER TABLE public.notes RENAME TO renamed_notes;
UPDATE public.system_db_tables SET table_name='renamed_notes' WHERE table_uid=10;`)
	if _, err := basic.Exec(`DELETE FROM public.renamed_notes WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	assertIDs("2,3,4,5,6,7,8,12") // UID, not saved name. Same row on another dataset, NULL and stale UID survive.
	var threads, names int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM public.ai_chat_conversations),
 (SELECT count(*) FROM public.renamed_notes WHERE id=4)`).Scan(&threads, &names); err != nil || threads != 2 || names != 1 {
		t.Fatalf("conversations and rolled-back row must remain: %d/%d (%v)", threads, names, err)
	}

	fixtureExec(t, db, `CREATE TABLE public.later_notes(id smallint PRIMARY KEY);
INSERT INTO public.system_db_tables VALUES(30,'later_notes','public');
INSERT INTO public.later_notes VALUES(1);
INSERT INTO public.system_comments VALUES(9,30,1,'later_notes');
DELETE FROM public.later_notes WHERE id=1;`)
	assertIDs("2,3,4,5,6,7,8,12") // Dataset registration installed the same trigger.
	if _, err := db.Exec(`INSERT INTO public.system_comments VALUES (10,30,1,'later_notes')`); !isRowCommentError(err, "23503", "comment_row_still_exists") {
		t.Fatalf("comment cannot be created after parent is removed: %v", err)
	}

	// Comment creation waiting behind a real uncommitted row delete observes its
	// result and cannot produce an orphan. Two independent database sessions
	// verify the overlap, rather than relying on an elapsed sleep.
	fixtureExec(t, db, `INSERT INTO public.later_notes VALUES(2)`)
	writer, err := db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	var pid int
	if err := writer.QueryRowContext(context.Background(), `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	blocker, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback()
	if _, err := blocker.Exec(`DELETE FROM public.later_notes WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reply := make(chan error, 1)
	go func() {
		_, err := writer.ExecContext(ctx, `INSERT INTO public.system_comments VALUES (11,30,2,'later_notes')`)
		reply <- err
	}()
	poll := time.NewTicker(5 * time.Millisecond)
	defer poll.Stop()
	for waiting := false; !waiting; {
		if err := db.QueryRowContext(ctx, `SELECT cardinality(pg_blocking_pids($1)) > 0`, pid).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if !waiting {
			select {
			case err := <-reply:
				t.Fatalf("comment did not wait for the pending row delete: %v", err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-poll.C:
			}
		}
	}
	if err := blocker.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-reply; !isRowCommentError(err, "23503", "comment_row_still_exists") {
		t.Fatalf("waited comment must see the row deletion: %v", err)
	}
	assertIDs("2,3,4,5,6,7,8,12")

	var functionOwner string
	if err := db.QueryRow(`SELECT pg_get_userbyid(proowner) FROM pg_proc WHERE oid='public.app_remove_deleted_row_comments()'::regprocedure`).Scan(&functionOwner); err != nil {
		t.Fatal(err)
	}
	tx, err = db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	roles := GrantSnapshot{Objects: map[int64]Object{}}
	var trigger, role int64
	if err := tx.QueryRow(`SELECT oid FROM pg_trigger WHERE tgrelid='public.renamed_notes'::regclass AND tgname='remove_deleted_row_comments'`).Scan(&trigger); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(`SELECT oid FROM pg_roles WHERE rolname='comment_cleanup_basic'`).Scan(&role); err != nil {
		t.Fatal(err)
	}
	roles.Roles = []Role{{Label: "basic", Name: "comment_cleanup_basic", OID: role}}
	matched, err := readReviewedRowCommentDeleteTrigger(context.Background(), tx, &roles, trigger, "3c953f3ff07d3c416dc5d7fff9f352d8")
	if !matched || err != nil {
		t.Fatalf("permission review rejected shipped trigger (owner %s): %v", functionOwner, err)
	}
	// The portable backup leaves out routine ACLs. The replacement DB is
	// reviewed before swap and must recover owner-only execution without
	// requiring the older database to already know the new trigger function.
	if _, err := tx.Exec(`CREATE TEMP TABLE restore_reviewed_definers(policy jsonb);
 CREATE TEMP TABLE restore_original_functions(identity text,info jsonb);
 GRANT EXECUTE ON FUNCTION public.app_remove_deleted_row_comments() TO PUBLIC`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO restore_reviewed_definers VALUES($1)`, string(reviewedDefinerBodiesJSON())); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"instance_restore_acl.sql", "instance_restore_functions.sql"} {
		script, err := os.ReadFile("../../../server_tools/ctl/lib/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(string(script)); err != nil {
			t.Fatal(name, err)
		}
	}
	if err := tx.QueryRow(`SELECT has_function_privilege('comment_cleanup_basic','public.app_remove_deleted_row_comments()', 'EXECUTE')`).Scan(&executable); err != nil || executable {
		t.Fatalf("restore left cleanup executable by basic: %v, %v", executable, err)
	}
}

func isRowCommentError(err error, code, constraint string) bool {
	var pg *pq.Error
	return errors.As(err, &pg) && string(pg.Code) == code && (constraint == "" || pg.Constraint == constraint)
}

// A complete install or upgrade ends at the current version. Check the
// original 9.13.20 cleanup and its release record independently of that tip.
func requireRowCommentRelease(t *testing.T, db *sql.DB) {
	t.Helper()
	requireReleaseDatabaseVersion(t, db, "9.13.23")
	ledger := releaseMigrationRows(t, db)
	for _, name := range []string{filepath.Base(rowCommentMigration), "20261211012409_record_database_release_row_comment_cleanup.sql"} {
		if ledger[name] == "" {
			t.Fatalf("missing row comment migration %s", name)
		}
	}
}

func TestRowCommentFreshInstallPostgres(t *testing.T) {
	if directory := os.Getenv("FILTEREST_K124_INSTALLATION"); directory != "" {
		db, _ := grantDisposableDB(t)
		loadInstallationPackage(t, db, directory)
		requireRowCommentRelease(t, db)
		for _, problem := range releaseFunctionProblems(t, db, createReleaseRoles(t, db), "") {
			t.Error("new installation:", problem)
		}
	} else {
		t.Skip("requires an isolated generated K124 installation")
	}
}

func TestRowCommentUpgradeFromDB19Postgres(t *testing.T) {
	baseline := os.Getenv("FILTEREST_K124_DB19_BASELINE")
	if baseline == "" {
		t.Skip("requires an isolated DB 9.13.19 package")
	}
	db, _ := grantDisposableDB(t)
	loadInstallationPackage(t, db, baseline)
	requireReleaseDatabaseVersion(t, db, "9.13.19")
	if err := migrations.RunMigrations(db, "../../../server_tools/migrations"); err != nil {
		t.Fatal(err)
	}
	requireRowCommentRelease(t, db)
	for _, problem := range releaseFunctionProblems(t, db, createReleaseRoles(t, db), "") {
		t.Error("upgraded installation:", problem)
	}
}
