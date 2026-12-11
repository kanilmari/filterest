// lookup_path_review_test.go
// Compares every reviewed function's lookup path with the migrations that set it.
// Connects the policy file, the released migrations and the fixtures built from them.
// A later migration that recreates a function without its full path fails here without PostgreSQL.
package runtime_grants

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const lookupPathMigration = "20261201001040_pin_function_lookup_paths.sql"

// These four helpers are constant SQL without a path of their own. Two are column
// defaults, whose review requires an empty setting; all run under their caller's path.
var inheritedLookupPaths = map[string]bool{
	"app_article_keys": true, "app_article_values": true,
	"app_article_opener_defaults": true, "app_article_section_defaults": true,
}

type lookupPathFunction struct {
	Name           string   `json:"name"`
	Arguments      string   `json:"arguments"`
	Config         []string `json:"config"`
	PreviousConfig []string `json:"previous_config"`
}

// reviewedLookupPathFunctions lists each reviewed definer and article helper once.
func reviewedLookupPathFunctions(t *testing.T) map[string]lookupPathFunction {
	t.Helper()
	var policy map[string]struct {
		Name      string               `json:"name"`
		Arguments string               `json:"argument_types"`
		Legacy    bool                 `json:"legacy_trigger"`
		Article   bool                 `json:"article_function"`
		Path      string               `json:"search_path"`
		Previous  string               `json:"previous_search_path"`
		Helpers   []lookupPathFunction `json:"article_helpers"`
	}
	if err := json.Unmarshal(reviewedDefinersJSON, &policy); err != nil {
		t.Fatal(err)
	}
	functions := map[string]lookupPathFunction{}
	add := func(function lookupPathFunction) {
		if known, ok := functions[function.Name]; ok && fmt.Sprint(known) != fmt.Sprint(function) {
			t.Fatal("policy lists two versions of one function", function.Name, known, function)
		}
		functions[function.Name] = function
	}
	for _, identity := range policy {
		for _, helper := range identity.Helpers {
			add(helper)
		}
	}
	for _, identity := range policy {
		if identity.Legacy {
			continue // Installed only outside the product and defined by no product migration.
		}
		if identity.Article {
			helper := functions[identity.Name]
			if len(helper.Config) != 1 || helper.Config[0] != identity.Path || len(helper.PreviousConfig) != 1 || helper.PreviousConfig[0] != identity.Previous {
				t.Fatal("article definer and its helper entry disagree", identity.Name)
			}
			continue
		}
		function := lookupPathFunction{Name: identity.Name, Arguments: identity.Arguments, Config: []string{identity.Path}}
		if identity.Previous != "" {
			function.PreviousConfig = []string{identity.Previous}
		}
		add(function)
	}
	return functions
}

var lookupPathClause = regexp.MustCompile(`(?i)\bSET\s+search_path\s*(?:=|TO)\s*([a-z_]+(?:\s*,\s*[a-z_]+)*)`)
var lookupPathStatement = regexp.MustCompile(`(?im)^ALTER FUNCTION public\.(\w+)\(([^)]*)\) SET search_path = ([a-z_, ]+);$`)

func normalizedLookupPath(path string) string {
	parts := strings.Split(path, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ", ")
}

// migratedLookupPath returns the path the migrations leave on a function, with and
// without the statements of one file. A recreated function loses earlier statements.
func migratedLookupPath(t *testing.T, name, without string) string {
	t.Helper()
	return lookupPathAfterMigrations(t, name, func(file string) (use, stop bool) { return file != without, false })
}

// lookupPathBeforeMigration returns the path the migrations ordered before one
// file leave on a function: the path a backup taken before that file carries,
// even when a later migration recreates the function.
func lookupPathBeforeMigration(t *testing.T, name, before string) string {
	t.Helper()
	return lookupPathAfterMigrations(t, name, func(file string) (use, stop bool) { return file != before, file == before })
}

func lookupPathAfterMigrations(t *testing.T, name string, include func(file string) (use, stop bool)) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "server_tools", "migrations", "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatal(err)
	}
	create := regexp.MustCompile(`(?is)\bCREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+public\.` + name + `\s*\([^;]*?\bAS\s+\$`)
	path := ""
	for _, file := range files {
		use, stop := include(filepath.Base(file))
		if stop {
			break
		}
		if !use {
			continue
		}
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		type event struct {
			at   int
			path string
		}
		var last event
		for _, at := range create.FindAllIndex(content, -1) {
			found := ""
			if clause := lookupPathClause.FindSubmatch(content[at[0]:at[1]]); clause != nil {
				found = normalizedLookupPath(string(clause[1]))
			}
			last = event{at[0] + 1, found}
		}
		for _, at := range lookupPathStatement.FindAllSubmatchIndex(content, -1) {
			if string(content[at[2]:at[3]]) == name && at[0]+1 > last.at {
				last = event{at[0] + 1, normalizedLookupPath(string(content[at[6]:at[7]]))}
			}
		}
		if last.at > 0 {
			path = last.path
		}
	}
	return path
}

