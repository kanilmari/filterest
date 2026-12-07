// complete_restore_postgres_test.go
// Restores a complete bootstrap installation into empty databases with the real tools.
// Connects every shipped SECURITY DEFINER function with the restore's definer review.
// Proves a missing owner-only ACL is repaired while any changed or unlisted code refuses.
package runtime_grants

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// completeRestoreFixture installs the bootstrap and returns the real backup and restore into
// a named database, created empty when missing, with the owner connection and a connector.
func completeRestoreFixture(t *testing.T) (restore func(*testing.T, string) (string, string, error), owner *sql.DB, connect func(*testing.T, string) *sql.DB) {
	t.Helper()
	owner = installBootstrapFixture(t)
	root := filepath.Join("..", "..", "..")
	var socket string
	var port int
	if err := owner.QueryRow(`SELECT current_setting('unix_socket_directories'),current_setting('port')::int`).Scan(&socket, &port); err != nil {
		t.Fatal(err)
	}
	source, err := filepath.Abs(filepath.Join(root, "server_tools/ctl/lib/instance_backup.sh"))
	if err != nil {
		t.Fatal(err)
	}
	connect = func(t *testing.T, name string) *sql.DB {
		t.Helper()
		db, err := sql.Open("postgres", fmt.Sprintf("host=%s port=%d user=fixture_owner dbname=%s sslmode=disable", socket, port, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	restore = func(t *testing.T, target string) (evidence, output string, err error) {
		t.Helper()
		var exists bool
		if err := owner.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname=$1)`, target).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if !exists {
			fixtureExec(t, owner, `CREATE DATABASE `+target+` TEMPLATE template0`)
		}
		work := t.TempDir()
		instance := filepath.Join(work, "instances", "proof")
		if err := os.MkdirAll(instance, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(instance, ".env"), []byte("DB_ADMIN_USER=fixture_owner\nDB_NAME="+target+"\nAPP_PORT=1\n"), 0600); err != nil {
			t.Fatal(err)
		}
		script := strings.Replace(populatedRestoreScript, "touch waiting-for-readiness", "touch waiting-for-readiness; return 0", 1)
		script = strings.ReplaceAll(script, "populated_target", target)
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
		// Keep the import's own errors; its progress and the echoed policy are long.
		var errors []string
		for _, line := range strings.Split(string(combined), "\n") {
			if strings.Contains(line, "ERROR:") || strings.HasPrefix(line, "Restore refused") {
				errors = append(errors, line)
			}
		}
		return string(content), strings.Join(errors, "\n"), runErr
	}
	return restore, owner, connect
}

func TestCompleteInstallationRestoresIntoEmptyDatabasePostgres(t *testing.T) {
	restore, owner, connect := completeRestoreFixture(t)
	// Every shipped reviewed definer must be in the fixture; otherwise this proof
	// could pass while the review of the missing one is never reached.
	var shipped int
	for _, identity := range reviewedDefinerBodies {
		var present bool
		if err := owner.QueryRow(`SELECT to_regprocedure($1) IS NOT NULL`, fmt.Sprintf("%s.%s(%s)", identity.Schema, identity.Name, identity.ArgumentTypes)).Scan(&present); err != nil || !present {
			t.Fatal("bootstrap lacks a reviewed definer", identity.Name, err)
		}
		shipped++
	}
	var definers int
	if err := owner.QueryRow(`SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE p.prosecdef AND n.nspname !~ '^pg_' AND n.nspname<>'information_schema' AND NOT EXISTS(SELECT 1 FROM pg_depend d WHERE d.classid='pg_proc'::regclass AND d.objid=p.oid AND d.deptype='e')`).Scan(&definers); err != nil || definers != shipped {
		t.Fatal("bootstrap ships a definer outside the reviewed list", definers, shipped, err)
	}

	t.Run("shipped installation", func(t *testing.T) {
		evidence, output, err := restore(t, "complete_shipped")
		if err != nil || !strings.Contains(evidence, "phase=function_security_verified") || !strings.Contains(evidence, "phase=installed") || strings.Contains(evidence, "phase=function_security_failed") {
			t.Fatal("complete restore refused", evidence, err, output)
		}
		restored := connect(t, "complete_shipped")
		var accepted, exposed int
		if err := restored.QueryRow(`WITH reviewed_definer_bodies AS (SELECT key AS body_md5,value AS identity FROM jsonb_each($1::jsonb)) SELECT count(*) FROM (`+reviewedDefinerFunctionsSQL+`) accepted`, string(reviewedDefinerBodiesJSON())).Scan(&accepted); err != nil || accepted != shipped {
			t.Fatal("restored definers do not pass the runtime review", accepted, shipped, err)
		}
		if err := restored.QueryRow(`SELECT count(*) FROM pg_proc p CROSS JOIN LATERAL aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) a
 WHERE p.prosecdef AND p.prorettype='trigger'::regtype AND p.pronamespace='public'::regnamespace AND a.grantee<>p.proowner`).Scan(&exposed); err != nil || exposed != 0 {
			t.Fatal("restored trigger definers are executable beyond their owner", exposed, err)
		}
	})
	for _, refused := range []struct{ name, database, apply, undo, function string }{
		{"changed account trigger body", "complete_body", `DO $x$ BEGIN EXECUTE replace(pg_get_functiondef('public.app_describe_account_name_setting()'::regprocedure),'BEGIN','BEGIN '); END $x$`,
			`DO $x$ BEGIN EXECUTE replace(pg_get_functiondef('public.app_describe_account_name_setting()'::regprocedure),'BEGIN ','BEGIN'); END $x$`, "public.app_describe_account_name_setting()"},
		{"changed account helper", "complete_helper", `ALTER FUNCTION public.app_requires_distinct_account_names(bigint) VOLATILE`,
			`ALTER FUNCTION public.app_requires_distinct_account_names(bigint) STABLE`, "public.app_"}, // Both account triggers depend on it; either may be read first.
		{"unreviewed account attachment", "complete_attachment", `CREATE TABLE public.complete_attachment(id bigint,username text,admin_access_allowed boolean);
 CREATE TRIGGER moved AFTER UPDATE OF username ON public.complete_attachment FOR EACH ROW EXECUTE FUNCTION public.app_enforce_administrator_names_differ()`,
			`DROP TABLE public.complete_attachment`, "public.app_enforce_administrator_names_differ()"},
		{"unlisted definer", "complete_unlisted", `CREATE FUNCTION public.complete_unlisted() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER AS 'BEGIN RETURN NEW; END'`,
			`DROP FUNCTION public.complete_unlisted()`, "public.complete_unlisted()"},
	} {
		t.Run(refused.name, func(t *testing.T) {
			fixtureExec(t, owner, refused.apply)
			defer fixtureExec(t, owner, refused.undo)
			evidence, output, err := restore(t, refused.database)
			if err == nil || !strings.Contains(evidence, "phase=function_security_failed") || strings.Contains(evidence, "phase=installed") {
				t.Fatal("restore accepted changed code", evidence, output)
			}
			if !strings.Contains(output, "unmatched SECURITY DEFINER function "+refused.function) {
				t.Fatal("restore refused for another reason", output)
			}
			var relations int
			if err := connect(t, refused.database).QueryRow(`SELECT count(*) FROM pg_class WHERE relnamespace='public'::regnamespace`).Scan(&relations); err != nil || relations != 0 {
				t.Fatal("refused restore changed the target", relations, err)
			}
		})
	}
}

// The lookup path is part of a reviewed function: whatever path a backup has, a restored
// reviewed function has the reviewed one before the restored database can be used.
func TestRestoreGivesReviewedLookupPathsPostgres(t *testing.T) {
	restore, owner, connect := completeRestoreFixture(t)
	const catalogue = `SELECT p.oid::regprocedure::text||' '||md5(p.prosrc)||' '||COALESCE(p.proconfig::text,'') FROM pg_proc p WHERE p.pronamespace='public'::regnamespace ORDER BY 1`
	const recorded = `INSERT INTO public.system_schema_migrations(filename) VALUES('` + lookupPathMigration + `') ON CONFLICT DO NOTHING`
	const unrecorded = `DELETE FROM public.system_schema_migrations WHERE filename='` + lookupPathMigration + `'`
	const ledger = `SELECT count(*)::text FROM public.system_schema_migrations WHERE filename='` + lookupPathMigration + `'`
	installed := lookupPathRows(t, owner, catalogue)
	requireReviewed := func(t *testing.T, database string) {
		t.Helper()
		restored := connect(t, database)
		if got := lookupPathRows(t, restored, catalogue); strings.Join(got, "\n") != strings.Join(installed, "\n") {
			for i := range got {
				if i < len(installed) && got[i] != installed[i] {
					t.Error("restored function differs", got[i], installed[i])
				}
			}
			t.Fatal("restored functions differ from the reviewed installation")
		}
		var accepted int
		if err := restored.QueryRow(`WITH reviewed_definer_bodies AS (SELECT key AS body_md5,value AS identity FROM jsonb_each($1::jsonb)) SELECT count(*) FROM (`+reviewedDefinerFunctionsSQL+`) accepted`, string(reviewedDefinerBodiesJSON())).Scan(&accepted); err != nil || accepted != len(reviewedDefinerBodies) {
			t.Fatal("restored definers do not pass the runtime review", accepted, err)
		}
		if got, want := lookupPathRows(t, restored, ledger), lookupPathRows(t, owner, ledger); got[0] != want[0] {
			t.Fatal("restore changed the migration ledger", got, want)
		}
		// The migration stays repeatable when the next start runs it on this state.
		runLookupPathMigration(t, restored)
		if got := lookupPathRows(t, restored, catalogue); strings.Join(got, "\n") != strings.Join(installed, "\n") {
			t.Fatal("migration after restore left another state")
		}
	}
	const resolver = `ALTER FUNCTION public.resolve_effective_row_access(text,bigint,bigint,text,boolean,boolean) `
	reset := func(t *testing.T, undo string) {
		t.Helper()
		fixtureExec(t, owner, undo)
		runLookupPathMigration(t, owner)
		fixtureExec(t, owner, recorded)
		if got := lookupPathRows(t, owner, catalogue); strings.Join(got, "\n") != strings.Join(installed, "\n") {
			t.Fatal("fixture did not return to the installed state")
		}
	}
	for _, accepted := range []struct{ name, database, ledger, apply string }{
		{"earlier backup", "paths_earlier", unrecorded, ""},
		{"earlier paths with the migration recorded", "paths_recorded", recorded, ""},
		{"one earlier helper path", "paths_helper", recorded, "app_valid_article_opener_policy"},
		{"one earlier resolver path", "paths_resolver", recorded, "resolve_effective_row_access"},
	} {
		t.Run(accepted.name, func(t *testing.T) {
			defer reset(t, "")
			if accepted.apply == "" {
				setEarlierLookupPaths(t, owner)
			} else {
				setEarlierLookupPaths(t, owner, accepted.apply)
			}
			fixtureExec(t, owner, accepted.ledger)
			evidence, output, err := restore(t, accepted.database)
			if err != nil || !strings.Contains(evidence, "phase=function_security_verified") || !strings.Contains(evidence, "phase=installed") {
				t.Fatal("restore refused an earlier path", evidence, output, err)
			}
			requireReviewed(t, accepted.database)
		})
	}

	// Restoring over an installation that already has the functions skips their review,
	// so the path itself must not depend on the backup or on either ledger.
	if evidence, output, err := restore(t, "paths_existing"); err != nil {
		t.Fatal("installation did not restore", evidence, output, err)
	}
	for _, existing := range []struct{ name, apply string }{
		{"earlier paths over an installation", ""},
		{"resolver without a path over an installation", resolver + `RESET search_path`},
		{"other paths over an installation", resolver + `SET search_path = pg_temp, public;
 ALTER FUNCTION public.app_enforce_article_bundles() SET search_path = public, pg_catalog;
 ALTER FUNCTION public.app_save_article_projection(integer,text,bigint,bigint,integer,integer[],text,bigint,bigint) SET search_path = public;
 ALTER FUNCTION public.app_valid_article_sections(jsonb) SET search_path = public`},
	} {
		t.Run(existing.name, func(t *testing.T) {
			defer reset(t, "")
			if existing.apply == "" {
				setEarlierLookupPaths(t, owner)
			}
			fixtureExec(t, owner, existing.apply)
			evidence, output, err := restore(t, "paths_existing")
			if err != nil || !strings.Contains(evidence, "phase=installed") {
				t.Fatal("restore over an installation refused", evidence, output, err)
			}
			requireReviewed(t, "paths_existing")
		})
	}
	const changedBody = `DO $x$ BEGIN EXECUTE replace(pg_get_functiondef('public.app_article_bundle_name(integer,bigint,text)'::regprocedure),'BEGIN','BEGIN '); END $x$`
	const originalBody = `DO $x$ BEGIN EXECUTE replace(pg_get_functiondef('public.app_article_bundle_name(integer,bigint,text)'::regprocedure),'BEGIN ','BEGIN'); END $x$`
	t.Run("changed body over an installation keeps its own path", func(t *testing.T) {
		defer reset(t, originalBody)
		setEarlierLookupPaths(t, owner)
		fixtureExec(t, owner, changedBody)
		if evidence, output, err := restore(t, "paths_existing"); err != nil {
			t.Fatal("restore over an installation refused", evidence, output, err)
		}
		const open = `SELECT proname||' '||array_to_string(proconfig,';') FROM pg_proc WHERE pronamespace='public'::regnamespace AND 'search_path=pg_catalog, public'=ANY(proconfig) AND proname ~ 'article|resolve_effective' ORDER BY 1`
		got := lookupPathRows(t, connect(t, "paths_existing"), open)
		if strings.Join(got, "|") != "app_article_bundle_name search_path=pg_catalog, public|app_save_article_presentations search_path=pg_catalog, public;filterest.article_bundle_mutation=on" {
			t.Fatal("restore set the path of an unreviewed body or left a reviewed one", got)
		}
	})
	for _, refused := range []struct{ name, database, apply, undo, function string }{
		{"unmatched third path", "paths_third", `ALTER FUNCTION public.app_enforce_article_bundles() SET search_path = public, pg_catalog`, "", "public.app_"},
		{"unmatched helper with another function's path", "paths_other", `ALTER FUNCTION public.app_valid_article_values(jsonb) SET search_path = pg_catalog`, "", "public.app_"},
		{"unmatched resolver without a path", "paths_unset", resolver + `RESET search_path`, "", "public.resolve_effective_row_access("},
		{"unmatched helper with another setting", "paths_setting", `ALTER FUNCTION public.app_lock_article_dataset() SET row_security = off`, `ALTER FUNCTION public.app_lock_article_dataset() RESET row_security`, "public.app_"},
		{"earlier paths and a changed helper body", "paths_body", changedBody, originalBody, "public.app_"},
	} {
		t.Run(refused.name, func(t *testing.T) {
			defer reset(t, refused.undo)
			setEarlierLookupPaths(t, owner)
			fixtureExec(t, owner, unrecorded)
			fixtureExec(t, owner, refused.apply)
			evidence, output, err := restore(t, refused.database)
			if err == nil || !strings.Contains(evidence, "phase=function_security_failed") || strings.Contains(evidence, "phase=installed") {
				t.Fatal("restore accepted an unreviewed function", evidence, output)
			}
			if !strings.Contains(output, "unmatched SECURITY DEFINER function "+refused.function) {
				t.Fatal("restore refused for another reason", output)
			}
		})
	}
}
