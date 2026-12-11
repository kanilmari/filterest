// legacy_trigger_owner_only_postgres_test.go
// Pins owner-only execution of the two legacy privilege triggers in both reviews.
// Covers the runtime review, the portable restore and an already open installation.
// The unreviewed column variant is never accepted, whatever its rights are.
package runtime_grants

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lib/pq"
)

const (
	legacyTableTrigger  = "systemview_role_table_privileges_upd"
	legacyColumnTrigger = "systemview_role_column_privileges_upd"

	legacyTableAttachment = `CREATE TRIGGER trg_role_table_privileges INSTEAD OF INSERT OR DELETE OR UPDATE ON public.systemview_role_table_privileges FOR EACH ROW EXECUTE FUNCTION public.systemview_role_table_privileges_upd()`
)

// installLegacyPrivilegeTriggers adds the view, the reviewed table trigger and its
// attachment; the column variant has no attachment on any known installation.
func installLegacyPrivilegeTriggers(t *testing.T, db *sql.DB, column bool) {
	t.Helper()
	fixtureExec(t, db, `CREATE VIEW public.systemview_role_table_privileges AS SELECT NULL::text AS role_name,NULL::text AS table_schema,NULL::text AS table_name,NULL::text AS privilege`)
	for _, fixture := range legacyTriggerFixtures(t) {
		if fixture.name == legacyTableTrigger || column && fixture.name == legacyColumnTrigger {
			fixtureExec(t, db, fixture.definition)
			fixtureExec(t, db, "REVOKE EXECUTE ON FUNCTION public."+fixture.name+"() FROM PUBLIC")
		}
	}
	fixtureExec(t, db, legacyTableAttachment)
}

// recreateWithDefaultRights replaces the function as an import does: PostgreSQL stores no
// explicit rights for it, and the built-in default lets everyone execute it.
func recreateWithDefaultRights(t *testing.T, db *sql.DB, name string) {
	t.Helper()
	fixtureExec(t, db, "DROP FUNCTION public."+name+"() CASCADE")
	for _, fixture := range legacyTriggerFixtures(t) {
		if fixture.name == name {
			fixtureExec(t, db, fixture.definition)
		}
	}
	if name == legacyTableTrigger {
		fixtureExec(t, db, legacyTableAttachment)
	}
	var unset bool
	if err := db.QueryRow(`SELECT proacl IS NULL FROM pg_proc WHERE oid=to_regprocedure($1)`, "public."+name+"()").Scan(&unset); err != nil || !unset {
		t.Fatal("recreated function has explicit rights", name, err)
	}
}

func legacyTriggerExposure(t *testing.T, db *sql.DB, name string) int {
	t.Helper()
	var exposed int
	if err := db.QueryRow(`SELECT count(*) FROM pg_proc p CROSS JOIN LATERAL aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) a
 WHERE p.oid=to_regprocedure($1) AND a.grantee<>p.proowner`, "public."+name+"()").Scan(&exposed); err != nil {
		t.Fatal(err)
	}
	return exposed
}

func reviewedLegacyAccepted(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var accepted bool
	if err := db.QueryRow(`WITH reviewed_definer_bodies AS (SELECT key AS body_md5,value AS identity FROM jsonb_each($1::jsonb))
 SELECT COALESCE(to_regprocedure($2)::oid IN (`+reviewedDefinerFunctionsSQL+`),false)`, string(reviewedDefinerBodiesJSON()), "public."+name+"()").Scan(&accepted); err != nil {
		t.Fatal(err)
	}
	return accepted
}

// legacyFindings counts blockers of one kind on an object in the complete start-up findings.
func legacyFindings(findings []Finding, kind, object string) (roles map[string]int) {
	roles = map[string]int{}
	for _, finding := range findings {
		if finding.Finding == "blocker" && finding.Kind == kind && strings.ReplaceAll(finding.Object, `"`, "") == object {
			roles[finding.Role]++
		}
	}
	return roles
}

