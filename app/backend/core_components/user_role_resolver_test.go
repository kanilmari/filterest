// user_role_resolver_test.go
// Covers the registration that lets request actors confirm an administrator claim.
// Bridges this package's group-membership reader and the dbutils request actor.
// Exists so a later refactor cannot quietly drop the confirmation and let a
// demoted administrator keep administrator access for the life of their session.
package backend

import (
	"testing"

	"easelect/backend/core_components/dbutils"
)

func TestAdminMembershipConfirmerIsRegisteredAtStartUp(t *testing.T) {
	if !dbutils.AdminMembershipConfirmerRegistered() {
		t.Fatal("no administrator membership reader is registered; a session's stored admin role would be trusted without confirmation")
	}
}
