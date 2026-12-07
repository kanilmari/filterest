// administrator_rule_postgres_test.go
// Proves the one administrator rule on the shipped bootstrap with its real runtime grants.
// Connects the role resolver, the request actor and the dataset-visibility readers.
// Exists because a rule that reads more columns than a pool may see would quietly demote everyone.
package application_runtime

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/administrator_rule"
	"easelect/backend/core_components/administrator_rule/administratorruletest"
	"easelect/backend/core_components/dataset_visibility"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/permissions"
	"easelect/backend/pipeline/access_control"
)

// An administrator is a member of the admins group whose account is open and
// whose administrator access is on (owner decision K94). The three other
// accounts each miss exactly one part and must be treated as ordinary users on
// every path, through every pool that runs these reads in production.
func TestAdministratorRuleNeedsGroupOpenAccountAndAdminAccessPostgres(t *testing.T) {
	owner, _ := bootstrapStartupFixture(t)
	if _, err := owner.Exec(`
		INSERT INTO system_users(id,username,enabled,admin_access_allowed,main_group_id) VALUES
			(611,'k94_administrator',true,true,1),
			(612,'k94_admin_access_off',true,false,1),
			(613,'k94_closed_account',false,true,1),
			(614,'k94_access_without_group',true,true,2);
		INSERT INTO system_user_group_memberships(user_id,group_id) VALUES (611,1),(612,1),(613,1),(614,2);
		UPDATE system_db_tables SET ui_hidden = true WHERE table_name = 'palvelukatalogi'`); err != nil {
		t.Fatal(err)
	}
	runBootstrapStartup(t)

	var hiddenUID int
	if err := owner.QueryRow(`SELECT table_uid FROM system_db_tables WHERE table_name = 'palvelukatalogi'`).Scan(&hiddenUID); err != nil {
		t.Fatal(err)
	}

	accounts := []struct {
		name    string
		id      int
		isAdmin bool
	}{
		{"administrator", 611, true},
		{"admin access off", 612, false},
		{"closed account", 613, false},
		{"admin access without the group", 614, false},
	}
	// Every production caller of the visibility readers passes the main pool
	// (directly or through a read budget opened on it). The fixture wires the
	// limited pools as production does, so the role resolver above would fail
	// here if it read the account rows through the guest pool.
	pools := map[string]*sql.DB{"main": backend.Db}

	for _, account := range accounts {
		role, err := backend.ResolveUserRole(account.id)
		if err != nil {
			t.Fatalf("%s: resolve role: %v", account.name, err)
		}
		if (role == "admin") != account.isAdmin {
			t.Errorf("%s: ResolveUserRole = %q", account.name, role)
		}
		// A session that recorded the administrator role at sign-in keeps it
		// only while the account still meets the whole rule.
		if got := dbutils.EffectiveUserRole(account.id, "admin"); (got == "admin") != account.isAdmin {
			t.Errorf("%s: EffectiveUserRole(admin claim) = %q", account.name, got)
		}
		for label, pool := range pools {
			hidden, err := dataset_visibility.HiddenForUser(pool, "palvelukatalogi", account.id)
			if err != nil {
				t.Fatalf("%s via %s pool: hidden-dataset read: %v", account.name, label, err)
			}
			if hidden == account.isAdmin {
				t.Errorf("%s via %s pool: hidden dataset hidden=%v", account.name, label, hidden)
			}
			readable, err := access_control.GetTablesReadableByUser(pool, account.id)
			if err != nil {
				t.Fatalf("%s via %s pool: readable datasets: %v", account.name, label, err)
			}
			// The administrators group holds the row-read grant on every dataset
			// after startup, so only the hidden-dataset exception decides here.
			if readable[hiddenUID] != account.isAdmin {
				t.Errorf("%s via %s pool: hidden dataset in the navigation catalogue = %v", account.name, label, readable[hiddenUID])
			}
		}
	}
}

