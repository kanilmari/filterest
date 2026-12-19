// lookup_path_postgres_test.go
// Checks the lookup paths of a complete installation in a disposable cluster.
// Connects the bootstrap, the lookup path migration and the owner-executed function rules.
// Proves the migration changes only that setting and ends in the same state when repeated.
package runtime_grants

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installBootstrapFixture(t *testing.T) *sql.DB {
	t.Helper()
	owner, _ := grantDisposableDB(t)
	for _, name := range []string{"schema.sql", "seed_data.sql"} {
		content, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "public_bootstrap", name))
		if err != nil {
			t.Fatal(err)
		}
		fixtureExec(t, owner, string(content))
	}
	return owner
}

// installEarlierBootstrapFixture installs the same bootstrap without the lookup path
// migration: its statements, completion record and ledger row are absent, so nothing
// the migration does can become part of the state it is compared with.
func installEarlierBootstrapFixture(t *testing.T) *sql.DB {
	t.Helper()
	owner, _ := grantDisposableDB(t)
	root := filepath.Join("..", "..", "..", "server_tools")
	read := func(path ...string) string {
		content, err := os.ReadFile(filepath.Join(append([]string{root}, path...)...))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	remove := func(text, part string) string {
		if strings.Count(text, part) != 1 {
			t.Fatal("bootstrap does not contain the lookup path migration exactly once", strings.Count(text, part))
		}
		return strings.Replace(text, part, "", 1)
	}
	seed := remove(read("public_bootstrap", "seed_data.sql"), read("migrations", lookupPathMigration))
	seed = remove(seed, ", 'function_lookup_paths'")
	for _, line := range strings.Split(seed, "\n") {
		if strings.Contains(line, "('"+lookupPathMigration+"', ") {
			seed = remove(seed, line+"\n")
		}
	}
	for _, part := range []string{lookupPathMigration, "function_lookup_paths'"} {
		if strings.Contains(seed, part) {
			t.Fatal("earlier bootstrap still contains the migration", part)
		}
	}
	fixtureExec(t, owner, read("public_bootstrap", "schema.sql"))
	fixtureExec(t, owner, seed)
	// The later strict administrator and card heading migrations re-create
	// these functions with pinned paths. Restore their pre-migration settings.
	setEarlierLookupPaths(t, owner, "resolve_effective_row_access", "app_dataset_appearance_v2_rules")
	return owner
}

// setEarlierLookupPaths gives the named functions, or all of them, the path they had
// before the migration.
func setEarlierLookupPaths(t *testing.T, owner *sql.DB, names ...string) {
	t.Helper()
	for name, function := range reviewedLookupPathFunctions(t) {
		if function.PreviousConfig == nil || len(names) > 0 && !strings.Contains(" "+strings.Join(names, " ")+" ", " "+name+" ") {
			continue
		}
		change := "RESET search_path"
		if path := configuredLookupPath(function.PreviousConfig); path != "" {
			change = "SET search_path = " + path
		}
		fixtureExec(t, owner, fmt.Sprintf(`ALTER FUNCTION public.%s(%s) %s`, name, function.Arguments, change))
	}
}

func runLookupPathMigration(t *testing.T, owner *sql.DB) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "migrations", lookupPathMigration))
	if err != nil {
		t.Fatal(err)
	}
	fixtureExec(t, owner, string(content))
}

// Both queries return the functions that break the rule; an installation has none.
const definersWithOpenLookupPathSQL = `SELECT p.oid::regprocedure::text FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
 WHERE p.prosecdef AND n.nspname !~ '^pg_' AND n.nspname<>'information_schema'
 AND NOT EXISTS(SELECT 1 FROM pg_depend d WHERE d.classid='pg_proc'::regclass AND d.objid=p.oid AND d.deptype='e')
 AND NOT EXISTS(SELECT 1 FROM unnest(p.proconfig) s WHERE s ~ '^search_path=pg_catalog, (public, )?pg_temp$') ORDER BY 1`

// A foreign key that updates rows evaluates the table's check functions as its owner.
const checksWithOpenLookupPathSQL = `SELECT DISTINCT p.oid::regprocedure::text FROM pg_constraint k
 JOIN pg_depend d ON d.classid='pg_constraint'::regclass AND d.objid=k.oid AND d.refclassid='pg_proc'::regclass
 JOIN pg_proc p ON p.oid=d.refobjid JOIN pg_namespace n ON n.oid=p.pronamespace
 WHERE k.contype='c' AND n.nspname !~ '^pg_' AND EXISTS(SELECT 1 FROM pg_constraint f WHERE f.contype='f' AND f.conrelid=k.conrelid
  AND (f.confdeltype IN ('n','d') OR f.confupdtype IN ('c','n','d')))
 AND NOT EXISTS(SELECT 1 FROM unnest(p.proconfig) s WHERE s ~ '^search_path=pg_catalog, (public, )?pg_temp$') ORDER BY 1`

func lookupPathRows(t *testing.T, db *sql.DB, query string) (values []string) {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			t.Fatal(err)
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return values
}

