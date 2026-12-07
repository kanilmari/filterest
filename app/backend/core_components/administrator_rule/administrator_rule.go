// administrator_rule.go
// Decides who is an administrator, in the one place every access path reads.
// Bridges the role resolver, request actors, dataset visibility and the account guards.
// Exists so no path keeps its own, weaker idea of an administrator (owner decision K94).
package administrator_rule

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
)

// GroupID is the administrators group. The database keeps id 1 and the name
// 'admins' together (the public bootstrap refuses any other pairing), so code
// names the group by this id rather than looking it up by name.
const GroupID = 1

// accountReference accepts what callers put where the account id goes: a
// numbered statement parameter such as $1, or a qualified column such as u.id.
var accountReference = regexp.MustCompile(`^(\$[1-9][0-9]*|[a-z_][a-z0-9_]*\.[a-z_][a-z0-9_]*)$`)

// Condition returns a SQL truth value for "this account is an administrator":
// a member of the administrators group whose account is open (enabled) and
// whose administrator access (admin_access_allowed) is on. Missing one of the
// three means an ordinary account, on every path.
//
// The rule is read from the current rows each time the statement runs, never
// from a role stored when the person signed in. Callers embed it in the
// statement they already run, so applying the rule adds no query.
//
// account is a statement parameter or a qualified column, never a value.
func Condition(account string) string {
	if !accountReference.MatchString(account) {
		panic(fmt.Sprintf("administrator_rule: %q is not a statement parameter or a qualified column", account))
	}
	return `EXISTS (SELECT 1 FROM public.system_users AS administrator_account
		JOIN public.system_user_group_memberships AS administrator_membership
		  ON administrator_membership.user_id = administrator_account.id
		 AND administrator_membership.group_id = ` + strconv.Itoa(GroupID) + `
		WHERE administrator_account.id = ` + account + `
		  AND administrator_account.id > 1
		  AND administrator_account.enabled IS TRUE
		  AND administrator_account.admin_access_allowed IS TRUE)`
}

// Querier is the one read this package needs; *sql.DB, *sql.Tx and the
// request-scoped queriers all provide it.
type Querier interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

var accountIsAdministratorSQL = `SELECT ` + Condition("$1")

// IsAdministrator reads the rule for one account. The guest identity (id 1)
// and ids below it are never administrators, whatever their rows say; the
// condition says the same, so the answer does not depend on which one ran.
func IsAdministrator(q Querier, userID int) (bool, error) {
	if userID <= 1 {
		return false, nil
	}
	var isAdministrator bool
	if err := q.QueryRow(accountIsAdministratorSQL, userID).Scan(&isAdministrator); err != nil {
		return false, err
	}
	return isAdministrator, nil
}
