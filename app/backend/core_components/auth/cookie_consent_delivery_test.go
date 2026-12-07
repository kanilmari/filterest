// cookie_consent_delivery_test.go
// Verifies that the cookie banner setting reaches the SPA bootstrap and the standalone sign-in page.
// Connects the shared setting reader with both responses, including read failures.
// Keeps the banner off when the setting cannot be read, and out of the sign-in fragment.
package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"easelect/backend/core_components/cookie_consent"
)

func stubAuthModesCookieConsent(t *testing.T, settings cookie_consent.Settings, err error) {
	t.Helper()
	original := authModesCookieConsentReader
	authModesCookieConsentReader = func(context.Context, *sql.DB) (cookie_consent.Settings, error) { return settings, err }
	t.Cleanup(func() { authModesCookieConsentReader = original })
}

func TestAuthModesCarriesCookieConsentSetting(t *testing.T) {
	enabled := cookie_consent.Settings{Enabled: true, PrivacyNoticeURL: "/system_about/4-tietosuojaseloste", Texts: map[string]string{"fi": "Oma teksti."}}
	for _, tc := range []struct {
		name     string
		settings cookie_consent.Settings
		err      error
		want     string
	}{
		{"enabled", enabled, nil, `{"enabled":true,"privacy_notice_url":"/system_about/4-tietosuojaseloste","texts":{"fi":"Oma teksti."}}`},
		{"default off", cookie_consent.Settings{}, nil, `{"enabled":false}`},
		{"read failure", cookie_consent.Settings{}, errors.New("simulated read failure"), `{"enabled":false}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_ = setupAuthModesTestStore(t)
			setupAuthModesMockDB(t, authModesMockConfig{loginToBrowse: false})
			stubAuthModesCookieConsent(t, tc.settings, tc.err)
			rr := httptest.NewRecorder()
			GetAuthModesHandler(rr, httptest.NewRequest(http.MethodGet, "/api/auth-modes", nil))
			if rr.Code != http.StatusOK {
				t.Fatalf("status %d", rr.Code)
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if got := string(body["cookie_consent"]); got != tc.want {
				t.Fatalf("cookie_consent = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestStandaloneSignInPageCarriesCookieConsentSetting(t *testing.T) {
	prepareLoginHandlerSessionStore(t)
	setupLoginHandlerMockDB(t, false)
	frontendDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(frontendDir, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	// The same attribute the real template uses, so escaping is the real one.
	page := `{{if .StandalonePage}}<meta name="filterest-cookie-consent" content="{{.CookieConsentSettings}}">{{else}}fragment{{end}}`
	if err := os.WriteFile(filepath.Join(frontendDir, "templates", "login.html"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	originalDir := frontend_dir
	InitAuth(frontendDir)
	t.Cleanup(func() { frontend_dir = originalDir })

	originalReader := loginCookieConsentReader
	t.Cleanup(func() { loginCookieConsentReader = originalReader })
	reads := 0
	loginCookieConsentReader = func(context.Context, *sql.DB) (cookie_consent.Settings, error) {
		reads++
		return cookie_consent.Settings{Enabled: true, PrivacyNoticeURL: "/p?a=1&b=\"2\"", Texts: map[string]string{"en": "<b>Own</b> text"}}, nil
	}
	rr := httptest.NewRecorder()
	LoginHandler(rr, httptest.NewRequest(http.MethodGet, "https://localhost/login", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d", rr.Code)
	}
	match := regexp.MustCompile(`content="([^"]*)"`).FindStringSubmatch(rr.Body.String())
	if match == nil {
		t.Fatalf("no meta in %q", rr.Body.String())
	}
	var settings cookie_consent.Settings
	if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &settings); err != nil {
		t.Fatalf("meta content %q: %v", match[1], err)
	}
	if !settings.Enabled || settings.PrivacyNoticeURL != "/p?a=1&b=\"2\"" || settings.Texts["en"] != "<b>Own</b> text" {
		t.Fatalf("settings round trip: %+v", settings)
	}

	// A read failure sends the banner off.
	loginCookieConsentReader = func(context.Context, *sql.DB) (cookie_consent.Settings, error) {
		reads++
		return cookie_consent.Settings{}, errors.New("simulated read failure")
	}
	rr = httptest.NewRecorder()
	LoginHandler(rr, httptest.NewRequest(http.MethodGet, "https://localhost/login", nil))
	if got := rr.Body.String(); got != `<meta name="filterest-cookie-consent" content="{&#34;enabled&#34;:false}">` {
		t.Fatalf("failed read renders %q", got)
	}

	// The SPA's sign-in fragment uses the bootstrap's copy and reads nothing.
	before := reads
	rr = httptest.NewRecorder()
	LoginHandler(rr, httptest.NewRequest(http.MethodGet, "https://localhost/login?fragment=1", nil))
	if rr.Body.String() != "fragment" || reads != before {
		t.Fatalf("fragment body %q, reads %d -> %d", rr.Body.String(), before, reads)
	}
}
