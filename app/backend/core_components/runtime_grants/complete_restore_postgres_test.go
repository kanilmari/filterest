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

func TestCompleteInstallationRestoresIntoEmptyDatabasePostgres(t *testing.T) {
	owner, _ := grantDisposableDB(t)
	root := filepath.Join("..", "..", "..")
	for _, name := range []string{"schema.sql", "seed_data.sql"} {
		content, err := os.ReadFile(filepath.Join(root, "server_tools", "public_bootstrap", name))
		if err != nil {
			t.Fatal(err)
		}
		fixtureExec(t, owner, string(content))
	}
	var socket string
	var port int
	if err := owner.QueryRow(`SELECT current_setting('unix_socket_directories'),current_setting('port')::int`).Scan(&socket, &port); err != nil {
		t.Fatal(err)
	}
	source, err := filepath.Abs(filepath.Join(root, "server_tools/ctl/lib/instance_backup.sh"))
	if err != nil {
		t.Fatal(err)
	}
	connect := func(t *testing.T, name string) *sql.DB {
		t.Helper()
		db, err := sql.Open("postgres", fmt.Sprintf("host=%s port=%d user=fixture_owner dbname=%s sslmode=disable", socket, port, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	restore := func(t *testing.T, target string) (evidence, output string, err error) {
		t.Helper()
		fixtureExec(t, owner, `CREATE DATABASE `+target+` TEMPLATE template0`)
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
		{"changed account helper", "complete_helper", `ALTER FUNCTION public.app_is_administrator_account(bigint) VOLATILE`,
			`ALTER FUNCTION public.app_is_administrator_account(bigint) STABLE`, "public.app_"}, // Both account triggers depend on it; either may be read first.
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
