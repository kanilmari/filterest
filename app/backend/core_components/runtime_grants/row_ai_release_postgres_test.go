// row_ai_release_postgres_test.go
// Proves bootstrap/upgrade parity and the owner-only trigger restoration contract.
package runtime_grants

import (
	"database/sql"
	"os"
	"testing"

	"easelect/backend/core_components/migrations"
)

func TestRowAIConversationFreshAndUpgradePostgres(t *testing.T) {
	for _, scenario := range []struct{ name, dir string }{
		{"fresh", "../../../server_tools/public_bootstrap"},
		{"upgrade", os.Getenv("FILTEREST_K124_DB20_BASELINE")},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			if scenario.dir == "" {
				t.Skip("requires a generated 9.13.20 bootstrap fixture")
			}
			db, _ := grantDisposableDB(t)
			loadInstallationPackage(t, db, scenario.dir)
			if scenario.name == "upgrade" {
				requireReleaseDatabaseVersion(t, db, "9.13.20")
				if err := migrations.RunMigrations(db, "../../../server_tools/migrations"); err != nil {
					t.Fatal(err)
				}
			}
			requireReleaseDatabaseVersion(t, db, "9.13.25")
			var tables int
			if err := db.QueryRow(`SELECT count(*) FROM pg_tables WHERE schemaname='public' AND tablename IN ('system_row_ai_chat_anchors','system_row_ai_conversations')`).Scan(&tables); err != nil || tables != 2 {
				t.Fatalf("row chat storage missing: tables=%d, %v", tables, err)
			}
			roles := createReleaseRoles(t, db)
			for _, problem := range releaseFunctionProblems(t, db, roles, "") {
				t.Error("privilege review:", problem)
			}
			verifyRowAITriggerRestore(t, db)
		})
	}
}

func verifyRowAITriggerRestore(t *testing.T, db *sql.DB) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`CREATE TEMP TABLE restore_reviewed_definers(policy jsonb);
       CREATE TEMP TABLE restore_original_functions(identity text,info jsonb);
       GRANT EXECUTE ON FUNCTION public.app_remove_deleted_row_comments() TO PUBLIC`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO restore_reviewed_definers VALUES($1)`, string(reviewedDefinerBodiesJSON())); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"instance_restore_acl.sql", "instance_restore_functions.sql"} {
		raw, err := os.ReadFile("../../../server_tools/ctl/lib/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(string(raw)); err != nil {
			t.Fatal(err)
		}
	}
	var exposed bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT FROM pg_proc p CROSS JOIN LATERAL aclexplode(p.proacl) a
       WHERE p.oid='public.app_remove_deleted_row_comments()'::regprocedure AND a.grantee=0)`).Scan(&exposed); err != nil || exposed {
		t.Fatalf("restore exposed the cleanup trigger as directly callable: %v %v", exposed, err)
	}
}
