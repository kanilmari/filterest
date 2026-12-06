// verified_actor_role_test.go
// Covers the administrator claim confirmation used by every request actor.
// Bridges a stored session role and the registered membership reader.
// Exists so a demoted administrator cannot keep administrator access by
// holding on to the session they signed in with.
package dbutils

import (
	"errors"
	"testing"

	"github.com/gorilla/sessions"
)

// withConfirmer registers a membership reader for one test and restores the
// previous one afterwards, so tests cannot leak state into each other.
func withConfirmer(t *testing.T, confirm AdminMembershipConfirmer) {
	t.Helper()
	adminMembershipConfirmer.RLock()
	previous := adminMembershipConfirmer.confirm
	adminMembershipConfirmer.RUnlock()
	SetAdminMembershipConfirmer(confirm)
	t.Cleanup(func() { SetAdminMembershipConfirmer(previous) })
}

func TestEffectiveUserRoleRejectsDemotedAdministrator(t *testing.T) {
	calls := 0
	withConfirmer(t, func(userID int) (bool, error) {
		calls++
		if userID != 7 {
			t.Fatalf("confirmation asked about user %d, expected 7", userID)
		}
		return false, nil
	})

	if role := EffectiveUserRole(7, "admin"); role != "basic" {
		t.Fatalf("a session claiming admin for a non-member resolved to %q, expected basic", role)
	}
	if calls != 1 {
		t.Fatalf("membership was read %d times, expected once", calls)
	}
}

func TestEffectiveUserRoleKeepsConfirmedAdministrator(t *testing.T) {
	withConfirmer(t, func(int) (bool, error) { return true, nil })

	if role := EffectiveUserRole(7, "admin"); role != "admin" {
		t.Fatalf("a confirmed administrator resolved to %q, expected admin", role)
	}
}

func TestEffectiveUserRoleFailsClosedOnReadError(t *testing.T) {
	withConfirmer(t, func(int) (bool, error) { return false, errors.New("database unavailable") })

	if role := EffectiveUserRole(7, "admin"); role != "basic" {
		t.Fatalf("an unreadable membership resolved to %q, expected basic", role)
	}
}

func TestEffectiveUserRoleLeavesOtherRolesAlone(t *testing.T) {
	withConfirmer(t, func(int) (bool, error) {
		t.Fatal("membership must not be read for a non-administrator claim")
		return false, nil
	})

	for _, role := range []string{"", "guest", "basic"} {
		if got := EffectiveUserRole(7, role); got != role {
			t.Fatalf("role %q resolved to %q, expected it unchanged", role, got)
		}
	}
}

func TestEffectiveUserRoleRefusesAdministratorClaimForGuestIdentity(t *testing.T) {
	withConfirmer(t, func(int) (bool, error) {
		t.Fatal("membership must not be read for the guest identity")
		return false, nil
	})

	if role := EffectiveUserRole(1, "admin"); role != "guest" {
		t.Fatalf("the guest identity claiming admin resolved to %q, expected guest", role)
	}
}

func TestEffectiveUserRoleKeepsSessionRoleWithoutARegisteredReader(t *testing.T) {
	withConfirmer(t, nil)

	if role := EffectiveUserRole(7, "admin"); role != "admin" {
		t.Fatalf("with no reader registered the role resolved to %q, expected the stored admin role", role)
	}
	if AdminMembershipConfirmerRegistered() {
		t.Fatal("no reader is registered, yet the registration check says otherwise")
	}
}

func TestEffectiveSessionRoleReadsIdentityFromTheSession(t *testing.T) {
	withConfirmer(t, func(userID int) (bool, error) { return userID == 9, nil })

	member := sessions.NewSession(nil, "test")
	member.Values["user_id"], member.Values["user_role"] = 9, "admin"
	if role := EffectiveSessionRole(member); role != "admin" {
		t.Fatalf("a confirmed administrator session resolved to %q, expected admin", role)
	}

	demoted := sessions.NewSession(nil, "test")
	demoted.Values["user_id"], demoted.Values["user_role"] = 11, "admin"
	if role := EffectiveSessionRole(demoted); role != "basic" {
		t.Fatalf("a demoted administrator session resolved to %q, expected basic", role)
	}

	anonymous := sessions.NewSession(nil, "test")
	if role := EffectiveSessionRole(anonymous); role != "guest" {
		t.Fatalf("a session without a role resolved to %q, expected guest", role)
	}
	if role := EffectiveSessionRole(nil); role != "guest" {
		t.Fatalf("an absent session resolved to %q, expected guest", role)
	}
}

func TestRequestActorContextConfirmsTheAdministratorClaim(t *testing.T) {
	withConfirmer(t, func(int) (bool, error) { return false, nil })

	actor := NewRequestActorContext(7, EffectiveUserRole(7, "admin"))
	if actor.UserRole != "basic" || actor.IsAdmin {
		t.Fatalf("actor resolved to role %q with IsAdmin=%v, expected basic and false", actor.UserRole, actor.IsAdmin)
	}
}
