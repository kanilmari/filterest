// removed_text_embeddings_postgres_test.go
// Proves that no stored embedding outlives the text it may have been made of.
// Connects the real column editors and embedding writers to the public schema in a disposable cluster.
// Covers concurrent writers, triggers, row security, inheritance and rollback; no installation data.
package ai_features_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dynamic_table_tools/ai_features"
	dtt_2_column_crud "easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_delete"
	"easelect/backend/core_components/dynamic_table_tools/dtt_2_column_crud/dtt_2_column_update"
	"easelect/backend/core_components/security"

	_ "github.com/lib/pq"
)

const removalDataset = "removal_notes"

// removalFixture has a text nobody receives, a delivered text, a number, both kinds of
// embeddings, a trigger that stamps and counts row edits, and row security.
const removalFixture = `
CREATE TABLE removal_notes(id integer PRIMARY KEY, title text, backstage text, code varchar(20), amount integer,
 updated timestamptz, embedding_vector vector(2));
CREATE TABLE removal_notes_lang_embeddings(host_row_id integer REFERENCES removal_notes(id) ON DELETE CASCADE,
 language_code text, embedding vector, updated timestamptz NOT NULL DEFAULT now(), content_md5 text);
CREATE TABLE removal_edits(row_id integer);
CREATE FUNCTION removal_stamp() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
 NEW.updated := now(); INSERT INTO removal_edits VALUES (NEW.id); RETURN NEW; END $$;
INSERT INTO system_db_tables(table_name,schema_name,multi_lang_embeddings,external_embedding_enabled,external_embedding_policy_configured)
 VALUES ('removal_notes','public',true,true,true);
INSERT INTO system_column_details(id,column_uid,table_uid,column_name,external_embedding_allowed,hide_everywhere)
 SELECT 900000+a.attnum, 900000+a.attnum, d.table_uid, a.attname, a.attname IN ('title','backstage'), a.attname='backstage'
 FROM system_db_tables d JOIN pg_attribute a ON a.attrelid='removal_notes'::regclass AND a.attnum>0 WHERE d.table_name='removal_notes';
INSERT INTO removal_notes SELECT g,'title '||g,'backstage '||g,'C'||g,g,'2026-01-01','[1,0]' FROM generate_series(1,3) g;
INSERT INTO removal_notes_lang_embeddings(host_row_id,language_code,embedding,content_md5) SELECT g,'en','[1,0]','x' FROM generate_series(1,3) g;
CREATE TRIGGER removal_stamp BEFORE UPDATE ON removal_notes FOR EACH ROW EXECUTE FUNCTION removal_stamp();`

