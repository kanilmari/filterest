// administrator_rule_test.go
// Pins the parts of the administrator rule and the shape callers may embed.
// Bridges the rule text with the PostgreSQL proof in application_runtime.
// Exists so removing one part of the rule fails here before it reaches a database.
package administrator_rule

import (
	"strings"
	"testing"

	"easelect/backend/core_components/administrator_rule/administratorruletest"
)

func TestConditionAsksTheOneDatabaseRule(t *testing.T) {
	if got := Condition("$1"); got != "public.app_is_administrator_account($1)" {
		t.Errorf("Condition($1) = %s", got)
	}
	if got := Condition("u.id"); got != "public.app_is_administrator_account(u.id)" {
		t.Errorf("Condition(u.id) = %s", got)
	}
	if got := MembershipCounts("ug"); got != "(ug.group_id <> 1 OR public.app_is_administrator_account(ug.user_id))" {
		t.Errorf("MembershipCounts(ug) = %s", got)
	}
	for _, alias := range []string{"", "ug.id", "ug OR true", "UG", "1ug"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("MembershipCounts(%q) was accepted", alias)
				}
			}()
			MembershipCounts(alias)
		}()
	}
}

// The rule's parts live in the newest migration that defines the function;
// removing one of them must fail here before it reaches a database.
func TestDatabaseRuleRequiresGroupOpenAccountAndAdministratorAccess(t *testing.T) {
	newest := administratorruletest.Definition(t)
	for _, part := range []string{
		"SECURITY DEFINER",
		"SET search_path = pg_catalog, public, pg_temp",
		"account.id = account_id AND account.id > 1",
		"account.enabled IS TRUE",
		"account.admin_access_allowed IS TRUE",
		"membership.user_id = account.id AND membership.group_id = 1",
	} {
		if !strings.Contains(newest, part) {
			t.Errorf("the administrator rule lost %q:\n%s", part, newest)
		}
	}
}

func TestConditionRefusesAnythingButAParameterOrAColumn(t *testing.T) {
	for _, account := range []string{"", "1", "$0", "id", "u.id OR true", "$1; DROP TABLE x", "U.ID"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Condition(%q) was accepted", account)
				}
			}()
			Condition(account)
		}()
	}
}

func TestGuestIsNeverAnAdministratorAndIsNotLookedUp(t *testing.T) {
	for _, id := range []int{-1, 0, 1} {
		// A nil querier would panic if the rule were read for these ids.
		isAdministrator, err := IsAdministrator(nil, id)
		if err != nil || isAdministrator {
			t.Errorf("IsAdministrator(%d) = %v, %v", id, isAdministrator, err)
		}
	}
}

// A maintenance reader of a database older than migration 20261207009400 asks
// the rule written in Go and lets memberships count as before the migration.
func TestAnOlderDatabaseGetsTheRuleWrittenInGo(t *testing.T) {
	databaseRuleAbsent.Store(true)
	t.Cleanup(func() { databaseRuleAbsent.Store(false) })
	condition := Condition("u.id")
	for _, part := range []string{
		"administrator_membership.group_id = 1",
		"administrator_account.id = u.id",
		"administrator_account.id > 1",
		"administrator_account.enabled IS TRUE",
		"administrator_account.admin_access_allowed IS TRUE",
	} {
		if !strings.Contains(condition, part) {
			t.Errorf("the rule written in Go lost %q:\n%s", part, condition)
		}
	}
	if strings.Contains(condition, "app_is_administrator_account") {
		t.Errorf("an older database's helper was asked:\n%s", condition)
	}
	if got := MembershipCounts("ug"); got != "TRUE" {
		t.Errorf("MembershipCounts(ug) on an older database = %s", got)
	}
	if RuleInDatabase() {
		t.Error("RuleInDatabase on an older database")
	}
}