// Everything PostgreSQL records about functions, their rights, constraints and triggers.
const functionCatalogueSQL = `SELECT 'function '||p.oid::regprocedure::text||' '||md5(p.prosrc)||' '||concat_ws(',',p.proowner,p.prosecdef,p.provolatile,p.proisstrict,p.proleakproof,p.proparallel,p.prolang,p.prokind,p.procost,p.prorows,p.prorettype,p.proretset,p.proargdefaults)||' '||COALESCE(p.proacl::text,'default')
  FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname IN ('public','restricted')
 UNION ALL SELECT 'constraint '||conrelid::regclass::text||' '||conname||' '||pg_get_constraintdef(oid)||' '||convalidated FROM pg_constraint
 UNION ALL SELECT 'trigger '||pg_get_triggerdef(oid)||' '||tgenabled::text FROM pg_trigger WHERE NOT tgisinternal
 UNION ALL SELECT 'relation '||oid::regclass::text||' '||relowner||' '||COALESCE(relacl::text,'default')||' '||relrowsecurity FROM pg_class WHERE relnamespace IN ('public'::regnamespace,'restricted'::regnamespace)
 UNION ALL SELECT 'column right '||attrelid::regclass::text||'.'||attname||' '||attacl::text FROM pg_attribute WHERE attacl IS NOT NULL AND attrelid>=16384
 UNION ALL SELECT 'default right '||defaclrole||' '||defaclnamespace||' '||defaclobjtype::text||' '||defaclacl::text FROM pg_default_acl
 UNION ALL SELECT 'database right '||COALESCE(datacl::text,'default') FROM pg_database WHERE datname=current_database()
 UNION ALL SELECT 'schema right '||nspname||' '||COALESCE(nspacl::text,'default') FROM pg_namespace WHERE nspname IN ('public','restricted') ORDER BY 1`

const functionSettingsSQL = `SELECT p.proname||' '||COALESCE(p.proconfig::text,'') FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname IN ('public','restricted') ORDER BY p.oid::regprocedure::text`

func TestInstallationLookupPathsPostgres(t *testing.T) {
	owner := installBootstrapFixture(t)
	for label, query := range map[string]string{"definer": definersWithOpenLookupPathSQL, "check": checksWithOpenLookupPathSQL} {
		if open := lookupPathRows(t, owner, query); len(open) != 0 {
			t.Error("installation has functions without a complete path", label, open)
		}
	}
	if got := lookupPathRows(t, owner, lookupPathMarkerSQL); len(got) != 1 {
		t.Fatal("bootstrap did not complete the lookup path migration once", got)
	}
}

const lookupPathMarkerSQL = `SELECT migration||' '||action||' '||detail::text FROM system_data_repair_records WHERE migration='function_lookup_paths'`

func TestLookupPathMigrationChangesOnlyPathsPostgres(t *testing.T) {
	owner := installEarlierBootstrapFixture(t)
	for _, rule := range []struct {
		query string
		want  int
	}{{definersWithOpenLookupPathSQL, 7}, {checksWithOpenLookupPathSQL, 1}} {
		if open := lookupPathRows(t, owner, rule.query); len(open) != rule.want {
			t.Fatal("rule did not find the earlier paths", open, rule.want)
		}
	}
	functions := reviewedLookupPathFunctions(t)
	settings := func() map[string]string {
		found := map[string]string{}
		for _, row := range lookupPathRows(t, owner, functionSettingsSQL) {
			name, config, _ := strings.Cut(row, " ")
			found[name] = config
		}
		return found
	}
	array := func(config []string) string {
		if len(config) == 0 {
			return ""
		}
		var quoted []string
		for _, setting := range config {
			if strings.ContainsAny(setting, ", ") {
				setting = `"` + setting + `"`
			}
			quoted = append(quoted, setting)
		}
		return "{" + strings.Join(quoted, ",") + "}"
	}
	catalogue, earlier := lookupPathRows(t, owner, functionCatalogueSQL), settings()
	for name, function := range functions {
		if function.PreviousConfig != nil && earlier[name] != array(function.PreviousConfig) {
			t.Error("earlier installation has other settings than the review states", name, earlier[name])
		}
	}

	// A missing function stops the migration before anything is changed.
	tx, err := owner.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "migrations", lookupPathMigration))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`ALTER FUNCTION public.resolve_effective_row_access(text,bigint,bigint,text,boolean,boolean) RENAME TO moved`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(string(content)); err == nil || !strings.Contains(err.Error(), "resolve_effective_row_access") {
		t.Fatal("migration ignored a missing function", err)
	}
	tx.Rollback()
	if fmt.Sprint(settings()) != fmt.Sprint(earlier) {
		t.Fatal("stopped migration changed a function")
	}

	for range 2 {
		runLookupPathMigration(t, owner)
		if got := lookupPathRows(t, owner, functionCatalogueSQL); strings.Join(got, "\n") != strings.Join(catalogue, "\n") {
			for i := range got {
				if i < len(catalogue) && got[i] != catalogue[i] {
					t.Error(got[i], "was", catalogue[i])
				}
			}
			t.Fatal("migration changed more than function settings")
		}
		for name, config := range settings() {
			want := earlier[name]
			if function, ok := functions[name]; ok && function.PreviousConfig != nil {
				want = array(function.Config)
			}
			if config != want {
				t.Error("migration left other settings", name, config, want)
			}
		}
		if got := lookupPathRows(t, owner, lookupPathMarkerSQL); len(got) != 1 {
			t.Fatal("migration did not keep one completion record", got)
		}
	}
}