func removalPostgres(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("FILTEREST_TEST_DISPOSABLE_POSTGRES") != "1" {
		t.Skip("set FILTEREST_TEST_DISPOSABLE_POSTGRES=1 to run isolated PostgreSQL verification")
	}
	root, err := os.MkdirTemp("", "removed-text-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	socket, data, bin := filepath.Join(root, "s"), filepath.Join(root, "db"), "/usr/lib/postgresql/16/bin/"
	if err := os.Mkdir(socket, 0o700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	run := func(name string, args ...string) {
		t.Helper()
		if output, err := exec.Command(bin+name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v: %s", name, err, output)
		}
	}
	run("initdb", "-D", data, "-A", "trust", "-U", "test_owner", "--no-locale", "--encoding=UTF8")
	t.Cleanup(func() {
		_, _ = exec.Command(bin+"pg_ctl", "-D", data, "-m", "immediate", "-w", "stop").CombinedOutput()
	})
	run("pg_ctl", "-D", data, "-l", filepath.Join(root, "postgres.log"), "-o", fmt.Sprintf("-h '' -k '%s' -p %d", socket, port), "-w", "start")
	connection := []string{"-h", socket, "-p", fmt.Sprint(port), "-U", "test_owner", "-d", "postgres", "-v", "ON_ERROR_STOP=1", "-qX"}
	for _, role := range []string{"admin", "readonly", "confidential", "basic", "guest"} {
		run("psql", append(connection, "-c", "CREATE ROLE filterest_"+role+" LOGIN")...)
	}
	run("psql", append(connection, "-f", "../../../../server_tools/public_bootstrap/schema.sql")...)
	db, err := sql.Open("postgres", fmt.Sprintf("host=%s port=%d user=test_owner dbname=postgres sslmode=disable", socket, port))
	if err != nil {
		t.Fatal(err)
	}
	previous, previousLifecycle := backend.Db, backend.DbLifecycle
	backend.Db, backend.DbLifecycle = db, db
	t.Cleanup(func() { backend.Db, backend.DbLifecycle = previous, previousLifecycle; _ = db.Close() })
	removalExec(t, db, removalFixture)
	return db
}

func removalExec(t *testing.T, db interface {
	Exec(string, ...interface{}) (sql.Result, error)
}, statement string) {
	t.Helper()
	if _, err := db.Exec(statement); err != nil {
		t.Fatalf("%v\n%s", err, statement)
	}
}

// removalState is general embeddings, language embeddings, queued jobs, row edits and stamped rows.
func removalState(t *testing.T, db *sql.DB, table string) string {
	t.Helper()
	var general, language, jobs, edits, stamped int
	if err := db.QueryRow(fmt.Sprintf(`SELECT (SELECT count(*) FROM %[1]s WHERE embedding_vector IS NOT NULL),
		(SELECT count(*) FROM %[1]s_lang_embeddings), (SELECT count(*) FROM system_embedding_refresh_jobs),
		(SELECT count(*) FROM removal_edits), (SELECT count(*) FROM %[1]s WHERE updated <> '2026-01-01')`, table)).
		Scan(&general, &language, &jobs, &edits, &stamped); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("general=%d language=%d jobs=%d edits=%d stamped=%d", general, language, jobs, edits, stamped)
}

func drop(columns ...string) func(*sql.Tx) error {
	return func(tx *sql.Tx) error { return dtt_2_column_delete.RemoveColumns(tx, removalDataset, columns) }
}

func rename(original, name string) func(*sql.Tx) error {
	return func(tx *sql.Tx) error {
		return dtt_2_column_update.UpdateColumns(tx, removalDataset,
			[]dtt_2_column_crud.ModifiedCol{{OriginalName: original, NewName: name, DataType: "TEXT"}}, security.SanitizeIdentifier)
	}
}

func inTransaction(t *testing.T, db *sql.DB, commit bool, change func(*sql.Tx) error) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := change(tx); err != nil {
		t.Fatal(err)
	}
	if commit {
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	removalKept    = "general=3 language=3 jobs=0 edits=0 stamped=0"
	removalQueued  = "general=0 language=0 jobs=3 edits=0 stamped=0"
	removalCleared = "general=0 language=0 jobs=0 edits=0 stamped=0"
)

func TestRemovingATextClearsTheEmbeddingsMadeOfItPostgres(t *testing.T) {
	db := removalPostgres(t)
	for _, step := range []struct {
		name, prepare string
		change        func(*sql.Tx) error
		rollback      bool
		want          string
	}{
		{"a number", "", drop("amount"), false, removalKept},
		{"a rename", "", rename("backstage", "curtain"), false, removalKept},
		{"nothing", "", drop(), false, removalKept},
		{"a rolled-back removal", "", drop("backstage"), true, removalKept},
		{"a withheld text", "", drop("backstage"), false, removalQueued},
		{"a delivered text that was no source", "", drop("code"), false, removalQueued},
		{"several at once", "", drop("backstage", "code"), false, removalQueued},
		{"generation off", `UPDATE system_db_tables SET external_embedding_enabled=false WHERE table_name='removal_notes'`, drop("backstage"), false, removalCleared},
		{"no approved field left", `UPDATE system_column_details SET external_embedding_allowed=false WHERE column_name='title' AND column_uid BETWEEN 900000 AND 900999`,
			drop("backstage"), false, removalCleared},
		{"language flag off", `UPDATE system_db_tables SET multi_lang_embeddings=false WHERE table_name='removal_notes'`, drop("backstage"), false, removalQueued},
		{"a view of the embeddings", `CREATE VIEW removal_vectors AS SELECT id, embedding_vector FROM removal_notes`, drop("backstage"), false, removalQueued},
		{"a trigger on the embeddings", `CREATE TRIGGER removal_vector BEFORE UPDATE OF embedding_vector ON removal_notes FOR EACH ROW EXECUTE FUNCTION removal_stamp()`,
			drop("backstage"), false, removalQueued},
		{"triggers in every state", `ALTER TABLE removal_notes ENABLE ALWAYS TRIGGER removal_stamp;
			CREATE TRIGGER removal_off BEFORE UPDATE ON removal_notes FOR EACH ROW EXECUTE FUNCTION removal_stamp(); ALTER TABLE removal_notes DISABLE TRIGGER removal_off`,
			drop("backstage"), false, removalQueued},
		{"rows that cannot be queued", `ALTER TABLE system_embedding_refresh_jobs ADD CONSTRAINT removal_refused CHECK (row_id < 0) NOT VALID`, drop("backstage"), false, removalCleared},
		{"a language table that keeps its rows", `CREATE FUNCTION removal_keep() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NULL; END';
			CREATE TRIGGER removal_keep BEFORE DELETE ON removal_notes_lang_embeddings FOR EACH ROW EXECUTE FUNCTION removal_keep();
			ALTER TABLE removal_notes_lang_embeddings ENABLE ALWAYS TRIGGER removal_keep`, drop("backstage"), false, removalQueued},
		{"an index on the embeddings", `CREATE INDEX ON removal_notes USING hnsw (embedding_vector vector_cosine_ops)`, drop("backstage"), false, removalQueued},
	} {
		t.Run(step.name, func(t *testing.T) {
			removalReset(t, db)
			if step.prepare != "" {
				removalExec(t, db, step.prepare)
			}
			before := removalTriggers(t, db)
			inTransaction(t, db, !step.rollback, step.change)
			if got := removalState(t, db, removalDataset); got != step.want {
				t.Fatalf("%s, want %s", got, step.want)
			}
			var kind string
			if err := db.QueryRow(`SELECT format_type(atttypid,atttypmod) FROM pg_attribute WHERE attrelid='removal_notes'::regclass
				AND attname='embedding_vector'`).Scan(&kind); err != nil || kind != "vector(2)" {
				t.Fatalf("the embedding column's own type changed: %s %v", kind, err)
			}
			if after := removalTriggers(t, db); after != before {
				t.Fatalf("the dataset's triggers changed from %s to %s", before, after)
			}
		})
	}
}

func removalTriggers(t *testing.T, db *sql.DB) string {
	t.Helper()
	var states string
	if err := db.QueryRow(`SELECT COALESCE(string_agg(tgrelid::regclass::text || '.' || tgname || '=' || tgenabled::text, ',' ORDER BY tgrelid::regclass::text, tgname), '') || ' forced=' ||
		(SELECT string_agg(relforcerowsecurity::text, ',' ORDER BY relname) FROM pg_class WHERE oid IN ('removal_notes'::regclass, 'removal_notes_lang_embeddings'::regclass))
		FROM pg_trigger WHERE tgrelid IN ('removal_notes'::regclass, 'removal_notes_lang_embeddings'::regclass) AND NOT tgisinternal`).Scan(&states); err != nil {
		t.Fatal(err)
	}
	return states
}

// The owner of the dataset may be a role that row security binds.
func TestRemovingATextClearsRowsRowSecurityHidesPostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `ALTER TABLE removal_notes OWNER TO filterest_basic; ALTER TABLE removal_notes_lang_embeddings OWNER TO filterest_basic;
		ALTER TABLE removal_notes ENABLE ROW LEVEL SECURITY; ALTER TABLE removal_notes FORCE ROW LEVEL SECURITY;
		ALTER TABLE removal_notes_lang_embeddings ENABLE ROW LEVEL SECURITY; ALTER TABLE removal_notes_lang_embeddings FORCE ROW LEVEL SECURITY;
		CREATE POLICY removal_read ON removal_notes_lang_embeddings FOR SELECT USING (true);
		GRANT ALL ON ALL TABLES IN SCHEMA public TO filterest_basic; GRANT ALL ON SCHEMA public TO filterest_basic`)
	before := removalTriggers(t, db)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	removalExec(t, tx, `SET LOCAL ROLE filterest_basic`)
	var visible int
	if err := tx.QueryRow(`SELECT count(*) FROM removal_notes`).Scan(&visible); err != nil || visible != 0 {
		t.Fatalf("row security must hide every row from the owner here: %d %v", visible, err)
	}
	for _, statement := range []string{`UPDATE removal_notes SET embedding_vector=NULL`, `DELETE FROM removal_notes_lang_embeddings`} {
		if result, err := tx.Exec(statement); err != nil {
			t.Fatal(err)
		} else if affected, _ := result.RowsAffected(); affected != 0 {
			t.Fatalf("row security must leave every row out of %s: %d", statement, affected)
		}
	}
	text, err := ai_features.ReadTextColumns(tx, removalDataset)
	if err != nil {
		t.Fatal(err)
	}
	removalExec(t, tx, `ALTER TABLE removal_notes DROP COLUMN backstage`)
	if err := text.ClearRemoved(tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(`SELECT count(*) FROM removal_notes`).Scan(&visible); err != nil || visible != 0 {
		t.Fatalf("row security must be back before anything else runs: %d %v", visible, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	assertNoEmbedding(t, db)
	if after := removalTriggers(t, db); after != before {
		t.Fatalf("%s became %s", before, after)
	}
}

// A removal that cannot clear the embeddings does not happen.
func TestRemovingATextNeedsTheEmbeddingsClearedPostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `CREATE RULE removal_kept AS ON UPDATE TO removal_notes DO INSTEAD NOTHING`)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	err = drop("backstage")(tx)
	_ = tx.Rollback()
	if err == nil || !strings.Contains(err.Error(), "could not be cleared") {
		t.Fatalf("the removal went on: %v", err)
	}
	if got := removalState(t, db, removalDataset); got != removalKept {
		t.Fatal(got)
	}
}

// Row security that cannot be lifted hides rows from the check as well, so it refuses.
func TestRemovingATextRefusesUncheckedRowsPostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `ALTER TABLE removal_notes OWNER TO filterest_basic; ALTER TABLE removal_notes_lang_embeddings ENABLE ROW LEVEL SECURITY;
		GRANT ALL ON ALL TABLES IN SCHEMA public TO filterest_basic; GRANT ALL ON SCHEMA public TO filterest_basic`)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	removalExec(t, tx, `SET LOCAL ROLE filterest_basic`)
	text, err := ai_features.ReadTextColumns(tx, removalDataset)
	if err != nil {
		t.Fatal(err)
	}
	removalExec(t, tx, `ALTER TABLE removal_notes DROP COLUMN backstage`)
	if err := text.ClearRemoved(tx); err == nil || !strings.Contains(err.Error(), "could not be cleared") {
		t.Fatalf("rows nobody could check passed as cleared: %v", err)
	}
}