func configuredLookupPath(config []string) string {
	for _, setting := range config {
		if path, ok := strings.CutPrefix(setting, "search_path="); ok {
			return path
		}
	}
	return ""
}

func TestReviewedLookupPathsMatchMigrations(t *testing.T) {
	functions := reviewedLookupPathFunctions(t)
	// 22 article functions, the row-access resolver, the administrator rule
	// (K94), the two account triggers and the row-comment cleanup trigger.
	if len(functions) != 27 {
		t.Fatal("reviewed function closure is incomplete", len(functions))
	}
	for name, function := range functions {
		path := configuredLookupPath(function.Config)
		if got := migratedLookupPath(t, name, ""); got != path {
			t.Errorf("%s: migrations leave path %q, review expects %q", name, got, path)
		}
		if inheritedLookupPaths[name] {
			if len(function.Config) != 0 || function.PreviousConfig != nil {
				t.Errorf("%s: a constant helper must have no settings", name)
			}
			continue
		}
		if !strings.HasSuffix(path, ", pg_temp") || strings.Count(path, "pg_temp") != 1 {
			t.Errorf("%s: lookup path %q does not end with the session schema", name, path)
		}
		if function.PreviousConfig == nil {
			continue
		}
		if got := lookupPathBeforeMigration(t, name, lookupPathMigration); got != configuredLookupPath(function.PreviousConfig) || got == path {
			t.Errorf("%s: previous path %q differs from the earlier migrations' %q", name, configuredLookupPath(function.PreviousConfig), got)
		}
		// Only the path may differ between the two accepted states of a backup.
		if strings.Join(settingsWithoutLookupPath(function.Config), "|") != strings.Join(settingsWithoutLookupPath(function.PreviousConfig), "|") {
			t.Errorf("%s: previous settings differ in more than the path", name)
		}
	}
}

func settingsWithoutLookupPath(config []string) (settings []string) {
	for _, setting := range config {
		if !strings.HasPrefix(setting, "search_path=") {
			settings = append(settings, setting)
		}
	}
	return settings
}

func TestLookupPathMigrationCoversReviewedFunctions(t *testing.T) {
	statements := lookupPathStatements(t)
	expected := map[string]bool{}
	for name, function := range reviewedLookupPathFunctions(t) {
		if function.PreviousConfig == nil {
			continue
		}
		expected[fmt.Sprintf("ALTER FUNCTION public.%s(%s) SET search_path = %s;", name, function.Arguments, configuredLookupPath(function.Config))] = true
	}
	if len(statements) != len(expected) {
		t.Fatal("migration and review cover different functions", len(statements), len(expected))
	}
	for _, statement := range statements {
		if !expected[statement] {
			t.Error("migration sets a path outside the review", statement)
		}
	}
	// Nothing else may hide in the file: besides comments it has only its completion record.
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "migrations", lookupPathMigration))
	if err != nil {
		t.Fatal(err)
	}
	var rest []string
	for _, line := range strings.Split(string(content), "\n") {
		if line != "" && !strings.HasPrefix(line, "--") && !expected[line] {
			rest = append(rest, strings.TrimSpace(line))
		}
	}
	const record = `INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'function_lookup_paths', 'completed', jsonb_build_object('file','` + lookupPathMigration + `')
WHERE NOT EXISTS (
SELECT 1 FROM public.system_data_repair_records WHERE migration='function_lookup_paths' AND action='completed'
);`
	if strings.Join(rest, "\n") != record {
		t.Fatal("migration contains another statement", rest)
	}
}

func lookupPathStatements(t *testing.T) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "migrations", lookupPathMigration))
	if err != nil {
		t.Fatal(err)
	}
	return lookupPathStatement.FindAllString(string(content), -1)
}

// pinnedDefinerMigrationFunction returns the newest definition with the path that
// later migrations set, so a fixture copy differs only in what its case changes.
func pinnedDefinerMigrationFunction(t *testing.T, identity definerFunctionIdentity) (definition, body string) {
	t.Helper()
	definition, body, _ = newestDefinerMigrationFunction(t, identity)
	header, rest, found := strings.Cut(definition, body)
	clauses := lookupPathClause.FindAllStringSubmatchIndex(header, -1)
	if !found || len(clauses) != 1 {
		t.Fatal("definition does not have one path clause", identity.Name)
	}
	return header[:clauses[0][2]] + migratedLookupPath(t, identity.Name, "") + header[clauses[0][3]:] + body + rest, body
}

// installLookupPathFixture runs the migration's statements for the functions a partial
// fixture has. Complete installations run the whole file in their own proof.
func installLookupPathFixture(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, statement := range lookupPathStatements(t) {
		signature := strings.TrimPrefix(strings.SplitN(statement, " SET ", 2)[0], "ALTER FUNCTION ")
		var present bool
		if err := db.QueryRow(`SELECT to_regprocedure($1) IS NOT NULL`, signature).Scan(&present); err != nil {
			t.Fatal(err)
		}
		if present {
			fixtureExec(t, db, statement)
		}
	}
}
