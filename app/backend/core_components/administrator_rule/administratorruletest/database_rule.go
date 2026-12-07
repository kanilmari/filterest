// database_rule.go
// Gives disposable PostgreSQL test fixtures the database's one administrator rule, read from the newest migration.
// Bridges app/server_tools/migrations and the test clusters that build only the tables a test needs.
// Exists so a fixture runs the rule production runs instead of keeping its own copy of it.
package administratorruletest

import (
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"testing"
)

var definition = regexp.MustCompile(`(?s)CREATE OR REPLACE FUNCTION public\.app_is_administrator_account\(account_id bigint\)\n.*?\$fn\$;`)

// Definition returns the newest migration's statement that creates public.app_is_administrator_account.
func Definition(t testing.TB) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the administrator rule test helper")
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(here), "..", "..", "..", "..", "server_tools", "migrations", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	var newest string
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if found := definition.FindAllString(string(source), -1); len(found) > 0 {
			newest = found[len(found)-1]
		}
	}
	if newest == "" {
		t.Fatal("no migration defines public.app_is_administrator_account")
	}
	return newest
}

// Install creates the rule in a fixture database. The fixture's own system_users (with enabled and
// admin_access_allowed) and system_user_group_memberships are read only when the rule is called, so a
// cluster may install it before its tables exist.
func Install(t testing.TB, db *sql.DB) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("install the administrator rule: %v", err)
	}
	defer tx.Rollback()
	for _, statement := range []string{
		"SET LOCAL check_function_bodies = off",
		Definition(t),
		"GRANT EXECUTE ON FUNCTION public.app_is_administrator_account(bigint) TO PUBLIC",
	} {
		if _, err := tx.Exec(statement); err != nil {
			t.Fatalf("install the administrator rule: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("install the administrator rule: %v", err)
	}
}