// A dataset's own constraints and generated fields may need a vector: it then holds no text.
func TestRemovingATextKeepsTheDatasetsConstraintsPostgres(t *testing.T) {
	db := removalPostgres(t)
	for _, constraint := range []string{
		`ALTER TABLE removal_notes ADD CHECK (embedding_vector IS NOT NULL)`, `ALTER TABLE removal_notes ALTER embedding_vector SET NOT NULL`,
		`ALTER TABLE removal_notes ADD size integer NOT NULL GENERATED ALWAYS AS (vector_dims(embedding_vector)) STORED`,
	} {
		removalReset(t, db)
		removalExec(t, db, constraint)
		inTransaction(t, db, true, drop("backstage"))
		var content, matching, language, jobs, edits int
		if err := db.QueryRow(`SELECT count(*) FILTER (WHERE vector_norm(embedding_vector) > 0), count(*) FILTER (WHERE embedding_vector <=> '[1,0]' <= 2),
			(SELECT count(*) FROM removal_notes_lang_embeddings), (SELECT count(*) FROM system_embedding_refresh_jobs), (SELECT count(*) FROM removal_edits)
			FROM removal_notes`).Scan(&content, &matching, &language, &jobs, &edits); err != nil {
			t.Fatal(err)
		}
		if content != 0 || matching != 0 || language != 0 || jobs != 3 || edits != 0 {
			t.Errorf("%s: content=%d matching=%d language=%d jobs=%d edits=%d", constraint, content, matching, language, jobs, edits)
		}
	}
}