// The administrators group's ordinary grants and row rules count only for an
// account that meets the administrator rule, through every request pool, while
// rights from any other group are untouched and the names-differ protection
// still covers a closed or demoted administrator.
func TestAdministratorGroupGrantsFollowTheRulePostgres(t *testing.T) {
	owner, _ := bootstrapStartupFixture(t)
	if _, err := owner.Exec(`
		INSERT INTO system_users(id,username,enabled,admin_access_allowed,main_group_id) VALUES
			(621,'k94b_administrator',true,true,1),
			(622,'k94b_admin_access_off',true,false,1),
			(623,'k94b_closed_account',false,true,1);
		INSERT INTO system_user_groups(id,name) VALUES (9401,'k94b_readers');
		INSERT INTO system_user_group_memberships(user_id,group_id) VALUES (621,1),(622,1),(623,1),(622,9401);
		INSERT INTO restricted.users_restricted(id,login_name,password,email,login_verification_method) VALUES
			(622,'k94b_off_login','fixture','k94b-off@example.invalid','none'),
			(623,'k94b_closed_login','fixture','k94b-closed@example.invalid','none')`); err != nil {
		t.Fatal(err)
	}
	runBootstrapStartup(t)
	// After startup the administrators group holds the row-read grant on every
	// dataset; the ordinary group gets it on one dataset only.
	if _, err := owner.Exec(`
		INSERT INTO system_group_table_func_rights(user_group_id,function_id,target_schema_name,target_table_uid)
		SELECT 9401, f.id, 'public', t.table_uid FROM system_functions f, system_db_tables t
		WHERE f.url_route_endpoint='/api/get-results' AND t.table_name='riskienhallinta'`); err != nil {
		t.Fatal(err)
	}

	options := permissions.AccessControlRouteTableOptions(false)
	scope := func(dataset string) permissions.RouteTableScope {
		return permissions.RouteTableScope{TableName: dataset}
	}
	pools := map[string]*sql.DB{"main": backend.Db, "basic": backend.DbBasic, "guest": backend.DbGuest}
	for label, pool := range pools {
		for _, check := range []struct {
			name    string
			id      int
			dataset string
			want    bool
		}{
			{"administrator, group-only dataset", 621, "dokumentaatio", true},
			{"admin access off, group-only dataset", 622, "dokumentaatio", false},
			{"closed account, group-only dataset", 623, "dokumentaatio", false},
			{"admin access off, ordinary group's dataset", 622, "riskienhallinta", true},
		} {
			got, err := permissions.CheckRouteTablePermission(pool, "/api/get-results", check.id, scope(check.dataset), options)
			if err != nil {
				t.Fatalf("%s via %s pool: %v", check.name, label, err)
			}
			if got != check.want {
				t.Errorf("%s via %s pool: allowed=%v", check.name, label, got)
			}
		}
	}

	// A row rule given to the administrators group applies only to an
	// administrator under the rule.
	if _, err := owner.Exec(`
		INSERT INTO system_row_access_rules(table_uid,action_id,row_id,group_id,effect)
		SELECT t.table_uid, a.id, 1, 1, 'allow' FROM system_db_tables t, system_permission_actions a
		WHERE t.table_name='dokumentaatio' AND a.action_key='update' AND a.scope_type='row'`); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]bool{621: true, 622: false, 623: false} {
		for label, pool := range pools {
			var allowed bool
			if err := pool.QueryRow(`SELECT public.resolve_effective_row_access('dokumentaatio',1,$1,'update',false,false)`, id).Scan(&allowed); err != nil {
				t.Fatalf("row rule for %d via %s pool: %v", id, label, err)
			}
			if allowed != want {
				t.Errorf("row rule for %d via %s pool: allowed=%v", id, label, allowed)
			}
		}
	}

	// The names-differ protection is broader than the rule: a demoted or closed
	// administrator still may not make the display name equal the sign-in name.
	for id, login := range map[int]string{622: "k94b_off_login", 623: "k94b_closed_login"} {
		_, err := owner.Exec(`UPDATE system_users SET username=$2 WHERE id=$1`, id, login)
		if err == nil || !strings.Contains(err.Error(), "administrator_names_differ") {
			t.Errorf("account %d renamed to its sign-in name: %v", id, err)
		}
	}
}

// A maintenance reader is the new release reading a standby of the database it
// updates, which may predate migration 20261207009400. There the database
// helper is the earlier flag-or-group one and runs with the caller's rights, so
// the reader keeps the rule written in Go: only a member of the group with an
// open account and administrator access is an administrator, and an
// administrator's group grants still work on the basic and guest pools, which
// cannot read account rows. Group memberships count as before the migration.
func TestOlderStandbyKeepsTheRuleWrittenInGoPostgres(t *testing.T) {
	owner, _ := bootstrapStartupFixture(t)
	if _, err := owner.Exec(`
		INSERT INTO system_users(id,username,enabled,admin_access_allowed,main_group_id) VALUES
			(631,'k94s_administrator',true,true,1),
			(632,'k94s_admin_access_off',true,false,1),
			(633,'k94s_access_without_group',true,true,2);
		INSERT INTO system_user_group_memberships(user_id,group_id) VALUES (631,1),(632,1),(633,2)`); err != nil {
		t.Fatal(err)
	}
	runBootstrapStartup(t)
	snapshot, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "versioning", "schema_snapshots", "db-9.13.12.sql"))
	if err != nil {
		t.Fatal(err)
	}
	older := regexp.MustCompile(`(?s)CREATE OR REPLACE FUNCTION public\.app_is_administrator_account\(account_id bigint\)\n.*?\$fn\$;`).FindString(string(snapshot))
	if !strings.Contains(older, "SECURITY INVOKER") {
		t.Fatalf("database 9.13.12 helper not found:\n%s", older)
	}
	ctx := context.Background()
	if _, err := owner.Exec(older); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := owner.Exec(administratorruletest.Definition(t)); err != nil {
			t.Error(err)
		}
		if err := administrator_rule.MatchDatabase(ctx, backend.Db); err != nil || !administrator_rule.RuleInDatabase() {
			t.Error("the database rule was not taken back", err)
		}
	})
	if err := administrator_rule.MatchDatabase(ctx, backend.Db); err != nil {
		t.Fatal(err)
	}
	if administrator_rule.RuleInDatabase() {
		t.Fatal("the earlier helper was taken for the rule")
	}

	for id, isAdmin := range map[int]bool{631: true, 632: false, 633: false} {
		role, err := backend.ResolveUserRole(id)
		if err != nil {
			t.Fatalf("resolve role of %d: %v", id, err)
		}
		if (role == "admin") != isAdmin {
			t.Errorf("ResolveUserRole(%d) = %q", id, role)
		}
	}
	options := permissions.AccessControlRouteTableOptions(false)
	for label, pool := range map[string]*sql.DB{"main": backend.Db, "basic": backend.DbBasic, "guest": backend.DbGuest} {
		for _, id := range []int{631, 632} {
			got, err := permissions.CheckRouteTablePermission(pool, "/api/get-results", id, permissions.RouteTableScope{TableName: "dokumentaatio"}, options)
			if err != nil {
				t.Fatalf("group grant of %d via %s pool: %v", id, label, err)
			}
			if !got {
				t.Errorf("group grant of %d via %s pool refused", id, label)
			}
		}
	}
}
