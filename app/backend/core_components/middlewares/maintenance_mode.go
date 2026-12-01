// maintenance_mode.go
// Middleware that intercepts all requests when maintenance mode is active.
// Bridges the system_config maintenance flag and the HTTP response chain.
// Exists to show a maintenance page instead of the application; it is the outermost layer, so the page brings
// its own content security policy and the common security headers.
package middlewares

import (
	"bytes"
	"context"
	backend "easelect/backend/core_components"
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
)

//go:embed maintenance_page.html
var maintenancePageHTML string

// maintenanceTemplate writes the site's name as text of the page's HTML. The page's script
// never contains it, so no name can become part of a script.
var maintenanceTemplate = template.Must(template.New("maintenance_page").Parse(maintenancePageHTML))

// maintenanceSiteName is the name the page shows, resolved once at startup by
// InitMaintenanceMode.
var maintenanceSiteName string

// maintenanceActive caches the env-var check so we don't hit os.Getenv on
// every single request.  It is set once at startup via InitMaintenanceMode
// and can be toggled at runtime via SetMaintenanceMode (e.g. from an admin
// endpoint in the future).
var maintenanceActive atomic.Bool

var configuredMaintenanceSiteNameReader = backend.ConfiguredSiteName

// InitMaintenanceMode reads the maintenance toggle and resolves the saved site
// identity before deployment fallbacks.
// Call this once during startup (before ListenAndServe).
func InitMaintenanceMode() {
	val := strings.ToLower(strings.TrimSpace(os.Getenv("MAINTENANCE_MODE")))
	maintenanceActive.Store(val == "true" || val == "1")

	siteName := configuredMaintenanceSiteNameReader(context.Background(), backend.Db)
	if siteName == "" {
		siteName = os.Getenv("SITE_NAME")
	}
	if siteName == "" {
		siteName = "Easelect"
	}
	maintenanceSiteName = siteName
}

// renderMaintenancePage returns the page for one response and the policy that allows
// exactly its own inline style and script.
func renderMaintenancePage() (page []byte, policy string, err error) {
	nonce := newCSPNonce()
	var rendered bytes.Buffer
	err = maintenanceTemplate.Execute(&rendered, struct{ SiteName, Nonce string }{maintenanceSiteName, nonce})
	return rendered.Bytes(), fmt.Sprintf(
		"default-src 'none'; script-src 'nonce-%[1]s'; style-src 'nonce-%[1]s'; img-src 'self'; "+
			"base-uri 'none'; form-action 'none'; frame-ancestors 'none';", nonce), err
}

// SetMaintenanceMode allows toggling maintenance mode at runtime.
func SetMaintenanceMode(active bool) {
	maintenanceActive.Store(active)
}

// IsMaintenanceMode returns whether maintenance mode is currently active.
func IsMaintenanceMode() bool {
	return maintenanceActive.Load()
}

// WithMaintenanceMode wraps the next handler.  When maintenance mode is
// active, browser page navigations receive 200 + maintenance HTML (to
// avoid red console errors), while API/XHR calls receive a proper 503
// so programmatic clients can detect the outage. Site icons remain public.
func WithMaintenanceMode(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if maintenanceActive.Load() {
			path := r.URL.Path
			// The page's icon must keep the site's identity and revalidation policy.
			if path == "/favicon.ico" || path == "/favicon4S.png" {
				next.ServeHTTP(w, r)
				return
			}
			page, policy, err := renderMaintenancePage()
			if err != nil {
				// Only the page's text is missing then; the status and the headers stay.
				log.Printf("[maintenance] page not rendered: %v", err)
			}
			setSecurityHeaders(w, r)
			w.Header().Set("Content-Security-Policy", policy)
			w.Header().Set("Cache-Control", "no-store")

			// Distinguish browser navigation from API/XHR calls:
			// - API paths (/api/) always get 503
			// - Requests with Accept: text/html (browser navigation) get 200
			// - Everything else gets 503
			isAPI := strings.HasPrefix(path, "/api/")
			acceptsHTML := strings.Contains(r.Header.Get("Accept"), "text/html")

			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Retry-After", "300")
			if isAPI || !acceptsHTML {
				w.WriteHeader(http.StatusServiceUnavailable) // 503 for APIs
			} else {
				w.WriteHeader(http.StatusOK) // 200 for browser navigation
			}
			w.Write(page)
			return
		}
		next.ServeHTTP(w, r)
	})
}