// A clearing that was stopped is not tried again in another way: the removal holds the
// dataset's lock, and whoever stopped it wanted it released.
func TestRemovingATextStopsWhenItIsStoppedPostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `CREATE FUNCTION removal_slow(vector) RETURNS integer LANGUAGE plpgsql IMMUTABLE AS
		'BEGIN IF $1 IS NULL THEN PERFORM pg_sleep(60); END IF; RETURN 1; END';
		ALTER TABLE removal_notes ADD slow integer GENERATED ALWAYS AS (removal_slow(embedding_vector)) STORED`)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	removalExec(t, tx, `SET LOCAL statement_timeout = '3s'`)
	if err := drop("backstage")(tx); err == nil || !strings.Contains(err.Error(), "statement timeout") {
		t.Fatalf("the stopped clearing went on: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if got := removalState(t, db, removalDataset); got != removalKept {
		t.Errorf("%s, want %s", got, removalKept)
	}
}

// A dataset's own field may have the embedding column's name.
func TestRemovingATextLeavesAnOrdinaryNamesakePostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `CREATE TABLE removal_plain(id serial PRIMARY KEY, title text, embedding_vector integer DEFAULT 42); INSERT INTO removal_plain(title) VALUES ('kept');
		CREATE DOMAIN removal_vector AS vector(2); CREATE TABLE removal_typed(id serial PRIMARY KEY, title text, embedding_vector removal_vector);
		INSERT INTO removal_typed(title,embedding_vector) VALUES ('cleared','[1,0]')`)
	for _, name := range []string{"removal_plain", "removal_typed"} {
		inTransaction(t, db, true, func(tx *sql.Tx) error { return dtt_2_column_delete.RemoveColumns(tx, name, []string{"title"}) })
	}
	var kept, typed int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM removal_plain WHERE embedding_vector=42), (SELECT count(*) FROM removal_typed WHERE embedding_vector IS NOT NULL)`).
		Scan(&kept, &typed); err != nil || kept != 1 || typed != 0 {
		t.Errorf("namesake kept=%d, vectors of a domain type left=%d, %v", kept, typed, err)
	}
}

// A partition's own trigger settings survive, whatever its parent's are.
func TestRemovingATextKeepsEveryPartitionsTriggersPostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `CREATE TABLE removal_parts(id integer, title text, backstage text, updated timestamptz, embedding_vector vector(2)) PARTITION BY LIST (id);
		CREATE TRIGGER removal_stamp BEFORE UPDATE ON removal_parts FOR EACH ROW EXECUTE FUNCTION removal_stamp()`)
	for id, state := range []string{"DISABLE TRIGGER", "ENABLE REPLICA TRIGGER", "ENABLE TRIGGER", "ENABLE ALWAYS TRIGGER"} {
		removalExec(t, db, fmt.Sprintf(`CREATE TABLE removal_part_%[1]d PARTITION OF removal_parts FOR VALUES IN (%[1]d); ALTER TABLE ONLY removal_part_%[1]d %[2]s removal_stamp;
			INSERT INTO removal_parts VALUES (%[1]d,'t','backstage',NULL,'[1,0]')`, id, state))
	}
	// The language table is partitioned as well, and one partition's copy of its trigger is off.
	removalExec(t, db, `CREATE FUNCTION removal_pass() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN OLD; END';
		CREATE TABLE removal_parts_lang_embeddings(host_row_id integer, language_code text, embedding vector, content_md5 text) PARTITION BY LIST (language_code);
		CREATE TABLE removal_parts_lang_en PARTITION OF removal_parts_lang_embeddings FOR VALUES IN ('en');
		CREATE TABLE removal_parts_lang_fi PARTITION OF removal_parts_lang_embeddings FOR VALUES IN ('fi');
		CREATE TRIGGER removal_stamp BEFORE DELETE ON removal_parts_lang_embeddings FOR EACH ROW EXECUTE FUNCTION removal_pass();
		ALTER TABLE ONLY removal_parts_lang_fi DISABLE TRIGGER removal_stamp;
		INSERT INTO removal_parts_lang_embeddings VALUES (0,'en','[1,0]','x'),(1,'fi','[0,1]','y')`)
	removalExec(t, db, `INSERT INTO system_db_tables(table_name,schema_name,external_embedding_enabled,external_embedding_policy_configured) VALUES ('removal_parts','public',true,true);
		INSERT INTO system_column_details(id,column_uid,table_uid,column_name,external_embedding_allowed)
		SELECT 910000+a.attnum, 910000+a.attnum, d.table_uid, a.attname, a.attname='title'
		FROM system_db_tables d JOIN pg_attribute a ON a.attrelid='removal_parts'::regclass AND a.attnum>0 WHERE d.table_name='removal_parts'`)
	states := func() (found string) {
		if err := db.QueryRow(`SELECT string_agg(tgrelid::regclass::text || '=' || tgenabled::text, ',' ORDER BY tgrelid::regclass::text) FROM pg_trigger
			WHERE tgname='removal_stamp' AND tgrelid::regclass::text LIKE 'removal_part%'`).Scan(&found); err != nil {
			t.Fatal(err)
		}
		return found
	}
	before := states()
	if before != "removal_part_0=D,removal_part_1=R,removal_part_2=O,removal_part_3=A,removal_parts=O,"+
		"removal_parts_lang_embeddings=O,removal_parts_lang_en=O,removal_parts_lang_fi=D" {
		t.Fatal("the fixture needs four different states:", before)
	}
	inTransaction(t, db, true, func(tx *sql.Tx) error {
		return dtt_2_column_delete.RemoveColumns(tx, "removal_parts", []string{"backstage"})
	})
	var left, edits, jobs int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM removal_parts WHERE embedding_vector IS NOT NULL) + (SELECT count(*) FROM removal_parts_lang_embeddings),
		(SELECT count(*) FROM removal_edits), (SELECT count(*) FROM system_embedding_refresh_jobs)`).Scan(&left, &edits, &jobs); err != nil || left != 0 || edits != 0 || jobs != 4 {
		t.Errorf("left=%d edits=%d jobs=%d %v", left, edits, jobs, err)
	}
	if after := states(); after != before {
		t.Errorf("%s became %s", before, after)
	}
}

