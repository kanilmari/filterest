// release_migrations_postgres_test.go
// Runs every migration of a release on the previous published release's own database.
// Connects the real migration runner with the live review of privileged functions.
// Proves each file executed, whatever it is called and whether any test names it.
package runtime_grants

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"easelect/backend/core_components/migrations"
)

// The release check (server_tools/release/audit_database_changes.py) exports the
// published baseline into a directory and requires this test to pass, not skip.
func TestReleaseMigrationsUpgradePublishedDatabasePostgres(t *testing.T) {
	baseline := os.Getenv("FILTEREST_RELEASE_BASELINE")
	if baseline == "" {
		t.Skip("the release check supplies FILTEREST_RELEASE_BASELINE")
	}
	var release struct {
		BaseDatabase string   `json:"base_database"`
		Database     string   `json:"database"`
		Migrations   []string `json:"migrations"`
	}
	content, err := os.ReadFile(filepath.Join(baseline, "release.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(content, &release); err != nil {
		t.Fatal(err)
	}
	db, _ := grantDisposableDB(t)
	t.Setenv("EASELECT_MIGRATION_FILE_ALLOWLIST", "")
	loadInstallationPackage(t, db, baseline)
	requireReleaseDatabaseVersion(t, db, release.BaseDatabase)
	before := releaseMigrationRows(t, db)
	directory := filepath.Join("..", "..", "..", "server_tools", "migrations")
	if err := migrations.RunMigrations(db, directory); err != nil {
		t.Fatal("published database could not be upgraded:", err)
	}
	after := releaseMigrationRows(t, db)
	var executed []string
	for name, row := range after {
		if _, existed := before[name]; existed {
			continue
		}
		executed = append(executed, name)
		file, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		want := fmt.Sprintf("%x applied runner", sha256.Sum256(file))
		if row != want {
			t.Errorf("%s did not run completely: %q", name, row)
		}
	}
	sort.Strings(executed)
	sort.Strings(release.Migrations)
	if fmt.Sprint(executed) != fmt.Sprint(release.Migrations) {
		t.Errorf("executed migrations %v, release contains %v", executed, release.Migrations)
	}
	requireReleaseDatabaseVersion(t, db, release.Database)
	for _, problem := range releaseFunctionProblems(t, db, createReleaseRoles(t, db), "") {
		t.Error("after the upgrade:", problem)
	}
	if err := migrations.RunMigrations(db, directory); err != nil {
		t.Fatal("second start after the upgrade failed:", err)
	}
	if fmt.Sprint(releaseMigrationRows(t, db)) != fmt.Sprint(after) {
		t.Error("second start changed the migration ledger")
	}
}

// A new installation never runs the migrations: it gets this release's package,
// whose functions can differ from the ones an upgrade leaves behind.
func TestReleasePackageFunctionsPassTheirReviewPostgres(t *testing.T) {
	db, _ := grantDisposableDB(t)
	loadInstallationPackage(t, db, releasePackage)
	for _, problem := range releaseFunctionProblems(t, db, createReleaseRoles(t, db), "") {
		t.Error("in the installation package:", problem)
	}
}

var releasePackage = filepath.Join("..", "..", "..", "server_tools", "public_bootstrap")

func loadInstallationPackage(t *testing.T, db *sql.DB, directory string) {
	t.Helper()
	for _, name := range []string{"schema.sql", "seed_data.sql"} {
		content, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		fixtureExec(t, db, string(content))
	}
}

func requireReleaseDatabaseVersion(t *testing.T, db *sql.DB, want string) {
	t.Helper()
	var got string
	if err := db.QueryRow(`SELECT version FROM system_db_version ORDER BY applied_at DESC, id DESC LIMIT 1`).Scan(&got); err != nil || got != want {
		t.Fatalf("database version %q, want %q: %v", got, want, err)
	}
}

func releaseMigrationRows(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT filename,concat_ws(' ',content_sha256,outcome,provenance) FROM system_schema_migrations`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var name, evidence string
		if err := rows.Scan(&name, &evidence); err != nil {
			t.Fatal(err)
		}
		result[name] = evidence
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result
}

// The four identities the running application reviews; none owns or grants anything.
func createReleaseRoles(t *testing.T, db *sql.DB) RoleConfiguration {
	t.Helper()
	config := RoleConfiguration{Names: map[string]string{}, ProtectedNames: []string{"fixture_owner"}}
	for _, label := range []string{"basic", "guest", "readonly", "confidential"} {
		config.Names[label] = "release_" + label
		fixtureExec(t, db, "CREATE ROLE "+config.Names[label]+" LOGIN")
	}
	return config
}

// The source tests read CREATE FUNCTION text, which quoting, ALTER or dynamic SQL
// evades. This asks the application's own review about the live catalogue instead:
// triggers with their helpers, column defaults, and privileged functions. An
// optional change runs first in the same, always rolled back, transaction.
func releaseFunctionProblems(t *testing.T, db *sql.DB, config RoleConfiguration, change string) []string {
	t.Helper()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(change); err != nil {
		t.Fatal(err)
	}
	var problems []string
	snapshot, err := LoadGrantSnapshot(ctx, tx, config)
	if err != nil {
		t.Fatal(err)
	}
	for _, blocker := range snapshot.Blockers {
		// Datasets whose table needs an extension or a module this cluster lacks.
		if blocker.Kind == "table" && strings.Contains(blocker.Reason, "missing snapshot identity") {
			continue
		}
		problems = append(problems, strings.TrimSpace(blocker.Kind+" "+blocker.Object+" "+blocker.Column+": "+blocker.Reason))
	}
	if reviewed, err := readNamespaceFunctionSafety(ctx, tx, &snapshot); err != nil {
		t.Fatal(err)
	} else if !reviewed {
		problems = append(problems, "dataset namespace functions differ from their review")
	}
	var shipped, accepted int
	if err := tx.QueryRow(`SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
 WHERE p.prosecdef AND n.nspname !~ '^pg_' AND n.nspname<>'information_schema'
 AND NOT EXISTS(SELECT 1 FROM pg_depend d WHERE d.classid='pg_proc'::regclass AND d.objid=p.oid AND d.deptype='e')`).Scan(&shipped); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(`WITH reviewed_definer_bodies AS (SELECT key AS body_md5,value AS identity FROM jsonb_each($1::jsonb))
 SELECT count(*) FROM (`+reviewedDefinerFunctionsSQL+`) accepted`, string(reviewedDefinerBodiesJSON())).Scan(&accepted); err != nil {
		t.Fatal(err)
	}
	// One reviewed signature can have multiple valid bodies across released
	// schemas. Count signatures, not fingerprints, while still requiring every
	// installed body to match the exact reviewed definition.
	type signature struct{ schema, name, args string }
	signatures := map[signature]bool{}
	for _, entry := range reviewedDefinerBodies {
		signatures[signature{entry.Schema, entry.Name, entry.ArgumentTypes}] = true
	}
	if accepted != len(signatures) || shipped != len(signatures) {
		problems = append(problems, fmt.Sprintf("privileged functions: %d shipped, %d accepted by review, %d listed", shipped, accepted, len(signatures)))
	}
	return problems
}

// Each change leaves the migration itself successful and renews no fingerprint.
func TestReleaseFunctionReviewSeesEveryKindOfChangePostgres(t *testing.T) {
	db, _ := grantDisposableDB(t)
	loadInstallationPackage(t, db, releasePackage)
	config := createReleaseRoles(t, db)
	if problems := releaseFunctionProblems(t, db, config, ""); len(problems) != 0 {
		t.Fatal("shipped functions do not pass their review", problems)
	}
	// Edits a function through its definition and refuses to test an edit that changed nothing.
	edit := func(function, old, new string) string {
		return fmt.Sprintf(`DO $edit$ DECLARE before text := pg_get_functiondef('public.%s'::regprocedure); after text := replace(before,'%s','%s');
 BEGIN IF after=before THEN RAISE EXCEPTION 'edit changed nothing'; END IF; EXECUTE after; END $edit$`, function, old, new)
	}
	for name, change := range map[string]string{
		"quoted namespace helper":       `CREATE OR REPLACE FUNCTION "public"."app_lock_dataset_namespace"() RETURNS void LANGUAGE plpgsql AS $$ BEGIN RETURN; END; $$`,
		"dynamic article helper":        edit("app_article_opener_defaults()", "SELECT", "SELECT "),
		"dynamic trigger body":          edit("protect_row_creator()", "BEGIN", "BEGIN "),
		"dynamic column default":        edit("app_request_actor_id()", "current_setting", " current_setting"),
		"dynamic privileged function":   edit("app_describe_account_name_setting()", "BEGIN", "BEGIN "),
		"trigger function search path":  `ALTER FUNCTION public.protect_row_creator() SET search_path=public`,
		"account helper volatility":     `ALTER FUNCTION public.app_requires_distinct_account_names(bigint) VOLATILE`,
		"invoker becomes privileged":    `ALTER FUNCTION public.protect_row_creator() SECURITY DEFINER`,
		"new unreviewed trigger":        `CREATE FUNCTION public.proof() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'; CREATE TRIGGER proof BEFORE INSERT ON public.system_users FOR EACH ROW EXECUTE FUNCTION public.proof()`,
		"new unreviewed default":        `CREATE FUNCTION public.proof() RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE TABLE public.proof_table(id int DEFAULT public.proof())`,
		"new unlisted privileged":       `CREATE FUNCTION public.proof() RETURNS int LANGUAGE sql SECURITY DEFINER AS 'SELECT 1'`,
		"reviewed trigger switched off": `ALTER TABLE public.system_column_details DISABLE TRIGGER article_field_created`,
	} {
		t.Run(name, func(t *testing.T) {
			if problems := releaseFunctionProblems(t, db, config, change); len(problems) == 0 {
				t.Error("the change passed the review")
			}
		})
	}
	if problems := releaseFunctionProblems(t, db, config, ""); len(problems) != 0 {
		t.Fatal("a rolled back change remained", problems)
	}
}
