// administrator_rule_source_test.go
// Keeps "is this person an administrator?" answered in one place in the Go source.
// Bridges the rule package with every backend and tool file that names the group in SQL.
// Exists because each earlier copy of the question drifted to a weaker rule of its own.
package administrator_rule

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// adminGroupInSQL finds SQL that names the administrators group directly, by
// id (as a membership column or any alias's id) or by name, instead of going
// through Condition, IsAdministrator or GroupID. It is deliberately broad: a
// match that is not about the group can say so in the list below.
var adminGroupInSQL = regexp.MustCompile(`(?i)group_id\s*=\s*1\b|\b[a-z_][a-z0-9_]*\.id\s*=\s*1\b|name\s*=\s*'admins'`)

// Each remaining file names the group for a reason other than deciding who is
// an administrator. A new file here needs the same kind of reason.
var namesTheGroupForAnotherReason = map[string]string{
	"backend/core_components/permissions_reader.go":                             "comment describing the grants the group receives",
	"backend/core_components/auth/automation_account_provisioner.go":            "confirms the group exists before provisioning membership and reports the parts after disabling",
	"backend/core_components/auth/credentials/administrator_account_creator.go": "confirms the group exists before provisioning membership",
	"backend/core_components/router/ui_permission_default_grant_saver.go":       "grants default rights to the group",
	"server_tools/initial_admin_bootstrap/main.go":                              "reports the three facts separately to explain an incomplete account",
}

func TestOnlyTheRulePackageDecidesWhoIsAnAdministrator(t *testing.T) {
	appRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, tree := range []string{"backend", "server_tools"} {
		err := filepath.WalkDir(filepath.Join(appRoot, tree), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if entry.Name() == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if adminGroupInSQL.Match(source) {
				relative, err := filepath.Rel(appRoot, path)
				if err != nil {
					return err
				}
				found = append(found, filepath.ToSlash(relative))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(found)
	for _, file := range found {
		if _, ok := namesTheGroupForAnotherReason[file]; !ok {
			t.Errorf("%s names the administrators group in SQL; decide administrator access with administrator_rule.Condition or IsAdministrator", file)
		}
	}
	for file := range namesTheGroupForAnotherReason {
		if !contains(found, file) {
			t.Errorf("%s no longer names the administrators group; remove it from the list", file)
		}
	}
}

func contains(list []string, item string) bool {
	for _, entry := range list {
		if entry == item {
			return true
		}
	}
	return false
}
