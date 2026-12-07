// administrator_rule.go
// Decides who is an administrator, in the one place every access path reads.
// Bridges the role resolver, request actors, dataset visibility and the account guards.
// Exists so no path keeps its own, weaker idea of an administrator (owner decision K94).
package administrator_rule

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"sync/atomic"
)

// GroupID is the administrators group. The database keeps id 1 and the name
// 'admins' together (the public bootstrap refuses any other pairing), so code
// names the group by this id rather than looking it up by name.
const GroupID = 1

// accountReference accepts what callers put where the account id goes: a
// numbered statement parameter such as $1, or a qualified column such as u.id.
var accountReference = regexp.MustCompile(`^(\$[1-9][0-9]*|[a-z_][a-z0-9_]*\.[a-z_][a-z0-9_]*)$`)

// membershipAlias accepts a plain table alias.
var membershipAlias = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)

// Condition returns a SQL truth value for "this account is an administrator":
// a member of the administrators group whose account is open (enabled) and
// whose administrator access (admin_access_allowed) is on. Missing one of the
// three means an ordinary account, on every path.
//
// The rule itself is the database function public.app_is_administrator_account
// (migration 20261207009400). It runs with its owner's rights and answers only
// true or false, so a statement on any request pool can ask it, including the
// guest and basic pools, which may not read account rows. The rule is read from
// the current rows each time the statement runs, never from a role stored when
// the person signed in. Callers embed it in the statement they already run, so
// applying the rule adds no query.
//
// account is a statement parameter or a qualified column, never a value.
// Callers build the statement when they run it, so a maintenance reader of an
// older database (see MatchDatabase) gets the rule written in Go instead.
func Condition(account string) string {
	if !accountReference.MatchString(account) {
		panic(fmt.Sprintf("administrator_rule: %q is not a statement parameter or a qualified column", account))
	}
	if databaseRuleAbsent.Load() {
		return `EXISTS (SELECT 1 FROM public.system_users AS administrator_account
		JOIN public.system_user_group_memberships AS administrator_membership
		  ON administrator_membership.user_id = administrator_account.id
		 AND administrator_membership.group_id = ` + strconv.Itoa(GroupID) + `
		WHERE administrator_account.id = ` + account + `
		  AND administrator_account.id > 1
		  AND administrator_account.enabled IS TRUE
		  AND administrator_account.admin_access_allowed IS TRUE)`
	}
	return `public.app_is_administrator_account(` + account + `)`
}

// MembershipCounts returns a SQL truth value for "this membership row may
// grant rights": a membership in any group but the administrators group always
// may; a membership in the administrators group only while its account meets
// the administrator rule. Permission reads join group rights through
// memberships and add this to the join, so turning administrator access off or
// closing the account also ends every right the administrators group grants.
//
// membership is the alias of a system_user_group_memberships row.
func MembershipCounts(membership string) string {
	if !membershipAlias.MatchString(membership) {
		panic(fmt.Sprintf("administrator_rule: %q is not a table alias", membership))
	}
	if databaseRuleAbsent.Load() {
		// An older database: memberships count as they did before migration
		// 20261207009400, because the guest and basic pools cannot read the
		// account rows the rule needs.
		return `TRUE`
	}
	return `(` + membership + `.group_id <> ` + strconv.Itoa(GroupID) + ` OR ` + Condition(membership+".user_id") + `)`
}

// Querier is the one read this package needs; *sql.DB, *sql.Tx and the
// request-scoped queriers all provide it.
type Querier interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

// databaseRuleAbsent is true only in a maintenance reader whose standby
// database predates migration 20261207009400 (see MatchDatabase).
var databaseRuleAbsent atomic.Bool

// MatchDatabase makes the rule fit the database a maintenance reader serves.
// The reader is the new release reading a standby of the database it is
// updating, which may still be older than migration 20261207009400. There
// public.app_is_administrator_account is the earlier, broader flag-or-group
// helper and runs with the caller's rights, so asking it would let an account
// with only the flag or only the group act as an administrator, and fail on
// the guest and basic pools, which cannot read account rows. On such a database
// Condition reads the account row itself, as commit A did, and MembershipCounts
// lets every membership count, as before the migration. The strict rule is the
// one that runs with its owner's rights, so that is what is checked. Called
// once at startup, before the reader serves a request.
func MatchDatabase(ctx context.Context, db *sql.DB) error {
	var strict bool
	if err := db.QueryRowContext(ctx, `SELECT COALESCE((SELECT prosecdef FROM pg_catalog.pg_proc
		WHERE oid = to_regprocedure('public.app_is_administrator_account(bigint)')), false)`).Scan(&strict); err != nil {
		return err
	}
	databaseRuleAbsent.Store(!strict)
	return nil
}

// RuleInDatabase reports whether Condition and MembershipCounts ask the
// database's own rule, for the maintenance reader's startup log.
func RuleInDatabase() bool { return !databaseRuleAbsent.Load() }

// IsAdministrator reads the rule for one account. The guest identity (id 1)
// and ids below it are never administrators, whatever their rows say; the
// database function says the same, so the answer does not depend on which ran.
func IsAdministrator(q Querier, userID int) (bool, error) {
	if userID <= 1 {
		return false, nil
	}
	var isAdministrator bool
	if err := q.QueryRow(`SELECT `+Condition("$1"), userID).Scan(&isAdministrator); err != nil {
		return false, err
	}
	return isAdministrator, nil
}
