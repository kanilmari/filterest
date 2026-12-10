// Proves additive group IDs through the maintained migration runner and owned PG.
// Connects missing defaults, preserved site allocators, rollback and dump/restore.
// Normal authenticated HTTP201 remains a separate unchanged C17 release gate.
package migrations

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

const groupIDMigration = "20261210000001_complete_user_group_id_generation.sql"
const groupIDOwner = "20261210000009_record_database_release_user_group_ids.sql"

var groupFixtureNumber atomic.Int64

func groupIDFixture(t *testing.T, root *sql.DB, dsn string) (*sql.DB, string) {
	t.Helper()
	name := fmt.Sprintf("group_fixture_%d", groupFixtureNumber.Add(1))
	evidenceSQL(t, root, "CREATE DATABASE "+name)
	dsn = strings.Replace(dsn, "dbname=postgres", "dbname="+name, 1)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	evidenceSQL(t, db, `CREATE TABLE system_user_groups(id bigint PRIMARY KEY, name text,
 created timestamptz, updated timestamptz, creation_spec text);
 CREATE TABLE memberships(group_id bigint REFERENCES system_user_groups(id), note text);
 CREATE TABLE rights(group_id bigint REFERENCES system_user_groups(id), note text);
 CREATE TABLE system_data_repair_records(migration text, action text, detail jsonb);
 CREATE TABLE system_db_version(version text, description text);
 CREATE TABLE system_schema_migrations(filename text PRIMARY KEY, applied_at timestamptz DEFAULT now(),
 content_sha256 text, outcome text, provenance text);`)
	return db, dsn
}