func TestLegacyPrivilegeTriggerReviewRequiresOwnerOnlyExecutionPostgres(t *testing.T) {
	owner, config, connect := startupGrantFixture(t)
	installLegacyPrivilegeTriggers(t, owner, true)
	fixtureExec(t, owner, `CREATE ROLE legacy_outsider NOLOGIN; CREATE ROLE legacy_auditor LOGIN`)
	view := "public.systemview_role_table_privileges"
	review := func(name string) (accepted bool, trigger, function map[string]int) {
		t.Helper()
		tx, err := owner.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		snapshot, err := LoadMutationSnapshot(context.Background(), tx, config)
		if err != nil {
			t.Fatal(err)
		}
		return reviewedLegacyAccepted(t, owner, name), legacyFindings(snapshot.Blockers, "trigger", view), legacyFindings(snapshot.Blockers, "function", "public."+name)
	}
	var auditorUnsafe bool
	auditor := func() bool {
		t.Helper()
		db := connect("legacy_auditor")
		defer db.Close()
		if err := db.QueryRow(auditorMayWriteSQL, string(reviewedDefinerBodiesJSON())).Scan(&auditorUnsafe); err != nil {
			t.Fatal(err)
		}
		return auditorUnsafe
	}
	for _, name := range []string{legacyTableTrigger, legacyColumnTrigger} {
		reviewed := name == legacyTableTrigger
		grants := []struct{ grantee, label string }{{"PUBLIC", "PUBLIC"}, {"legacy_outsider", ""}, {"legacy_auditor", ""}}
		for label, role := range config.Names {
			grants = append(grants, struct{ grantee, label string }{pq.QuoteIdentifier(role), label})
		}
		closed := func() {
			t.Helper()
			accepted, trigger, function := review(name)
			if accepted != reviewed || len(trigger) != 0 || len(function) != 0 || auditor() {
				t.Fatal("owner-only legacy trigger differs", name, accepted, trigger, function, auditorUnsafe)
			}
		}
		closed()
		for _, grant := range grants {
			for _, option := range []string{"", " WITH GRANT OPTION"} {
				if grant.grantee == "PUBLIC" && option != "" {
					continue // PostgreSQL refuses a grant option for PUBLIC.
				}
				fixtureExec(t, owner, "GRANT EXECUTE ON FUNCTION public."+name+"() TO "+grant.grantee+option)
				accepted, trigger, function := review(name)
				if accepted {
					t.Fatal("review accepted execution beyond the owner", name, grant, option)
				}
				// The attached trigger is reported once; every runtime role that can
				// execute the function is reported as well.
				if reviewed != (trigger["policy"] == 1) {
					t.Fatal("attached legacy trigger report differs", name, grant, trigger)
				}
				want := map[string]bool{}
				for label := range config.Names {
					want[label] = grant.label == "PUBLIC" || grant.label == label
				}
				for label, expected := range want {
					if (function[label] == 1) != expected {
						t.Fatal("executing role report differs", name, grant, label, function)
					}
				}
				if auditor() != (grant.label == "PUBLIC" || grant.grantee == "legacy_auditor") {
					t.Fatal("audit identity check differs", name, grant, auditorUnsafe)
				}
				fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION public."+name+"() FROM "+grant.grantee)
				closed()
			}
		}
	}
	// An imported function has no stored rights at all, which means everyone.
	for _, name := range []string{legacyTableTrigger, legacyColumnTrigger} {
		recreateWithDefaultRights(t, owner, name)
		accepted, trigger, function := review(name)
		if accepted || (name == legacyTableTrigger) != (trigger["policy"] == 1) || len(function) != len(config.Names) || !auditor() {
			t.Fatal("review accepted the default rights", name, accepted, trigger, function, auditorUnsafe)
		}
		fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION public."+name+"() FROM PUBLIC")
	}
	// No role has an explicit grant; only superusers can still execute it, which is
	// narrower than the owner alone.
	fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION public."+legacyTableTrigger+"() FROM fixture_owner")
	if accepted, trigger, function := review(legacyTableTrigger); !accepted || len(trigger) != 0 || len(function) != 0 {
		t.Fatal("empty execution rights refused", accepted, trigger, function)
	}
}

