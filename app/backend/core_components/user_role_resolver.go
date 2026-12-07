// user_role_resolver.go
// Resolves the application-level role string for an authenticated user.
// Bridges the one administrator rule and the backend DB-pool router.
// Exists so login, auth bootstrap, and request middleware share one role mapping.
package backend

import (
	"fmt"

	"easelect/backend/core_components/administrator_rule"
	"easelect/backend/core_components/dbutils"
)

// The request actor decides whether a request may act as an administrator, but
// that decision lives in dbutils, which cannot read the database itself: this
// package already imports it. Register the authoritative reader while the
// program starts, so every request path confirms an administrator claim through
// the one rule below instead of trusting the role the session stored at sign-in.
func init() {
	dbutils.SetAdminMembershipConfirmer(userIsAdministrator)
}

// ResolveUserRole maps a user id to the runtime role string used by request DB routing.
func ResolveUserRole(userID int) (string, error) {
	if userID <= 1 {
		return "guest", nil
	}

	isAdmin, err := userIsAdministrator(userID)
	if err != nil {
		return "", err
	}
	if isAdmin {
		return "admin", nil
	}
	return "basic", nil
}

// userIsAdministrator applies administrator_rule: the administrators group, an
// open account and administrator access, read from the current rows.
//
// It reads through the read-only pool. The guest and basic pools may read group
// memberships but not the account rows, and a refused read here would turn
// every administrator into an ordinary user without anyone noticing. The main
// pool can read them too, but request transactions hold its connections: a
// handler that resolves a role while holding one would wait for a second
// connection from the same pool, and with a one-connection pool wait forever.
// No request transaction runs on the read-only pool. Without it (a test that
// wires only the main pool) the main pool is used.
func userIsAdministrator(userID int) (bool, error) {
	roleDB := DbReaderOnly
	if roleDB == nil {
		roleDB = Db
	}
	if roleDB == nil {
		return false, fmt.Errorf("role resolver database unavailable")
	}
	return administrator_rule.IsAdministrator(roleDB, userID)
}