func groupIDValue(t *testing.T, db *sql.DB, query string) string {
	t.Helper()
	var value string
	if err := db.QueryRow(query).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func groupIDRun(t *testing.T, db *sql.DB, replay bool) error {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{groupIDMigration, groupIDOwner} {
		writeMigrationFile(t, dir, name, string(evidenceSource(t, "migrations", name)))
	}
	if replay {
		// A second synthetic filename exercises SQL idempotence as well as the
		// normal filename-ledger skip, without rewriting recorded evidence.
		writeMigrationFile(t, dir, "20261210000002_fixture_replay.sql", string(evidenceSource(t, "migrations", groupIDMigration)))
	}
	return RunMigrations(db, dir)
}

func groupIDRequire(t *testing.T, db *sql.DB, replay bool) {
	t.Helper()
	if err := groupIDRun(t, db, replay); err != nil {
		t.Fatal(err)
	}
}

func groupIDRows(t *testing.T, db *sql.DB) string {
	t.Helper()
	return groupIDValue(t, db, `SELECT jsonb_build_object(
 'groups',(SELECT jsonb_agg(to_jsonb(g) ORDER BY id) FROM system_user_groups g),
 'memberships',(SELECT jsonb_agg(to_jsonb(m) ORDER BY group_id) FROM memberships m),
 'rights',(SELECT jsonb_agg(to_jsonb(r) ORDER BY group_id) FROM rights r))::text`)
}

func groupIDAllocator(t *testing.T, db *sql.DB) string {
	t.Helper()
	return groupIDValue(t, db, `SELECT jsonb_build_object(
 'column',(SELECT jsonb_build_array(a.attidentity,a.attgenerated,d.adbin::text)
 FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum
 WHERE a.attrelid='system_user_groups'::regclass AND a.attname='id'),
 'sequences',(SELECT jsonb_agg(jsonb_build_array(c.oid,c.relowner,c.relacl,to_jsonb(s),
 (SELECT jsonb_agg(to_jsonb(d) ORDER BY d.refobjid,d.refobjsubid) FROM pg_depend d
 WHERE d.classid='pg_class'::regclass AND d.objid=c.oid)) ORDER BY c.oid)
 FROM pg_sequences s JOIN pg_namespace n ON n.nspname=s.schemaname
 JOIN pg_class c ON c.relnamespace=n.oid AND c.relname=s.sequencename
 WHERE s.schemaname='public'))::text`)
}

func TestUserGroupIDMissingAllocatorPostgres(t *testing.T) {
	root, dsn := migrationEvidenceDisposableDB(t)
	for _, tc := range []struct {
		name string
		seed string
		want string
	}{
		{"empty", "", "1"},
		{"null-normalized-to-missing", "ALTER TABLE system_user_groups ALTER id SET DEFAULT NULL::bigint;", "1"},
		{"seeded", "INSERT INTO system_user_groups VALUES(1,'one'),(2,'two'),(3,'three');", "4"},
		{"large-id", "INSERT INTO system_user_groups VALUES(5000000000,'site value');", "5000000001"},
		{"application-owner", "CREATE ROLE group_app_owner; ALTER TABLE system_user_groups OWNER TO group_app_owner;", "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := groupIDFixture(t, root, dsn)
			evidenceSQL(t, db, tc.seed)
			if tc.name == "null-normalized-to-missing" && groupIDValue(t, db, `SELECT count(*)::text
 FROM pg_attrdef WHERE adrelid='system_user_groups'::regclass`) != "0" {
				t.Fatal("this NULL form must genuinely normalize to a missing default")
			}
			before := groupIDRows(t, db)
			groupIDRequire(t, db, false)
			if groupIDRows(t, db) != before {
				t.Fatal("repair changed existing group values")
			}
			if tc.name == "application-owner" {
				if groupIDValue(t, db, `SELECT pg_get_userbyid(relowner) FROM pg_class WHERE oid='system_user_groups_id_seq'::regclass`) != "group_app_owner" {
					t.Fatal("new sequence did not keep the table's application owner")
				}
			}
			insert := `INSERT INTO system_user_groups(name) VALUES('owned new group') RETURNING id::text`
			var got string
			if tc.name == "application-owner" {
				// SET LOCAL is confined to this transaction, never left on a pooled connection.
				tx, err := db.Begin()
				if err != nil {
					t.Fatal(err)
				}
				defer tx.Rollback()
				if _, err := tx.Exec("SET LOCAL ROLE group_app_owner"); err != nil {
					t.Fatal(err)
				}
				if err := tx.QueryRow(insert).Scan(&got); err != nil {
					t.Fatal(err)
				}
				if err := tx.Commit(); err != nil {
					t.Fatal(err)
				}
			} else {
				got = groupIDValue(t, db, insert)
			}
			if got != tc.want {
				t.Fatalf("next ID=%s want=%s", got, tc.want)
			}
			allocated, rows := groupIDAllocator(t, db), groupIDRows(t, db)
			groupIDRequire(t, db, true)
			if groupIDAllocator(t, db) != allocated || groupIDRows(t, db) != rows {
				t.Fatal("SQL replay changed allocated IDs or sequence state")
			}
			assertMigrationEvidence(t, db, groupIDMigration, string(evidenceSource(t, "migrations", groupIDMigration)), outcomeApplied, "runner")
			if groupIDValue(t, db, `SELECT count(*)::text FROM system_db_version WHERE version='9.13.19'`) != "1" {
				t.Fatal("missing unique version owner row")
			}
		})
	}
}