// A partitioned dataset holds no rows itself; its partitions' rows are queued as its own,
// also when it has no language table.
func TestRemovingATextQueuesAPartitionedDatasetPostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `CREATE TABLE removal_split(id integer, title text, backstage text, embedding_vector vector(2)) PARTITION BY LIST (id);
		CREATE TABLE removal_split_1 PARTITION OF removal_split FOR VALUES IN (1);
		CREATE TABLE removal_split_2 PARTITION OF removal_split FOR VALUES IN (2);
		INSERT INTO removal_split VALUES (1,'t','backstage','[1,0]'),(2,'t','backstage','[0,1]');
		INSERT INTO system_db_tables(table_name,schema_name,external_embedding_enabled,external_embedding_policy_configured) VALUES ('removal_split','public',true,true);
		INSERT INTO system_column_details(id,column_uid,table_uid,column_name,external_embedding_allowed)
		SELECT 920000+a.attnum, 920000+a.attnum, d.table_uid, a.attname, a.attname='title'
		FROM system_db_tables d JOIN pg_attribute a ON a.attrelid='removal_split'::regclass AND a.attnum>0 WHERE d.table_name='removal_split'`)
	inTransaction(t, db, true, func(tx *sql.Tx) error {
		return dtt_2_column_delete.RemoveColumns(tx, "removal_split", []string{"backstage"})
	})
	var left, jobs int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM removal_split WHERE embedding_vector IS NOT NULL), (SELECT count(*) FROM system_embedding_refresh_jobs)`).
		Scan(&left, &jobs); err != nil || left != 0 || jobs != 2 {
		t.Errorf("left=%d jobs=%d %v", left, jobs, err)
	}
}

// PostgreSQL cuts names at 63 bytes, so a language table's name may name something else.
func TestRemovingATextEmptiesNoOtherTablePostgres(t *testing.T) {
	db := removalPostgres(t)
	for _, name := range []string{strings.Repeat("a", 63), strings.Repeat("b", 62), strings.Repeat("c", 48), "short_notes"} {
		cut := (name + "_lang_embeddings")
		if len(cut) > 63 {
			cut = cut[:63]
		}
		removalExec(t, db, fmt.Sprintf(`CREATE TABLE %s(id integer PRIMARY KEY, title text); INSERT INTO %s VALUES (1,'kept')`, name, name))
		if cut != name {
			removalExec(t, db, fmt.Sprintf(`CREATE TABLE %s(id integer, host_row_id integer, language_code text, embedding text); INSERT INTO %s VALUES (1,1,'en','kept')`, cut, cut))
		}
		inTransaction(t, db, true, func(tx *sql.Tx) error { return dtt_2_column_delete.RemoveColumns(tx, name, []string{"title"}) })
		for _, table := range []string{name, cut} {
			var rows int
			if err := db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&rows); err != nil || rows != 1 {
				t.Errorf("%d bytes: %s has %d rows, %v", len(name), table, rows, err)
			}
		}
	}
	// A language table registered as a dataset may itself be that long-named relation.
	self := strings.Repeat("e", 63)
	removalExec(t, db, fmt.Sprintf(`CREATE TABLE %s(host_row_id integer, language_code text, embedding vector, content_md5 text); INSERT INTO %s VALUES (1,'en','[1,0]','x')`, self, self))
	inTransaction(t, db, true, func(tx *sql.Tx) error { return dtt_2_column_delete.RemoveColumns(tx, self, []string{"content_md5"}) })
	var own int
	if err := db.QueryRow(`SELECT count(*) FROM ` + self).Scan(&own); err != nil || own != 1 {
		t.Errorf("the dataset's own rows were taken for its language embeddings: %d %v", own, err)
	}
	// A cut name that does belong to the dataset's own language table is emptied.
	name := strings.Repeat("d", 50)
	helper := (name + "_lang_embeddings")[:63]
	removalExec(t, db, fmt.Sprintf(`CREATE TABLE %s(id integer PRIMARY KEY, title text);
		CREATE TABLE %s(host_row_id integer, language_code text, embedding vector, content_md5 text); INSERT INTO %s VALUES (1,'en','[1,0]','x')`, name, helper, helper))
	inTransaction(t, db, true, func(tx *sql.Tx) error { return dtt_2_column_delete.RemoveColumns(tx, name, []string{"title"}) })
	var rows int
	if err := db.QueryRow(`SELECT count(*) FROM ` + helper).Scan(&rows); err != nil || rows != 0 {
		t.Errorf("the dataset's own language table keeps %d rows, %v", rows, err)
	}
}

// A language table is the dataset's by its name unless its key says otherwise: it may be
// registered as a dataset, and tables older than the key have none.
func TestRemovingATextKnowsItsLanguageTablePostgres(t *testing.T) {
	db := removalPostgres(t)
	const keyless = `ALTER TABLE removal_notes_lang_embeddings DROP CONSTRAINT removal_notes_lang_embeddings_host_row_id_fkey;`
	const registered = `INSERT INTO system_db_tables(table_name,schema_name) VALUES ('removal_notes_lang_embeddings','public');`
	for _, step := range []struct {
		name, prepare string
		refused       bool
	}{
		{"its own key", "", false}, {"registered", registered, false}, {"no key", keyless, false}, {"registered without a key", keyless + registered, false},
		{"another dataset's key", keyless + `ALTER TABLE removal_notes_lang_embeddings ADD FOREIGN KEY (host_row_id) REFERENCES removal_archive(id)`, true},
		{"another dataset's unchecked key", keyless + `ALTER TABLE removal_notes_lang_embeddings ADD FOREIGN KEY (host_row_id) REFERENCES removal_archive(id) NOT VALID`, true},
		{"a key of another column", `ALTER TABLE removal_notes_lang_embeddings ADD archive_id integer REFERENCES removal_archive(id)`, false},
	} {
		t.Run(step.name, func(t *testing.T) {
			removalReset(t, db)
			removalExec(t, db, `DELETE FROM system_db_tables WHERE table_name='removal_notes_lang_embeddings'; DROP TABLE IF EXISTS removal_archive;
				CREATE TABLE removal_archive(id integer PRIMARY KEY); INSERT INTO removal_archive SELECT generate_series(1,3)`)
			removalExec(t, db, step.prepare)
			tx, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()
			want := removalQueued
			if err = drop("backstage")(tx); step.refused {
				want = removalKept
				if err == nil || !strings.Contains(err.Error(), "refers to another dataset") {
					t.Fatalf("another dataset's table was taken for its own: %v", err)
				}
				err = tx.Rollback()
			} else if err == nil {
				err = tx.Commit()
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := removalState(t, db, removalDataset); got != want {
				t.Errorf("%s, want %s", got, want)
			}
		})
	}
}

// A child's own text is cleared with the child's rows, and equal ids in parent and child
// do not stop the parent's queue.
func TestRemovingTextsAcrossInheritancePostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `CREATE TABLE removal_children(aside text, PRIMARY KEY (id)) INHERITS (removal_notes);
		INSERT INTO removal_children(id,title,backstage,embedding_vector,aside) VALUES (1,'t','b','[1,0]','a'),(11,'t','b','[1,0]','a')`)
	count := func(query string) (n int) {
		t.Helper()
		if err := db.QueryRow(query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	inTransaction(t, db, true, func(tx *sql.Tx) error {
		return dtt_2_column_delete.RemoveColumns(tx, "removal_children", []string{"aside"})
	})
	if child, parent := count(`SELECT count(*) FROM ONLY removal_children WHERE embedding_vector IS NOT NULL`),
		count(`SELECT count(*) FROM ONLY removal_notes WHERE embedding_vector IS NOT NULL`); child != 0 || parent != 3 {
		t.Fatalf("a child's own text: child=%d parent=%d", child, parent)
	}
	inTransaction(t, db, true, drop("backstage"))
	if left, jobs := count(`SELECT count(*) FROM removal_notes WHERE embedding_vector IS NOT NULL`),
		count(`SELECT count(*) FROM system_embedding_refresh_jobs`); left != 0 || jobs != 4 {
		t.Fatalf("a parent's text: left=%d jobs=%d", left, jobs)
	}
}

// A dataset without embeddings loses a text like before, and gets no queue.
func TestRemovingATextOfADatasetWithoutEmbeddingsPostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `DROP TABLE removal_notes_lang_embeddings; ALTER TABLE removal_notes DROP COLUMN embedding_vector`)
	inTransaction(t, db, true, drop("backstage"))
	var jobs, edits int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM system_embedding_refresh_jobs), (SELECT count(*) FROM removal_edits)`).Scan(&jobs, &edits); err != nil || jobs != 0 || edits != 0 {
		t.Fatalf("jobs=%d edits=%d %v", jobs, edits, err)
	}
}

