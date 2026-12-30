// standby_policy.go
// Defines the explicit maintenance reader and its source-schema boundary.
// Connects normal authenticated readers to a PostgreSQL-enforced standby.
// The mode is startup-only; orchestration owns traffic, replay and shutdown.
package browsing_mode

import (
	"context"
	"database/sql"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

const SourceSchema = "9.13.10"
const Mode = "standby-" + SourceSchema

const CurrentSchema = "9.13.26"

// acceptedSchemas lists every reviewed reader schema by name. A new database
// version is added here explicitly; no pattern or range admits one.
var acceptedSchemas = [...]string{SourceSchema, "9.13.11", "9.13.12", "9.13.13", "9.13.17", "9.13.18", "9.13.19", "9.13.20", "9.13.21", "9.13.22", "9.13.23", "9.13.24", "9.13.25", CurrentSchema}

type configuration struct {
	mode, schema, expires string
	deadline, wallExpiry  time.Time
}

var configured atomic.Pointer[configuration]

// Configure is called once before runtime initialization, never by HTTP.
func Configure(value string) error {
	configured.Store(nil)
	if value == "" {
		return nil
	}
	schema := ""
	for _, accepted := range acceptedSchemas {
		if value == "standby-"+accepted {
			schema = accepted
		}
	}
	if schema == "" {
		return fmt.Errorf("unsupported browsing mode")
	}
	text := os.Getenv("FILTEREST_BROWSING_EXPIRES_AT")
	expires, err := time.Parse(time.RFC3339, text)
	now := time.Now()
	if err != nil || expires.UTC().Format("2006-01-02T15:04:05Z") != text || !expires.After(now) || expires.Sub(now) > 30*time.Minute {
		return fmt.Errorf("browsing expiry must be UTC RFC3339 seconds within the next 30 minutes")
	}
	configured.Store(&configuration{value, schema, text, now.Add(expires.Sub(now)), expires})
	return nil
}
func Enabled() bool { return configured.Load() != nil }
func ActiveMode() string {
	if c := configured.Load(); c != nil {
		return c.mode
	}
	return ""
}
func Schema() string {
	if c := configured.Load(); c != nil {
		return c.schema
	}
	return ""
}
func Expiry() string {
	if c := configured.Load(); c != nil {
		return c.expires
	}
	return ""
}
func leaseValid() bool {
	c, now := configured.Load(), time.Now()
	return c != nil && now.Before(c.deadline) && now.Before(c.wallExpiry)
}

// ValidateDatabase refuses a primary or any schema other than the rehearsed source.
// The database enforces read-only recovery, including privileged SQL sessions.
func ValidateDatabase(ctx context.Context, db *sql.DB) error {
	var recovery bool
	var version string
	if err := db.QueryRowContext(ctx, `SELECT pg_is_in_recovery(), (SELECT version FROM public.system_db_version ORDER BY applied_at DESC,id DESC LIMIT 1)`).Scan(&recovery, &version); err != nil {
		return err
	}
	if !recovery || version != Schema() {
		return fmt.Errorf("browsing requires standby schema %s", Schema())
	}
	return nil
}

// Allowed admits only reviewed ordinary browsing inputs, before auth/audit/handlers.
// Several existing reads use POST for structured filters; these remain explicit.
func Allowed(method, path string) bool {
	if method == http.MethodPost {
		switch path {
		case "/api/check-fingerprint", "/api/check-table-rights", "/api/check-table-rights-multi", "/api/fetch-dynamic-children", "/api/comment-counts":
			return true
		}
		return false
	}
	if method != http.MethodGet && method != http.MethodHead {
		return false
	}
	switch path {
	case "/", "/health", "/favicon.ico", "/favicon4S.png", "/manifest.webmanifest", "/robots.txt", "/articles", "/sitemap.xml", "/rss.xml", "/rss-all.xml",
		"/api/comments", "/api/view-field-settings/article-section-defaults", "/api/admin/ui-feature-flags", "/api/asset-linking/status",
		"/config.json", "/api/user-filterbar-preference", "/api/filterbar-section-layout", "/api/view-field-sets",
		"/api/auth-modes", "/api/product-identity", "/api/csrf-token", "/api/user-profile", "/api/front-page", "/api/site-article-buttons",
		"/api/favorites", "/api/user-visual-preference", "/api/site-presentation-settings", "/api/datasets", "/api/dataset-names",
		"/api/get-results", "/api/translations", "/api/ui-languages", "/api/user-permissions", "/api/dataset_permissions",
		"/api/dataset-sort-default", "/api/foreign_keys", "/api/about", "/api/check-table-right", "/api/tree_data", "/api/get-view-data", "/api/get-lang-key-translations":
		return true
	}
	if strings.HasPrefix(path, "/api/child-tab-config/") {
		dataset := strings.TrimPrefix(path, "/api/child-tab-config/")
		return dataset != "" && dataset != "save" && !strings.Contains(dataset, "/")
	}
	for _, prefix := range []string{"/frontend/", "/components/", "/symbol-assets/", "/storage/", "/articles/", "/datasets/", "/api/dataset-columns/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

type GuardOptions struct {
	Notice   func(*http.Request) (string, string)
	Document func(*http.Request) bool
}

// Guard checks the live standby boundary and prevents authenticated cookie renewal.
// Existing signed sessions still pass the ordinary binding/revocation/expiry checks.
func Guard(next http.Handler, verify func(context.Context) error, options ...GuardOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Filterest-Browsing-Mode", ActiveMode())
		w.Header().Set("X-Filterest-Browsing-Expires-At", Expiry())
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		allowed := false
		if leaseValid() {
			if Allowed(r.Method, r.URL.Path) {
				allowed = verify(ctx) == nil
			} else if (r.Method == http.MethodGet || r.Method == http.MethodHead) && len(options) > 0 && options[0].Document != nil {
				allowed = verify(ctx) == nil && options[0].Document(r.WithContext(ctx))
			}
		}
		if !allowed || !leaseValid() {
			w.Header().Set("Retry-After", "5")
			if strings.Contains(r.Header.Get("Accept"), "text/html") && !strings.HasPrefix(r.URL.Path, "/api/") {
				language, text := "en", http.StatusText(http.StatusServiceUnavailable)
				if len(options) > 0 && options[0].Notice != nil {
					language, text = options[0].Notice(r)
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusServiceUnavailable)
				_ = browsingUnavailablePage.Execute(w, struct{ Language, Text string }{language, text})
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"maintenance_read_only","error_lang_key":"maintenance_read_only_notice","retryable":true}`))
			return
		}
		serving, end := context.WithDeadline(r.Context(), configured.Load().deadline)
		defer end()
		request, anonymous := withAnonymousCookieBoundary(r.WithContext(serving))
		filtered := &cookieReadOnlyWriter{ResponseWriter: w, anonymous: anonymous}
		next.ServeHTTP(filtered, request)
		if !filtered.committed {
			// A handler may set headers and return without writing a body.
			filtered.WriteHeader(http.StatusOK)
		}
	})
}

type cookieReadOnlyWriter struct {
	http.ResponseWriter
	anonymous *anonymousCookies
	committed bool
}

func (w *cookieReadOnlyWriter) WriteHeader(status int) {
	if w.committed {
		return
	}
	if !leaseValid() {
		status = http.StatusServiceUnavailable
		w.Header().Del("Content-Length")
		w.Header().Del("Set-Cookie")
		w.Header().Set("Retry-After", "5")
	}
	w.committed = status >= 200 || status == http.StatusSwitchingProtocols
	w.filterCookies()
	w.Header().Set("Cache-Control", "no-store")
	w.ResponseWriter.WriteHeader(status)
}
func (w *cookieReadOnlyWriter) Write(data []byte) (int, error) {
	if !leaseValid() {
		if !w.committed {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		return 0, context.DeadlineExceeded
	}
	if !w.committed {
		// Let net/http infer the content type from the first body bytes.
		w.filterCookies()
		w.Header().Set("Cache-Control", "no-store")
		w.committed = true
	}
	return w.ResponseWriter.Write(data)
}

var browsingUnavailablePage = template.Must(template.New("browsing-unavailable").Parse(`<!doctype html><html lang="{{.Language}}"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>{{.Text}}</title><body><main role="status"><p>{{.Text}}</p></main></body></html>`))
