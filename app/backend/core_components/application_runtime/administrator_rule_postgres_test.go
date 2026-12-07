// administrator_rule_postgres_test.go
// Proves the one administrator rule on the shipped bootstrap with its real runtime grants.
// Connects the role resolver, the request actor and the dataset-visibility readers.
// Exists because a rule that reads more columns than a pool may see would quietly demote everyone.
package application_runtime

import (
	"database/sql"
	"testing"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dataset_visibility"
	"easelect/backend/core_components/dbutils"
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