func removalReset(t *testing.T, db *sql.DB) {
	t.Helper()
	removalExec(t, db, `DROP TABLE IF EXISTS removal_notes_lang_embeddings, removal_notes, removal_edits CASCADE;
		DROP FUNCTION IF EXISTS removal_stamp(), removal_keep() CASCADE; ALTER TABLE system_embedding_refresh_jobs DROP CONSTRAINT IF EXISTS removal_refused; DELETE FROM system_embedding_refresh_jobs;
		DELETE FROM system_column_details WHERE column_uid BETWEEN 900000 AND 900999; DELETE FROM system_db_tables WHERE table_name='removal_notes';`+removalFixture)
}

// A child dataset inherits its parent's columns, and its own embeddings with them.
func TestRemovingAParentsTextClearsTheChildrensEmbeddingsPostgres(t *testing.T) {
	db := removalPostgres(t)
	removalExec(t, db, `CREATE TABLE removal_children() INHERITS (removal_notes);
		CREATE TABLE removal_children_lang_embeddings(host_row_id integer, language_code text, embedding vector, updated timestamptz DEFAULT now(), content_md5 text);
		INSERT INTO system_db_tables(table_name,schema_name) VALUES ('removal_children','public');
		INSERT INTO removal_children SELECT g,'t','backstage','C',g,'2026-01-01','[1,0]' FROM generate_series(11,12) g;
		INSERT INTO removal_children_lang_embeddings(host_row_id) VALUES (11)`)
	// One child has its own embeddings and no registration; a removal must not depend on it.
	removalExec(t, db, `CREATE TABLE removal_orphans(embedding_vector vector(2)) INHERITS (removal_notes);
		INSERT INTO removal_orphans(id,backstage,embedding_vector) VALUES (21,'backstage','[1,0]')`)
	inTransaction(t, db, true, drop("backstage"))
	var orphans int
	if err := db.QueryRow(`SELECT count(*) FROM removal_orphans WHERE embedding_vector IS NOT NULL`).Scan(&orphans); err != nil || orphans != 0 {
		t.Fatalf("an unregistered child keeps %d embeddings: %v", orphans, err)
	}
	if got := removalState(t, db, "removal_children"); got != "general=0 language=0 jobs=6 edits=0 stamped=0" {
		t.Fatal(got) // The parent's queue names every row it lists, its children's too, as before.
	}
}

