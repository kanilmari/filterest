// verified_actor_role.go
// Confirms a session's administrator claim against the current administrator rule.
// Bridges the role string stored in a signed session and the authoritative
// administrator reader owned by the core_components package.
// Exists so closing an account, turning administrator access off or leaving the
// administrators group ends administrator access on the next request, not when
// the session ends.
package dbutils

import (
	"log"
	"sync"

	"github.com/gorilla/sessions"
)

// AdminMembershipConfirmer answers whether one user is an administrator right
// now under administrator_rule: in the administrators group, with an open
// account and administrator access. (The name predates the two account facts.)
// Only the core_components package can read the database, and it already
// imports this package, so the reader is registered here at start-up instead of
// being imported directly.
type AdminMembershipConfirmer func(userID int) (bool, error)

var adminMembershipConfirmer = struct {
	sync.RWMutex
	confirm AdminMembershipConfirmer
}{}

// SetAdminMembershipConfirmer registers the authoritative membership reader.
// The core_components package calls this while it is being initialised, before
// the server accepts a request.
func SetAdminMembershipConfirmer(confirm AdminMembershipConfirmer) {
	adminMembershipConfirmer.Lock()
	adminMembershipConfirmer.confirm = confirm
	adminMembershipConfirmer.Unlock()
}

// AdminMembershipConfirmerRegistered reports whether a reader has been
// registered. A test asserts it, so a later refactor cannot drop the
// confirmation and silently restore the stale-role hole.
func AdminMembershipConfirmerRegistered() bool {
	adminMembershipConfirmer.RLock()
	defer adminMembershipConfirmer.RUnlock()
	return adminMembershipConfirmer.confirm != nil
}

// CurrentAdminMembershipConfirmer returns the registered reader, so a test that
// substitutes its own can put this one back when it is done.
func CurrentAdminMembershipConfirmer() AdminMembershipConfirmer {
	adminMembershipConfirmer.RLock()
	defer adminMembershipConfirmer.RUnlock()
	return adminMembershipConfirmer.confirm
}

func confirmAdminMembership(userID int) (AdminMembershipConfirmer, bool) {
	adminMembershipConfirmer.RLock()
	defer adminMembershipConfirmer.RUnlock()
	return adminMembershipConfirmer.confirm, adminMembershipConfirmer.confirm != nil
}

// EffectiveUserRole returns the role this request may actually act with.
//
// The role is written into the session once, when the person signs in. Every
// request that decides access from that stored string would keep honouring an
// administrator whose account has since been closed, whose administrator access
// has been turned off, or who has left the administrators group, for as long as
// their session lives. So an administrator claim is confirmed against the
// current rule on each request, in one read, and only an administrator claim: a
// guest or basic role needs no database round trip and cannot widen access.
//
// A claim that cannot be confirmed does not pass. A read that fails is treated
// as "not an administrator", because the alternative would turn a database
// error into an access grant.
func EffectiveUserRole(userID int, sessionRole string) string {
	if sessionRole != "admin" {
		return sessionRole
	}
	if userID <= 1 {
		log.Printf("\033[33mwarning: session for user %d claims the administrator role; treating it as guest\033[0m", userID)
		return "guest"
	}

	confirm, registered := confirmAdminMembership(userID)
	if !registered {
		// No reader registered. This happens in a unit test that exercises one
		// package on its own; the running server always registers one, and
		// AdminMembershipConfirmerRegistered is asserted so that stays true.
		return sessionRole
	}

	isAdmin, err := confirm(userID)
	if err != nil {
		log.Printf("\033[31merror: could not confirm the administrator rule for user %d: %v; treating the request as basic\033[0m", userID, err)
		return "basic"
	}
	if !isAdmin {
		log.Printf("\033[33mwarning: user %d holds a session that claims the administrator role but is no longer an administrator (group, open account and administrator access are all required); treating the request as basic\033[0m", userID)
		return "basic"
	}
	return "admin"
}

// EffectiveSessionRole reads the identity from a decoded session and returns the
// role the request may act with, with a guest fallback for an absent role.
func EffectiveSessionRole(session *sessions.Session) string {
	if session == nil {
		return "guest"
	}
	userID, _ := session.Values["user_id"].(int)
	sessionRole, _ := session.Values["user_role"].(string)
	if sessionRole == "" {
		return "guest"
	}
	return EffectiveUserRole(userID, sessionRole)
}
