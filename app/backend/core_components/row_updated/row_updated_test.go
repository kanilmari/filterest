// row_updated_test.go
// Ties the keeper's stated name, function and body to the migration that creates them.
// Reads the migration source itself, so a changed body cannot pass with an old fingerprint.
package row_updated

import (
	"crypto/md5"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func keeperMigration(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "migrations", "20261207010410_keep_row_updated_times.sql"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func keeperBody(t *testing.T) string {
	t.Helper()
	match := regexp.MustCompile(`(?s)CREATE OR REPLACE FUNCTION public\.app_touch_row_updated\(\)\s+RETURNS trigger LANGUAGE plpgsql AS \$\$(.*?)\$\$`).FindStringSubmatch(keeperMigration(t))
	if len(match) != 2 {
		t.Fatal("the migration no longer defines the keeper function")
	}
	return match[1]
}

func TestStatedKeeperMatchesItsMigration(t *testing.T) {
	if digest := fmt.Sprintf("%x", md5.Sum([]byte(keeperBody(t)))); digest != BodyMD5 {
		t.Fatalf("keeper body fingerprint is %s, stated %s: review the new body, then update BodyMD5", digest, BodyMD5)
	}
	migration := keeperMigration(t)
	for _, want := range []string{"CREATE TRIGGER " + TriggerName + " BEFORE UPDATE ON %s ", "EXECUTE FUNCTION " + Function} {
		if !strings.Contains(migration, want) {
			t.Fatalf("migration attaches the keeper differently from %q", want)
		}
	}
	if got := AttachSQL("articles"); got != "CREATE TRIGGER touch_row_updated BEFORE UPDATE ON articles FOR EACH ROW EXECUTE FUNCTION public.app_touch_row_updated()" {
		t.Fatalf("AttachSQL = %q", got)
	}
}

func TestIsKeeperDefinitionNeedsTheReviewedBodyAndName(t *testing.T) {
	body := keeperBody(t)
	definition := func(name, body string) string {
		return "CREATE OR REPLACE FUNCTION " + name + "\n RETURNS trigger\n LANGUAGE plpgsql\nAS $function$" + body + "$function$\n"
	}
	for _, testCase := range []struct {
		name       string
		definition string
		want       bool
	}{
		{"the keeper", definition(Function, body), true},
		{"a changed body", definition(Function, strings.Replace(body, "now()", "clock_timestamp()", 1)), false},
		{"another function with the same body", definition("public.other_keeper()", body), false},
		{"a cut definition", "CREATE OR REPLACE FUNCTION " + Function + "\n RETURNS trigger", false},
	} {
		if got := IsKeeperDefinition(testCase.definition); got != testCase.want {
			t.Errorf("%s: IsKeeperDefinition = %v, want %v", testCase.name, got, testCase.want)
		}
	}
}