// Start-up reports an installation whose legacy trigger is executable by others.
// It neither refuses to start nor changes the function's rights: revoking stays
// an explicit operation, and the known grants are provisioned as before.
func TestStartupReportsExecutableLegacyTriggerAndContinuesPostgres(t *testing.T) {
	for _, name := range []string{legacyTableTrigger, legacyColumnTrigger} {
		t.Run(name, func(t *testing.T) {
			owner, config, _ := startupGrantFixture(t)
			installLegacyPrivilegeTriggers(t, owner, true)
			fixtureExec(t, owner, "GRANT EXECUTE ON FUNCTION public."+name+"() TO PUBLIC")
			fixtureExec(t, owner, "GRANT UPDATE ON startup_safe_content TO "+pq.QuoteIdentifier(config.Names["basic"]))
			first := startupRun(t, owner, config)
			reported := legacyFindings(first.Findings, "function", "public."+name)
			for label := range config.Names {
				if reported[label] != 1 {
					t.Fatal("start-up did not report the executing role", label, reported)
				}
			}
			if (name == legacyTableTrigger) != (legacyFindings(first.Findings, "trigger", "public.systemview_role_table_privileges")["policy"] == 1) {
				t.Fatal("start-up trigger report differs", first.Findings)
			}
			// Grants and unrelated revocations are still applied.
			hasFixturePrivilege(t, owner, config.Names["basic"], "fresh_source", "INSERT", true)
			hasFixturePrivilege(t, owner, config.Names["basic"], "startup_safe_content", "UPDATE", false)
			if first.Applied == 0 || legacyTriggerExposure(t, owner, name) != 1 {
				t.Fatal("start-up changed the function's rights or provisioned nothing", first.Applied)
			}
			if second := startupRun(t, owner, config); second.Applied != 0 {
				t.Fatal("second start-up changed ACLs", second.Applied)
			}
			fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION public."+name+"() FROM PUBLIC")
			if after := startupRun(t, owner, config); len(legacyFindings(after.Findings, "function", "public."+name)) != 0 || len(legacyFindings(after.Findings, "trigger", "public.systemview_role_table_privileges")) != 0 {
				t.Fatal("revoked execution is still reported", after.Findings)
			}
		})
	}
}

