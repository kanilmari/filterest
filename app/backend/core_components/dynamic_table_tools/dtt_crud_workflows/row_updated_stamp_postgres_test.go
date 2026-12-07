// row_updated_stamp_postgres_test.go
// Proves that saving a row's content moves its "updated" time, on a fresh installation (#1041).
// Reuses the disposable PostgreSQL, the public bootstrap and the request transaction pattern.
// Exists because privacy-notice rows kept their old date after edits through the update route.
package dtt_crud_workflows_test

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	update "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_update"
	workflows "easelect/backend/core_components/dynamic_table_tools/dtt_crud_workflows"
	e_sessions "easelect/backend/core_components/sessions"
	"github.com/gorilla/sessions"
)

func TestRowContentEditMovesUpdatedPostgres(t *testing.T) {
	db, _ := workflows.RegistrationDisposableDBForTest(t)
	workflows.LoadPublicBootstrapForTest(t, db)
	oldDB, oldBasic, oldGuest := backend.Db, backend.DbBasic, backend.DbGuest
	backend.Db, backend.DbBasic, backend.DbGuest = db, db, db
	oldStore, oldName := e_sessions.Store, e_sessions.SessionName
	e_sessions.Store = sessions.NewCookieStore([]byte("t1041-disposable-session-key-only"))
	e_sessions.SessionName = "updated_stamp_test"
	t.Cleanup(func() {
		backend.Db, backend.DbBasic, backend.DbGuest = oldDB, oldBasic, oldGuest
		e_sessions.Store, e_sessions.SessionName = oldStore, oldName
	})
	mustExec := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	// save posts one body to the update route as a signed-in administrator, in the
	// lazy request transaction the middleware gives it; only a success commits.
	save := func(body string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/?dataset=system_about", strings.NewReader(body))
		session, err := e_sessions.Store.Get(req, e_sessions.SessionName)
		if err != nil {
			t.Fatal(err)
		}
		session.Values["user_id"], session.Values["user_role"] = 2, "admin"
		lazy := dbutils.NewLazyTxWithBeginHook(db, func(tx *sql.Tx) error {
			return dbutils.ApplyRequestActorToTx(tx, dbutils.NewRequestActorContext(2, "admin"))
		})
		req = req.WithContext(dbutils.SetLazyTx(req.Context(), lazy))
		rec := httptest.NewRecorder()
		update.UpdateRowHandler(rec, req, "system_about")
		if rec.Code >= 400 {
			_ = lazy.Rollback()
			t.Fatalf("update route refused: %d %s", rec.Code, rec.Body)
		}
		if err := lazy.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	var rowID int64
	if err := db.QueryRow(`SELECT min(id) FROM system_about`).Scan(&rowID); err != nil {
		t.Fatal(err)
	}
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	// age writes the old time as the writer's own value, so every case starts from a
	// stamp that a moved value cannot be confused with.
	age := func() {
		t.Helper()
		mustExec(`UPDATE system_about SET updated = $1 WHERE id = $2`, old, rowID)
	}
	stamp := func() time.Time {
		t.Helper()
		var value time.Time
		if err := db.QueryRow(`SELECT updated FROM system_about WHERE id = $1`, rowID).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}

	t.Run("a content edit through the update route moves it", func(t *testing.T) {
		age()
		save(fmt.Sprintf(`{"id":%d,"column":"title","value":"Edited privacy notice"}`, rowID))
		if got := stamp(); !got.After(old) {
			t.Fatalf("updated stayed at %s after the title was edited", got)
		}
	})
	t.Run("a save that changes nothing leaves it", func(t *testing.T) {
		age()
		save(fmt.Sprintf(`{"id":%d,"column":"title","value":"Edited privacy notice"}`, rowID))
		if got := stamp(); !got.Equal(old) {
			t.Fatalf("updated moved to %s although the title was saved unchanged", got)
		}
	})
	t.Run("a search index refresh leaves it", func(t *testing.T) {
		age()
		mustExec(`UPDATE system_about SET search_vector_simple = to_tsvector('simple', 'refreshed index') WHERE id = $1`, rowID)
		if got := stamp(); !got.Equal(old) {
			t.Fatalf("updated moved to %s although only the search index was rewritten", got)
		}
	})
	t.Run("a time the writer sets itself is kept", func(t *testing.T) {
		age()
		chosen := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
		save(fmt.Sprintf(`{"id":%d,"column":"updated","value":%q}`, rowID, chosen.Format(time.RFC3339)))
		if got := stamp(); !got.Equal(chosen) {
			t.Fatalf("updated is %s, want the chosen %s", got, chosen)
		}
	})
	t.Run("a time set in a save that also edits a field is kept", func(t *testing.T) {
		age()
		chosen := time.Date(2026, 12, 5, 9, 30, 0, 0, time.UTC)
		save(fmt.Sprintf(`{"id":%d,"updates":[{"column":"updated","value":%q},{"column":"title","value":"Batch edited notice"}]}`,
			rowID, chosen.Format(time.RFC3339)))
		if got := stamp(); !got.Equal(chosen) {
			t.Fatalf("updated is %s after a batch save, want the chosen %s", got, chosen)
		}
	})
	// The two account tables are the migration's one deliberate exception: the released
	// login-name migration refuses unknown triggers on them when it runs again.
	t.Run("every public table with the column but the account tables has a keeper", func(t *testing.T) {
		rows, err := db.Query(`
			SELECT c.relname
			  FROM pg_class c
			  JOIN pg_namespace n ON n.oid = c.relnamespace
			  JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'updated' AND NOT a.attisdropped
			 WHERE n.nspname = 'public' AND c.relkind = 'r'
			   AND NOT EXISTS (SELECT 1 FROM pg_trigger tr JOIN pg_proc p ON p.oid = tr.tgfoid
			                    WHERE tr.tgrelid = c.oid AND NOT tr.tgisinternal
			                      AND p.prosrc ~* 'NEW\.updated\s*:?=')
			 ORDER BY 1`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var missing []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatal(err)
			}
			missing = append(missing, name)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(missing, ", "); got != "system_user_group_memberships, system_users" {
			t.Fatalf("tables keeping an updated column that nothing maintains: %s, want only the account tables", got)
		}
	})
}

// An upgraded installation has older keepers, odd column types and tables its
// migrating role may not change. The migration fills only the real gaps, leaves
// every existing keeper as it was, names what it could not reach, and repeats safely.
func TestRowUpdatedTimesMigrationUpgradePostgres(t *testing.T) {
	db, connect := workflows.RegistrationDisposableDBForTest(t)
	mustExec := func(target *sql.DB, query string) {
		t.Helper()
		if _, err := target.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(db, `
		CREATE ROLE t1041_migrator LOGIN;
		GRANT CREATE ON SCHEMA public TO t1041_migrator;
		CREATE SCHEMA restricted;
		CREATE TABLE public.system_data_repair_records(migration text, action text, detail jsonb);
		GRANT SELECT, INSERT ON public.system_data_repair_records TO t1041_migrator;
		CREATE TABLE restricted.secret_rows(id int PRIMARY KEY, updated timestamptz);
		CREATE TABLE public.not_ours(id int PRIMARY KEY, title text, updated timestamptz);
		GRANT SELECT, UPDATE ON public.not_ours TO t1041_migrator;`)
	migrator := connect("t1041_migrator")
	mustExec(migrator, `
		CREATE FUNCTION public.set_legacy_updated_timestamp() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
		    NEW.updated = NOW();
		    RETURN NEW;
		END;
		$$;
		CREATE TABLE public.legacy_kept(id int PRIMARY KEY, title text, updated timestamptz);
		CREATE TRIGGER update_legacy_kept_timestamp BEFORE UPDATE ON public.legacy_kept
		    FOR EACH ROW EXECUTE FUNCTION public.set_legacy_updated_timestamp();
		CREATE TABLE public.legacy_disabled(id int PRIMARY KEY, title text, updated timestamptz);
		CREATE TRIGGER update_legacy_disabled_timestamp BEFORE UPDATE ON public.legacy_disabled
		    FOR EACH ROW EXECUTE FUNCTION public.set_legacy_updated_timestamp();
		ALTER TABLE public.legacy_disabled DISABLE TRIGGER update_legacy_disabled_timestamp;
		CREATE TABLE public.bare_zoned(id int PRIMARY KEY, title text, updated timestamptz);
		CREATE TABLE public.bare_naive(id int PRIMARY KEY, title text, updated timestamp);
		CREATE TABLE public.bare_date(id int PRIMARY KEY, title text, updated date);
		CREATE TABLE public.text_updated(id int PRIMARY KEY, updated text);
		CREATE TABLE public.text_embedding(id int PRIMARY KEY, embedding text, updated timestamptz);
		CREATE TABLE public.json_document(id int PRIMARY KEY, doc json, spot point, updated timestamptz);
		CREATE TABLE public.no_updated(id int PRIMARY KEY, title text);
		CREATE TABLE public.system_users(id int PRIMARY KEY, username text, updated timestamptz);`)
	migration, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "server_tools", "migrations", "20261207010410_keep_row_updated_times.sql"))
	if err != nil {
		t.Fatal(err)
	}
	keepers := func() string {
		t.Helper()
		var listed string
		if err := db.QueryRow(`
			SELECT string_agg(format('%s:%s', t.tgrelid::regclass, t.tgname), ' ' ORDER BY t.tgrelid::regclass::text, t.tgname)
			  FROM pg_trigger t
			 WHERE NOT t.tgisinternal`).Scan(&listed); err != nil {
			t.Fatal(err)
		}
		return listed
	}
	const want = "bare_date:touch_row_updated bare_naive:touch_row_updated bare_zoned:touch_row_updated " +
		"json_document:touch_row_updated legacy_disabled:update_legacy_disabled_timestamp " +
		"legacy_kept:update_legacy_kept_timestamp text_embedding:touch_row_updated"
	for run := 1; run <= 2; run++ {
		mustExec(migrator, string(migration))
		if got := keepers(); got != want {
			t.Fatalf("run %d keepers =\n%s\nwant\n%s", run, got, want)
		}
	}
	var records int
	var attached, skipped string
	if err := db.QueryRow(`
		SELECT count(*), min(detail->>'attached'), min(detail->>'skipped')
		  FROM system_data_repair_records WHERE migration = 'row_updated_times' AND action = 'completed'`).Scan(&records, &attached, &skipped); err != nil {
		t.Fatal(err)
	}
	if records != 1 || skipped != `["not_ours"]` || !strings.Contains(attached, "bare_date") {
		t.Fatalf("completion records=%d attached=%s skipped=%s", records, attached, skipped)
	}

	var before, after time.Time
	if err := db.QueryRow(`INSERT INTO bare_date VALUES (1, 'a', '2020-01-01') RETURNING updated`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	mustExec(db, `ALTER TABLE bare_naive DROP COLUMN updated`)
	mustExec(db, `INSERT INTO bare_naive VALUES (1, 'a'); UPDATE bare_naive SET title = 'b'`)
	if err := db.QueryRow(`UPDATE bare_date SET title = 'b' RETURNING updated`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if !after.After(before) {
		t.Fatalf("a date column stayed at %s after an edit", after)
	}
	// Only the reserved index columns are ignored: an ordinary field that happens to
	// be called "embedding" is content like any other.
	if err := db.QueryRow(`INSERT INTO text_embedding VALUES (1, 'a', '2020-01-01') RETURNING updated`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`UPDATE text_embedding SET embedding = 'b' RETURNING updated`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if !after.After(before) {
		t.Fatalf("a text field named embedding left updated at %s", after)
	}
	// JSON accepts \u0000, which jsonb refuses, and a point has no equality operator:
	// a row holding either can still be edited, and the edit moves its time.
	if err := db.QueryRow(`INSERT INTO json_document VALUES (1, '{"x":"\u0000"}', point(1, 2), '2020-01-01') RETURNING updated`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`UPDATE json_document SET spot = point(3, 4) RETURNING updated`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if !after.After(before) {
		t.Fatalf("editing a row with a NUL-holding JSON value left updated at %s", after)
	}
}
