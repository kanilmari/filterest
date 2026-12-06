// reset_session.go
// Resets or destroys the current user session. Used during logout and security events to
// invalidate the session store entry and clear session cookies.
// Exists to recover safely from stale, corrupted, or intentionally closed sessions.
package e_sessions

import (
	"easelect/backend/core_components/httpresponse"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func ResetSessionHandler(w http.ResponseWriter, r *http.Request) {

	// virheilmoitus (Go: punaisella, pienellä alkukirjaimella)

	// Basic CSRF protection: verify Origin or Referer matches our host.
	// Cannot use session-based CSRF here since the session may be corrupted.
	// The route is POST-only (see the router's method contract), and a browser
	// always sends Origin on a POST, so a request carrying neither header comes
	// from something other than a browser and proves nothing about its origin.
	// It used to pass unchecked; it is now refused unless the local development
	// exception applies.
	origin := r.Header.Get("Origin")
	referer := r.Header.Get("Referer")

	switch {
	case origin != "":
		// If Origin is present, it must match the request host.
		expectedOrigin := "https://" + r.Host
		if origin != expectedOrigin && !resetSessionAllowsCrossOriginDevRequest(r, origin) {
			log.Printf("[ResetSessionHandler] CSRF: origin mismatch: got %s, expected %s", origin, expectedOrigin)
			httpresponse.RespondWithError(w, http.StatusForbidden, "Origin mismatch")
			return
		}
	case referer != "":
		// Fallback to Referer check.
		expectedPrefix := "https://" + r.Host
		if !strings.HasPrefix(referer, expectedPrefix) && !resetSessionAllowsCrossOriginDevRequest(r, referer) {
			log.Printf("[ResetSessionHandler] CSRF: referer mismatch: %s", referer)
			httpresponse.RespondWithError(w, http.StatusForbidden, "Referer mismatch")
			return
		}
	default:
		if !resetSessionAllowsHeaderlessDevRequest(r) {
			log.Printf("[ResetSessionHandler] CSRF: neither Origin nor Referer present; refusing to clear cookies")
			httpresponse.RespondWithError(w, http.StatusForbidden, "Origin mismatch")
			return
		}
	}

	log.Println("[ResetSessionHandler] Clearing session and all auth cookies")

	// Clear only the current instance or replica pool. Sibling cookies on the
	// same hostname belong to other runtimes and must remain untouched.
	ExpireCurrentAuthCookies(w)

	// JSON-vastaus
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"success": true, "message": "Session and all auth cookies cleared"}`))
}

// resetSessionAllowsHeaderlessDevRequest reports whether a request that carries
// neither Origin nor Referer may still clear this instance's cookies. Local test
// suites and tooling are not browsers and send no such header, so they keep
// working on the same terms as the cross-origin development exception below,
// while a deployed site refuses the same request.
func resetSessionAllowsHeaderlessDevRequest(r *http.Request) bool {
	if AllowInsecureDevProxy() {
		return true
	}
	if strings.ToLower(strings.TrimSpace(os.Getenv("ENVIRONMENT_TYPE"))) != "dev" {
		return false
	}
	return isLoopbackResetSessionHost(requestHostWithoutPort(r.Host))
}

func resetSessionAllowsCrossOriginDevRequest(r *http.Request, rawOriginOrReferer string) bool {
	parsed, err := url.Parse(rawOriginOrReferer)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return false
	}

	if AllowInsecureDevProxy() && parsed.Scheme == "http" {
		return true
	}

	if strings.ToLower(strings.TrimSpace(os.Getenv("ENVIRONMENT_TYPE"))) != "dev" {
		return false
	}
	if parsed.Scheme != "http" {
		return false
	}
	if !isLoopbackResetSessionHost(parsed.Hostname()) || !isLoopbackResetSessionHost(requestHostWithoutPort(r.Host)) {
		return false
	}

	port := parsed.Port()
	if port == "" {
		return false
	}
	configuredVitePort := strings.TrimSpace(os.Getenv("VITE_DEV_PORT"))
	if configuredVitePort == "" {
		configuredVitePort = "5173"
	}
	return port == configuredVitePort
}

func requestHostWithoutPort(host string) string {
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		return parsedHost
	}
	return strings.Trim(host, "[]")
}

func isLoopbackResetSessionHost(host string) bool {
	normalized := strings.Trim(strings.ToLower(host), "[]")
	if normalized == "localhost" {
		return true
	}
	ip := net.ParseIP(normalized)
	return ip != nil && ip.IsLoopback()
}
