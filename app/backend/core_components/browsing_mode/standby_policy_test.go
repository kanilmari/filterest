// standby_policy_test.go
// Checks reader admission, browser session isolation and bounded lifetime.
// Exercises HTTP policy independently of the physical PostgreSQL proof.
// Expired, unknown and mutating requests stop before database or handler work.
package browsing_mode

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func activateFixture(t *testing.T) {
	t.Helper()
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format("2006-01-02T15:04:05Z"))
	if err := Configure(Mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { Configure("") })
}
func TestStandbyAdmissionAndCookieBoundary(t *testing.T) {
	activateFixture(t)
	for _, path := range []string{"/api/update-row", "/api/login", "/api/logout", "/api/admin/application-update/requests", "/system/ready", "/unknown"} {
		for _, method := range []string{"GET", "POST", "PATCH", "DELETE"} {
			called := false
			h := Guard(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }), func(context.Context) error { return nil })
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
			if called || w.Code != 503 || w.Header().Get("Retry-After") == "" {
				t.Fatalf("admitted %s %s", method, path)
			}
		}
	}
	for _, failure := range []bool{false, true} {
		called := false
		h := Guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "must-not-renew"})
			w.Header().Set("Cache-Control", "public,max-age=3600")
			w.Write([]byte("reader"))
		}), func(context.Context) error {
			if failure {
				return errors.New("not a standby")
			}
			return nil
		})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/get-results?dataset=example", nil))
		if called == failure || (failure && w.Code != 503) || (!failure && w.Code != 200) {
			t.Fatal("standby validation not enforced")
		}
		if len(w.Result().Cookies()) != 0 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("authenticated cookie/cache boundary failed")
		}
	}
}
func TestStandbyModeRequiresExactSourceSchema(t *testing.T) {
	activateFixture(t)
	for _, value := range []string{"true", "standby-9.13.27", "standby-9.13.9", "standby-9.13.1", "standby-", "9.13.10", "9.13.12", "standby-9.13.10 "} {
		if Configure(value) == nil {
			t.Fatalf("accepted %q", value)
		}
	}
	if Configure(Mode) != nil || !Enabled() {
		t.Fatal("mode not enabled")
	}
	if Configure("") != nil || Enabled() {
		t.Fatal("ordinary default changed")
	}
}

// The reader serves the database an update starts from, so every database version
// must be named before it ships; otherwise the next update has no backup browsing.
func TestAcceptedSchemasNameTheShippedDatabaseVersion(t *testing.T) {
	if got := strings.Join(acceptedSchemas[:], " "); got != "9.13.10 9.13.11 9.13.12 9.13.13 9.13.17 9.13.18 9.13.19 9.13.20 9.13.21 9.13.22 9.13.23 9.13.24 9.13.25 9.13.26" {
		t.Fatal("reviewed reader schemas changed", got)
	}
	if Mode != "standby-9.13.10" {
		t.Fatal("rehearsed source mode changed", Mode)
	}
	content, err := os.ReadFile("../../../VERSION_DB")
	if err != nil {
		t.Fatal(err)
	}
	shipped := strings.TrimSpace(string(content))
	if !slices.Contains(acceptedSchemas[:], shipped) || CurrentSchema != shipped {
		t.Fatalf("database version %s is not an accepted reader schema; add it to acceptedSchemas and CurrentSchema", shipped)
	}
}
func TestBrowsingNavigationUsesLocalizedEscapedHTML(t *testing.T) {
	activateFixture(t)
	for _, language := range []string{"fi", "en"} {
		h := Guard(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("login handler ran") }), func(context.Context) error { return nil }, GuardOptions{Notice: func(*http.Request) (string, string) { return language, "fixture <script>not executable</script>" }})
		r := httptest.NewRequest("GET", "https://example.invalid/login", nil)
		r.Header.Set("Accept", "text/html")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 503 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") || !strings.Contains(w.Body.String(), `lang="`+language+`"`) || strings.Contains(w.Body.String(), "<script>") {
			t.Fatal("localized HTML boundary failed")
		}
	}
}
func TestBrowsingLeaseFailsClosedAndReportsExactSchema(t *testing.T) {
	defer Configure("")
	for _, value := range []string{"", time.Now().UTC().Add(-time.Minute).Format(time.RFC3339), time.Now().UTC().Add(31 * time.Minute).Format(time.RFC3339), "2026-12-01T22:00:00+02:00"} {
		t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", value)
		if Configure(Mode) == nil || Enabled() {
			t.Fatal("invalid lease accepted")
		}
	}
	expiry := time.Now().UTC().Add(20 * time.Minute).Format("2006-01-02T15:04:05Z")
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", expiry)
	for _, mode := range []string{Mode, "standby-9.13.11", "standby-9.13.12", "standby-9.13.13", "standby-9.13.17", "standby-9.13.18", "standby-9.13.19", "standby-9.13.20", "standby-9.13.21", "standby-9.13.22", "standby-9.13.23", "standby-9.13.24", "standby-9.13.25", "standby-9.13.26"} {
		if Configure(mode) != nil || ActiveMode() != mode || Schema() != strings.TrimPrefix(mode, "standby-") || Expiry() != expiry {
			t.Fatal("schema/expiry binding mismatch")
		}
	}
	old := *configured.Load()
	old.deadline = time.Now().Add(-time.Second)
	configured.Store(&old)
	called := false
	handler := Guard(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }), func(context.Context) error { t.Fatal("expired lease accessed database"); return nil })
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest("GET", "/health", nil))
	if called || response.Code != 503 || len(response.Result().Cookies()) != 0 || response.Header().Get("X-Filterest-Browsing-Expires-At") != expiry {
		t.Fatal("expired reader admitted work")
	}
}
