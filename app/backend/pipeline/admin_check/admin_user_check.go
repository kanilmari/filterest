// admin_user_check.go
// Pipeline stage that verifies whether the current user has admin privileges.
// Bridges the user session and admin-only route handlers.
// Exists to reject requests to admin-only routes from non-admin users.
package admin_check

import (
	"log"
	"net/http"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/session_expiry"
	e_sessions "easelect/backend/core_components/sessions"
)

// WithAdminUserCheck verifies the current session user can use admin-only routes.
// It bridges session identity, the one administrator rule that
// backend.ResolveUserRole reads (the administrators group, an open account and
// administrator access), and downstream admin handlers, seeding an admin request
// actor so the later transaction stage uses the intended role-specific pool.
//
// The flag alone used to admit the request, and a resolver that disagreed, or
// failed, was overridden to the administrator role. The gate then read the flag
// and the membership separately; both now come from the same single read that
// every other administrator decision uses, so this gate cannot drift from them.
//
// The two outcomes stay apart on purpose. An unusable session is an ended sign-in
// and goes through session_expiry.RespondSignInNoLongerValid, which takes the
// person to sign in. A readable, signed-in person without administrator access is
// an ordinary permission denial and keeps its plain refusal.
func WithAdminUserCheck(innerHandler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := e_sessions.GetOrCreateSession(w, r)
		if err != nil {
			log.Printf("\033[31m[WithAdminUserCheck] session error: %v\033[0m", err)
			session_expiry.RespondSignInNoLongerValid(w, r, nil, "admin stage could not read the session")
			return
		}

		userIDVal, ok := session.Values["user_id"]
		if !ok {
			session_expiry.RespondSignInNoLongerValid(w, r, session, "no sign-in on an administrator route")
			return
		}

		userID, ok := userIDVal.(int)
		if !ok {
			session_expiry.RespondSignInNoLongerValid(w, r, session, "the session's user identity is unreadable")
			return
		}

		// A resolver error refuses the request, because the alternative is to
		// turn a database failure into administrator access.
		actorRole, roleErr := backend.ResolveUserRole(userID)
		if roleErr != nil {
			log.Printf("\033[31m[WithAdminUserCheck] administrator rule could not be read for user %d: %v\033[0m", userID, roleErr)
			httpresponse.RespondWithError(w, http.StatusForbidden, "403 - Forbidden")
			return
		}
		if actorRole != "admin" {
			log.Printf("\033[31m[WithAdminUserCheck] user %d blocked: not an administrator (the administrators group, an open account and administrator access are all required)\033[0m", userID)
			httpresponse.RespondWithError(w, http.StatusForbidden, "403 - Forbidden (admin access not allowed)")
			return
		}

		actor := dbutils.NewRequestActorContext(userID, actorRole)
		innerHandler(w, r.WithContext(dbutils.SetRequestActorContext(r.Context(), actor)))
	}
}