// Whatever the order of a running generation and the removal, no embedding made of the
// removed text is left: the store either commits first and is cleared, or finds the
// change and drops its result.
func TestNoConcurrentEmbeddingOutlivesARemovedTextPostgres(t *testing.T) {
	db := removalPostgres(t)
	vector := []float32{0, 1}
	queue := `INSERT INTO system_embedding_refresh_jobs(table_uid,row_id) SELECT table_uid,1 FROM system_db_tables WHERE table_name='removal_notes'`
	changes := map[string]func(*sql.Tx) error{"drop": drop("backstage"), "text to number": func(tx *sql.Tx) error {
		// No editor changes a text to another type, but the field's approval and name stay, so this is the stricter race.
		text, err := ai_features.ReadTextColumns(tx, removalDataset)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`ALTER TABLE removal_notes ALTER COLUMN backstage TYPE integer USING 1`); err != nil {
			return err
		}
		return text.ClearRemoved(tx)
	}}
	stores := map[string]func(between func()) error{
		"worker": func(between func()) error {
			removalExec(t, db, queue)
			var once sync.Once // The generator runs once per kind of embedding.
			return ai_features.RunOneEmbeddingJob(db, func(context.Context, string) ([]float32, error) { once.Do(between); return vector, nil })
		},
		"stream": func(between func()) error {
			_, sources, err := ai_features.ResolveExternalEmbeddingSourceColumns(db, removalDataset)
			if err != nil {
				return err
			}
			between()
			if err := ai_features.StoreStreamedEmbedding(db, removalDataset, 1, vector, sources); !errors.Is(err, ai_features.ErrEmbeddingSourcesChanged) {
				return err
			}
			return nil
		},
	}
	for storeName, store := range stores {
		for changeName, change := range changes {
			// The worker reads a dropped column by name and fails, to be retried; otherwise it finds its job
			// changed and stores nothing. The streaming generator finds its fields changed.
			refused := func(err error) bool {
				return err == nil || storeName == "worker" && changeName == "drop" && strings.Contains(err.Error(), `column "backstage" does not exist`)
			}
			t.Run(storeName+"/"+changeName+"/before the store", func(t *testing.T) {
				removalReset(t, db)
				if err := store(func() { inTransaction(t, db, true, change) }); !refused(err) {
					t.Fatal(err)
				}
				assertNoEmbedding(t, db)
			})
			t.Run(storeName+"/"+changeName+"/around the store", func(t *testing.T) {
				removalReset(t, db)
				committed := make(chan error, 1)
				err := store(func() {
					tx, err := db.Begin()
					if err != nil {
						t.Fatal(err)
					}
					if err := change(tx); err != nil {
						t.Fatal(err)
					}
					go func() {
						if err := removalAwaitLock(db); err != nil {
							_ = tx.Rollback()
							committed <- err
							return
						}
						committed <- tx.Commit()
					}()
				})
				if err := <-committed; err != nil {
					t.Fatal("the store must have waited for the removal: ", err)
				}
				if !refused(err) {
					t.Fatal(err)
				}
				assertNoEmbedding(t, db)
			})
			t.Run(storeName+"/"+changeName+"/after the store", func(t *testing.T) {
				removalReset(t, db)
				err := store(func() {})
				var stored int
				if readErr := db.QueryRow(`SELECT count(*) FROM removal_notes WHERE embedding_vector::text='[0,1]'`).Scan(&stored); readErr != nil || stored != 1 {
					t.Fatalf("the store must succeed here: %v, %d stored, %v", err, stored, readErr)
				}
				inTransaction(t, db, true, change)
				assertNoEmbedding(t, db)
			})
		}
	}
	// A store that already holds the row makes the removal wait, and is cleared by it.
	t.Run("removal waits for a store under way", func(t *testing.T) {
		removalReset(t, db)
		storing, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		removalExec(t, storing, `SELECT 1 FROM removal_notes WHERE id=1 FOR UPDATE`)
		done := make(chan error, 1)
		go func() {
			tx, err := db.Begin()
			if err == nil {
				if err = drop("backstage")(tx); err == nil {
					err = tx.Commit()
				}
			}
			done <- err
		}()
		if err := removalAwaitLock(db); err != nil {
			t.Fatal("the removal must wait for the store: ", err)
		}
		removalExec(t, storing, `UPDATE removal_notes SET embedding_vector='[0,1]' WHERE id=1`)
		if err := storing.Commit(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		assertNoEmbedding(t, db)
	})
}

