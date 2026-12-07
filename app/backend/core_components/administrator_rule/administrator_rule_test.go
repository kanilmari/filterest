// administrator_rule_test.go
// Pins the parts of the administrator rule and the shape callers may embed.
// Bridges the rule text with the PostgreSQL proof in application_runtime.
// Exists so removing one part of the rule fails here before it reaches a database.
package administrator_rule

import (
	"strings"
	"testing"
)

func TestConditionRequiresGroupOpenAccountAndAdministratorAccess(t *testing.T) {
	condition := Condition("$1")
	for _, part := range []string{
		"administrator_membership.group_id = 1",
		"administrator_account.id = $1",
		"administrator_account.id > 1",
		"administrator_account.enabled IS TRUE",
		"administrator_account.admin_access_allowed IS TRUE",
	} {
		if !strings.Contains(condition, part) {
			t.Errorf("the administrator rule lost %q:\n%s", part, condition)
		}
	}
	if got := Condition("u.id"); !strings.Contains(got, "administrator_account.id = u.id") {
		t.Errorf("a qualified column is not used as the account: %s", got)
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