func TestUserGroupIDPreservesExistingAllocatorsPostgres(t *testing.T) {
	root, dsn := migrationEvidenceDisposableDB(t)
	evidenceSQL(t, root, "CREATE ROLE group_sequence_reader")
	for _, tc := range []struct{ name, setup string }{
		{"owned-sequence-ahead", `CREATE SEQUENCE site_group_ids START WITH 9001 CACHE 7;
 ALTER SEQUENCE site_group_ids OWNED BY system_user_groups.id;
 ALTER TABLE system_user_groups ALTER id SET DEFAULT nextval('site_group_ids'); SELECT nextval('site_group_ids');`},
		{"shared-sequence-default", `CREATE SEQUENCE site_group_ids START WITH 9101;
 CREATE TABLE other_records(id bigint DEFAULT nextval('site_group_ids'));
 ALTER SEQUENCE site_group_ids OWNED BY other_records.id;
 ALTER TABLE system_user_groups ALTER id SET DEFAULT nextval('site_group_ids');`},
		{"custom-function", `CREATE SEQUENCE site_group_ids START WITH 9201;
 CREATE FUNCTION site_group_allocator() RETURNS bigint LANGUAGE sql VOLATILE
 AS $$SELECT nextval('site_group_ids')$$;
 ALTER TABLE system_user_groups ALTER id SET DEFAULT site_group_allocator();`},
		{"stable-custom-function", `CREATE SEQUENCE site_group_ids START WITH 9251;
 CREATE FUNCTION next_group_id() RETURNS bigint LANGUAGE sql STABLE
 AS $$SELECT nextval('site_group_ids')$$;
 ALTER TABLE system_user_groups ALTER id SET DEFAULT next_group_id();`},
		{"identity-always", `ALTER TABLE system_user_groups ALTER id ADD GENERATED ALWAYS AS IDENTITY (START WITH 9301 CACHE 7);`},
		{"identity-by-default", `ALTER TABLE system_user_groups ALTER id ADD GENERATED BY DEFAULT AS IDENTITY (START WITH 9401);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := groupIDFixture(t, root, dsn)
			evidenceSQL(t, db, `INSERT INTO system_user_groups VALUES(1,'site group','2001-01-01Z','2002-01-01Z','site origin');
 INSERT INTO memberships VALUES(1,'membership'); INSERT INTO rights VALUES(1,'right');`+tc.setup)
			evidenceSQL(t, db, "GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO group_sequence_reader")
			before, rows := groupIDAllocator(t, db), groupIDRows(t, db)
			groupIDRequire(t, db, true)
			if groupIDAllocator(t, db) != before || groupIDRows(t, db) != rows {
				t.Fatal("existing default/identity/sequence/ACL/values changed")
			}
			if got := groupIDValue(t, db, `INSERT INTO system_user_groups(name) VALUES('new group') RETURNING (id>1)::text`); got != "true" {
				t.Fatal("preserved allocator did not supply the next ID")
			}
		})
	}
}

func TestUserGroupIDRefusalAndRollbackPostgres(t *testing.T) {
	root, dsn := migrationEvidenceDisposableDB(t)
	for _, tc := range []struct{ name, setup, refusal string }{
		{"foreign-sequence-name", `CREATE TABLE other_records(id bigint);
 CREATE SEQUENCE system_user_groups_id_seq OWNED BY other_records.id;`, "conflicting sequence; no adoption"},
		{"orphan-owned-sequence", `CREATE SEQUENCE site_group_ids OWNED BY system_user_groups.id;`, "conflicting sequence; no adoption"},
		{"null-cast-default", `ALTER TABLE system_user_groups ALTER id SET DEFAULT (NULL::integer)::bigint;`, "default is not an allocator"},
		{"constant-default", `ALTER TABLE system_user_groups ALTER id SET DEFAULT 42;`, "default is not an allocator"},
		{"constant-arithmetic", `ALTER TABLE system_user_groups ALTER id SET DEFAULT (40 + 2);`, "default is not an allocator"},
		{"integer-id", `ALTER TABLE system_user_groups ALTER id TYPE integer;`, "unsupported id column"},
		{"before-insert-trigger", `CREATE FUNCTION site_group_trigger() RETURNS trigger LANGUAGE plpgsql
 AS $$BEGIN NEW.id:=9001; RETURN NEW; END$$;
 CREATE TRIGGER site_group_trigger BEFORE INSERT ON system_user_groups FOR EACH ROW EXECUTE FUNCTION site_group_trigger();`, "unreviewed before-insert allocator"},
		{"exhausted-bigint", `INSERT INTO system_user_groups(id,name) VALUES(9223372036854775807,'last ID');`, "bigint ID space exhausted"},
		{"completion-write-failure", `ALTER TABLE system_data_repair_records ADD CHECK(migration<>'user_group_id_generation');`, "violates check constraint"},
		{"ledger-write-failure", `ALTER TABLE system_schema_migrations ADD CHECK(filename<>'20261210000001_complete_user_group_id_generation.sql');`, "tracking insert failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := groupIDFixture(t, root, dsn)
			evidenceSQL(t, db, tc.setup)
			before, rows := groupIDAllocator(t, db), groupIDRows(t, db)
			if err := groupIDRun(t, db, false); err == nil || !strings.Contains(err.Error(), tc.refusal) {
				t.Fatalf("expected refusal %q, got %v", tc.refusal, err)
			}
			if groupIDAllocator(t, db) != before || groupIDRows(t, db) != rows {
				t.Fatal("refusal left partial DDL, allocation or group changes")
			}
			if groupIDValue(t, db, `SELECT ((SELECT count(*) FROM system_schema_migrations)+
 (SELECT count(*) FROM system_data_repair_records)+(SELECT count(*) FROM system_db_version))::text`) != "0" {
				t.Fatal("failed repair retained completion, ledger or version")
			}
		})
	}
}

func TestUserGroupIDConcurrentInsertAndRestorePostgres(t *testing.T) {
	root, dsn := migrationEvidenceDisposableDB(t)
	db, sourceDSN := groupIDFixture(t, root, dsn)
	evidenceSQL(t, db, `INSERT INTO system_user_groups VALUES(7000000000,'preserved group');
 INSERT INTO memberships VALUES(7000000000,'membership'); INSERT INTO rights VALUES(7000000000,'right');`)
	groupIDRequire(t, db, false)
	start, ids, errors := make(chan struct{}), make(chan int64, 2), make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			var id int64
			err := db.QueryRow(`INSERT INTO system_user_groups(name) VALUES('concurrent group') RETURNING id`).Scan(&id)
			ids <- id
			errors <- err
		}()
	}
	close(start)
	a, b := <-ids, <-ids
	if err1, err2 := <-errors, <-errors; err1 != nil || err2 != nil || a == b || a <= 7000000000 || b <= 7000000000 {
		t.Fatalf("concurrent allocation failed: ids %d/%d errors %v/%v", a, b, err1, err2)
	}
	before := groupIDRows(t, db)
	allocator := groupIDRestorableAllocator(t, db)
	pgBin := "/usr/lib/postgresql/16/bin"
	if configured := os.Getenv("PG_TEST_BIN"); configured != "" {
		pgBin = configured
	}
	dump, err := exec.Command(filepath.Join(pgBin, "pg_dump"), "--dbname", sourceDSN).Output()
	if err != nil {
		t.Fatal(err)
	}
	restored, targetDSN := groupIDFixture(t, root, dsn)
	// Restore into an empty database, using the normal pg_dump/psql format.
	evidenceSQL(t, restored, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`)
	command := exec.Command(filepath.Join(pgBin, "psql"), "-X", "-q", "-v", "ON_ERROR_STOP=1", "--dbname", targetDSN)
	command.Stdin = strings.NewReader(string(dump))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("restore: %v: %s", err, output)
	}
	if groupIDRows(t, restored) != before {
		t.Fatal("restore changed group/FK values")
	}
	// Object OIDs differ across databases; check the owned allocator and live next ID.
	if groupIDRestorableAllocator(t, restored) != allocator {
		t.Fatal("restore changed sequence/default definition, ownership, ACL or issued state")
	}
	maximum := a
	if b > maximum {
		maximum = b
	}
	var next int64
	if err := restored.QueryRow(`INSERT INTO system_user_groups(name) VALUES('after restore') RETURNING id`).Scan(&next); err != nil || next <= maximum {
		t.Fatalf("restored allocator reused an ID: %d %v", next, err)
	}
}

func groupIDRestorableAllocator(t *testing.T, db *sql.DB) string {
	t.Helper()
	return groupIDValue(t, db, `SELECT jsonb_build_array(
 pg_get_serial_sequence('system_user_groups','id'),
 (SELECT pg_get_expr(adbin,adrelid) FROM pg_attrdef WHERE adrelid='system_user_groups'::regclass),
 (SELECT to_jsonb(s) FROM pg_sequences s WHERE schemaname='public' AND sequencename='system_user_groups_id_seq'),
 (SELECT jsonb_build_array(pg_get_userbyid(relowner),relacl) FROM pg_class WHERE oid='system_user_groups_id_seq'::regclass))::text`)
}