// removalAwaitLock returns when another connection waits for a lock.
func removalAwaitLock(db *sql.DB) error {
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		var waiting bool
		if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM pg_locks WHERE NOT granted AND relation='removal_notes'::regclass)`).Scan(&waiting); err != nil {
			return err
		} else if waiting {
			return nil
		}
	}
	return errors.New("no connection waited for the dataset's lock")
}

func assertNoEmbedding(t *testing.T, db *sql.DB) {
	t.Helper()
	var general, language int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM removal_notes WHERE embedding_vector IS NOT NULL),
		(SELECT count(*) FROM removal_notes_lang_embeddings)`).Scan(&general, &language); err != nil {
		t.Fatal(err)
	}
	if general != 0 || language != 0 {
		t.Fatalf("embeddings made of the removed text remain: general=%d language=%d", general, language)
	}
}

// Unchanged fields must not stop a generation, and a missing row is no error.
func TestStreamedEmbeddingsAreStoredWhileTheFieldsStayPostgres(t *testing.T) {
	db := removalPostgres(t)
	_, sources, err := ai_features.ResolveExternalEmbeddingSourceColumns(db, removalDataset)
	if err != nil || len(sources) != 2 {
		t.Fatalf("%v %v", sources, err)
	}
	for _, row := range []int{1, 99} {
		if err := ai_features.StoreStreamedEmbedding(db, removalDataset, row, []float32{0, 1}, sources); err != nil {
			t.Fatal(err)
		}
	}
	var stored string
	if err := db.QueryRow(`SELECT embedding_vector::text FROM removal_notes WHERE id=1`).Scan(&stored); err != nil || stored != "[0,1]" {
		t.Fatalf("%s %v", stored, err)
	}
	removalExec(t, db, `UPDATE system_column_details SET external_embedding_allowed=false WHERE column_name='backstage' AND column_uid BETWEEN 900000 AND 900999`)
	if err := ai_features.StoreStreamedEmbedding(db, removalDataset, 1, []float32{1, 1}, sources); !errors.Is(err, ai_features.ErrEmbeddingSourcesChanged) {
		t.Fatalf("a withdrawn approval must stop the generation: %v", err)
	}
}