// legacyRestore runs the real backup of the fixture database and the real restore.
func legacyRestore(t *testing.T, owner *sql.DB, target string, prepare func(*sql.DB)) (evidence, output string, restored *sql.DB, err error) {
	t.Helper()
	var socket string
	var port int
	if err := owner.QueryRow(`SELECT current_setting('unix_socket_directories'),current_setting('port')::int`).Scan(&socket, &port); err != nil {
		t.Fatal(err)
	}
	source, err := filepath.Abs("../../../server_tools/ctl/lib/instance_backup.sh")
	if err != nil {
		t.Fatal(err)
	}
	fixtureExec(t, owner, `CREATE DATABASE `+target+` TEMPLATE template0`)
	restored, err = sql.Open("postgres", fmt.Sprintf("host=%s port=%d user=fixture_owner dbname=%s sslmode=disable", socket, port, target))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { restored.Close() })
	// The replacement swaps names; an idle session on the old database would stop it.
	restored.SetMaxIdleConns(0)
	if prepare != nil {
		prepare(restored)
	}
	work := t.TempDir()
	instance := filepath.Join(work, "instances", "proof")
	if err := os.MkdirAll(instance, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(instance, ".env"), []byte("DB_ADMIN_USER=fixture_owner\nDB_NAME="+target+"\nAPP_PORT=1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	script := strings.ReplaceAll(strings.Replace(populatedRestoreScript, "touch waiting-for-readiness", "touch waiting-for-readiness; return 0", 1), "populated_target", target)
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = work
	cmd.Env = append(os.Environ(), "BACKUP_SOURCE="+source, "EASELECT_RESTORE_CONFIRM=yes", "PGHOST="+socket, fmt.Sprintf("PGPORT=%d", port), "PGUSER=fixture_owner")
	combined, runErr := cmd.CombinedOutput()
	files, err := filepath.Glob(filepath.Join(instance, "backups", "restore_*.txt"))
	if err != nil || len(files) != 1 {
		t.Fatal("missing restore evidence", files, err, string(combined))
	}
	content, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(content), string(combined), restored, runErr
}

func TestRestoreKeepsLegacyPrivilegeTriggerOwnerOnlyPostgres(t *testing.T) {
	owner, _ := grantDisposableDB(t)
	for _, name := range []string{"schema.sql", "seed_data.sql"} {
		content, err := os.ReadFile(filepath.Join("../../../server_tools/public_bootstrap", name))
		if err != nil {
			t.Fatal(err)
		}
		fixtureExec(t, owner, string(content))
	}
	fixtureExec(t, owner, `CREATE ROLE legacy_outsider NOLOGIN`)
	installLegacyPrivilegeTriggers(t, owner, false)
	table := "public." + legacyTableTrigger + "()"
	installed := func(t *testing.T, target string, prepare func(*sql.DB)) *sql.DB {
		t.Helper()
		evidence, output, restored, err := legacyRestore(t, owner, target, prepare)
		if err != nil || !strings.Contains(evidence, "phase=function_security_verified") || !strings.Contains(evidence, "phase=installed") {
			t.Fatal("restore refused", evidence, err, output)
		}
		return restored
	}
	refused := func(t *testing.T, target, reason string) {
		t.Helper()
		evidence, output, restored, err := legacyRestore(t, owner, target, nil)
		if err == nil || !strings.Contains(evidence, "phase=function_security_failed") || strings.Contains(evidence, "phase=installed") {
			t.Fatal("restore accepted a refused function", evidence, output)
		}
		if !strings.Contains(output, reason) {
			t.Fatal("restore refused for another reason", output)
		}
		var relations int
		if err := restored.QueryRow(`SELECT count(*) FROM pg_class WHERE relnamespace='public'::regnamespace`).Scan(&relations); err != nil || relations != 0 {
			t.Fatal("refused restore changed the target", relations, err)
		}
	}
	for index, source := range []struct{ name, grant string }{
		{"owner only", ""}, {"everyone", "PUBLIC"}, {"one role", "legacy_outsider"},
	} {
		t.Run("empty target, source executable by "+source.name, func(t *testing.T) {
			if source.grant != "" {
				fixtureExec(t, owner, "GRANT EXECUTE ON FUNCTION "+table+" TO "+source.grant)
				defer fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION "+table+" FROM "+source.grant)
			}
			restored := installed(t, fmt.Sprintf("legacy_empty_%d", index), nil)
			if legacyTriggerExposure(t, restored, legacyTableTrigger) != 0 || !reviewedLegacyAccepted(t, restored, legacyTableTrigger) {
				t.Fatal("restored legacy trigger is executable beyond its owner")
			}
		})
	}
	t.Run("a default grant in the target does not reopen it", func(t *testing.T) {
		fixtureExec(t, owner, "ALTER DEFAULT PRIVILEGES GRANT EXECUTE ON FUNCTIONS TO legacy_outsider")
		defer fixtureExec(t, owner, "ALTER DEFAULT PRIVILEGES REVOKE EXECUTE ON FUNCTIONS FROM legacy_outsider")
		restored := installed(t, "legacy_default", func(db *sql.DB) {
			fixtureExec(t, db, "ALTER DEFAULT PRIVILEGES GRANT EXECUTE ON FUNCTIONS TO legacy_outsider")
		})
		if legacyTriggerExposure(t, restored, legacyTableTrigger) != 0 {
			t.Fatal("restored legacy trigger is executable beyond its owner")
		}
	})
	t.Run("an existing owner-only target stays owner-only", func(t *testing.T) {
		fixtureExec(t, owner, "GRANT EXECUTE ON FUNCTION "+table+" TO PUBLIC")
		defer fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION "+table+" FROM PUBLIC")
		restored := installed(t, "legacy_matched", func(db *sql.DB) { installLegacyPrivilegeTriggers(t, db, false) })
		if legacyTriggerExposure(t, restored, legacyTableTrigger) != 0 {
			t.Fatal("restore widened the target's rights")
		}
	})
	t.Run("changed body", func(t *testing.T) {
		fixtureExec(t, owner, `DO $x$ BEGIN EXECUTE replace(pg_get_functiondef('public.systemview_role_table_privileges_upd()'::regprocedure),'BEGIN','BEGIN '); END $x$`)
		defer fixtureExec(t, owner, `DO $x$ BEGIN EXECUTE replace(pg_get_functiondef('public.systemview_role_table_privileges_upd()'::regprocedure),'BEGIN ','BEGIN'); END $x$`)
		refused(t, "legacy_body", "unmatched SECURITY DEFINER function "+table)
	})
	t.Run("column variant", func(t *testing.T) {
		for _, fixture := range legacyTriggerFixtures(t) {
			if fixture.name == legacyColumnTrigger {
				fixtureExec(t, owner, fixture.definition)
			}
		}
		fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION public."+legacyColumnTrigger+"() FROM PUBLIC")
		defer fixtureExec(t, owner, "DROP FUNCTION public."+legacyColumnTrigger+"()")
		refused(t, "legacy_column", "unmatched SECURITY DEFINER function public."+legacyColumnTrigger+"()")
	})
}

// The owner-only repair runs before the review. With the repair disabled the review
// must refuse on its own, so neither layer silently depends on the other.
func TestRestoreReviewRefusesExecutableLegacyTriggerWithoutRepairPostgres(t *testing.T) {
	owner, _ := grantDisposableDB(t)
	installLegacyPrivilegeTriggers(t, owner, false)
	script, err := os.ReadFile("../../../server_tools/ctl/lib/instance_restore_functions.sql")
	if err != nil {
		t.Fatal(err)
	}
	review := func() error {
		t.Helper()
		tx, err := owner.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		for _, statement := range []string{
			`CREATE TEMP TABLE restore_original_functions(identity text PRIMARY KEY,info jsonb)`,
			`CREATE TEMP TABLE restore_reviewed_definers AS SELECT ` + pq.QuoteLiteral(string(reviewedDefinerBodiesJSON())) + `::jsonb AS policy`,
			`CREATE FUNCTION pg_temp.restore_acl(kind text,identity text,wanted jsonb,owner_name text) RETURNS void LANGUAGE sql AS ''`,
			string(script),
		} {
			if _, err := tx.Exec(statement); err != nil {
				return err
			}
		}
		return nil
	}
	if err := review(); err != nil {
		t.Fatal("review refused the owner-only legacy trigger", err)
	}
	fixtureExec(t, owner, "CREATE ROLE legacy_outsider NOLOGIN")
	for _, grantee := range []string{"PUBLIC", "legacy_outsider", "legacy_outsider WITH GRANT OPTION"} {
		fixtureExec(t, owner, "GRANT EXECUTE ON FUNCTION public."+legacyTableTrigger+"() TO "+grantee)
		if err := review(); err == nil || !strings.Contains(err.Error(), "unmatched SECURITY DEFINER function") {
			t.Fatal("review accepted execution beyond the owner", grantee, err)
		}
		fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION public."+legacyTableTrigger+"() FROM "+strings.TrimSuffix(grantee, " WITH GRANT OPTION"))
	}
	recreateWithDefaultRights(t, owner, legacyTableTrigger)
	if err := review(); err == nil || !strings.Contains(err.Error(), "unmatched SECURITY DEFINER function") {
		t.Fatal("review accepted the default rights", err)
	}
	fixtureExec(t, owner, "REVOKE EXECUTE ON FUNCTION public."+legacyTableTrigger+"() FROM PUBLIC")
	if err := review(); err != nil {
		t.Fatal("review refused the owner-only legacy trigger", err)
	}
}

// Every reviewed definer that returns a trigger must require owner-only execution in
// both reviews. A new kind of entry needs its own condition and a case above.
func TestEveryReviewedTriggerDefinerRequiresOwnerOnlyExecution(t *testing.T) {
	restore, err := os.ReadFile("../../../server_tools/ctl/lib/instance_restore_functions.sql")
	if err != nil {
		t.Fatal(err)
	}
	condition := "acl.grantee<>p.proowner OR acl.privilege_type<>'EXECUTE'"
	for name, text := range map[string]string{"legacy": reviewedLegacyDefinerSQL, "account": reviewedAccountTriggerSQL, "article": reviewedArticleFunctionSQL, "row comments": reviewedRowCommentDeleteSQL} {
		if strings.Count(text, condition) != 1 {
			t.Error("runtime review lacks owner-only execution", name)
		}
	}
	if got := strings.Count(string(restore), condition); got != 4 {
		t.Error("restore review lacks owner-only execution", got)
	}
	// The repair is the only statement that replays rights before the review.
	_, repair, found := strings.Cut(string(restore), "-- Portable dumps omit ACLs")
	repair, _, ended := strings.Cut(repair, "PERFORM pg_temp.restore_acl('FUNCTION'")
	if !found || !ended {
		t.Fatal("owner-only repair is missing from the restore")
	}
	for _, kind := range []string{"legacy_trigger", "account_trigger", "article_function", "row_comment_delete"} {
		if !strings.Contains(repair, "COALESCE((b.value->>'"+kind+"')::boolean,false)") {
			t.Error("restore does not repair owner-only execution", kind)
		}
	}
	// The list and the reader must name the same legacy definers, and no others.
	var listed map[string]definerFunctionIdentity
	if err := json.Unmarshal(reviewedDefinersJSON, &listed); err != nil {
		t.Fatal(err)
	}
	for digest, identity := range reviewedLegacyTriggers {
		if identity.definer != listed[digest].LegacyTrigger {
			t.Error("legacy definer is not listed", identity.name)
		}
	}
	for digest, identity := range listed {
		if identity.LegacyTrigger && (!reviewedLegacyTriggers[digest].definer || reviewedLegacyTriggers[digest].name != identity.Name) {
			t.Error("listed legacy definer has no review", identity.Name)
		}
	}
	for digest, identity := range reviewedDefinerBodies {
		if identity.LegacyTrigger || identity.AccountTrigger || identity.ArticleFunction || identity.RowCommentDelete {
			continue
		}
		// The administrator rule (K94) is executable by everyone on purpose: it
		// answers only true or false, so every request pool can apply the rule
		// without reading account rows itself.
		if identity.Name != "resolve_effective_row_access" && identity.Name != "app_is_administrator_account" {
			t.Error("reviewed definer outside the known kinds; decide its execution rights first", identity.Name, digest)
		}
	}
}
