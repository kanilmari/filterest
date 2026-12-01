// browsing_cookie_identity_test.go
// Preserves writer cookies when the reader connects through a standby socket.
// Uses the real scoped signing/encryption store with synthetic fixture secrets.
// The source identity must be captured explicitly and cannot affect a writer.
package e_sessions

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"easelect/backend/core_components/browsing_mode"
	"github.com/gorilla/sessions"
)

func TestBrowsingSourceDatabasePreservesWriterCookie(t *testing.T) {
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format("2006-01-02T15:04:05Z"))
	initSessionTestStore(t)
	t.Cleanup(func() { browsing_mode.Configure("") })
	originalName := SessionName
	written := newRequestWithSessionCookie(t, func(_ *http.Request, s *sessions.Session) { s.Values["user_id"] = 42 })
	cookies := written.Cookies()
	t.Setenv("DB_HOST", "/run/filterest-standby-pg")
	t.Setenv("DB_PORT", "15432")
	browsing_mode.Configure(browsing_mode.Mode)
	if ValidateAuthCookieEnvironment() == nil {
		t.Fatal("reader guessed missing source identity")
	}
	t.Setenv("FILTEREST_BROWSING_SOURCE_DB_HOST", "127.0.0.1")
	t.Setenv("FILTEREST_BROWSING_SOURCE_DB_PORT", "5433")
	Store = nil
	InitSessionStore()
	if SessionName != originalName {
		t.Fatal("cookie namespace changed")
	}
	request := httptest.NewRequest("GET", "https://example.com/api/user-profile", nil)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	decoded, err := Load(request)
	if err != nil || decoded.Values["user_id"] != 42 {
		t.Fatal("original writer cookie not accepted", err)
	}
	browsing_mode.Configure("")
	if ValidateAuthCookieEnvironment() == nil {
		t.Fatal("ordinary writer accepted source identity override")
	}
}

func TestBrowsingNeverRenewsAuthenticatedCookies(t *testing.T) {
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format("2006-01-02T15:04:05Z"))
	initSessionTestStore(t)
	request, session := renewalTestSession(t, "device", "fingerprint")
	request.AddCookie(&http.Cookie{Name: DeviceIDCookieName(), Value: "device"})
	request.AddCookie(&http.Cookie{Name: FingerprintCookieName(), Value: "fingerprint"})
	browsing_mode.Configure(browsing_mode.Mode)
	defer browsing_mode.Configure("")
	response := httptest.NewRecorder()
	if !RenewUsedSignIn(response, request, session) || len(response.Result().Cookies()) != 0 {
		t.Fatal("reader did not admit the original browser without renewing its sign-in")
	}
	for _, value := range []string{"", "different"} {
		request.Header.Del("Cookie")
		request.AddCookie(&http.Cookie{Name: DeviceIDCookieName(), Value: "device"})
		if value != "" {
			request.AddCookie(&http.Cookie{Name: FingerprintCookieName(), Value: value})
		}
		if RenewUsedSignIn(response, request, session) {
			t.Fatal("reader admitted a different or incomplete binding")
		}
	}
}

func TestBrowsingKeepsOriginalCookieWhenHandlerFallsBackToGuest(t *testing.T) {
	initSessionTestStore(t)
	writer := newRequestWithSessionCookie(t, func(_ *http.Request, s *sessions.Session) {
		s.Values["user_id"] = 42
	})
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().Add(5*time.Minute).UTC().Format(time.RFC3339))
	if err := browsing_mode.Configure(browsing_mode.Mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { browsing_mode.Configure("") })
	for _, cookies := range [][]*http.Cookie{writer.Cookies(), {{Name: SessionName, Value: "invalid"}}} {
		r := httptest.NewRequest("GET", "https://example.com/api/csrf-token", nil)
		for _, cookie := range cookies {
			r.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler := browsing_mode.Guard(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			session, _ := Load(req)
			session.Values = map[interface{}]interface{}{"user_id": 1}
			if err := Save(w, req, session); err != nil {
				t.Fatal(err)
			}
			w.Header().Set("Cache-Control", "public")
			// Returning with only headers exercises net/http's implicit 200.
		}), func(context.Context) error { return nil })
		handler.ServeHTTP(response, r)
		if len(response.Result().Cookies()) != 0 || response.Result().Header.Get("Cache-Control") != "no-store" {
			t.Fatal("reader replaced or cached the original session")
		}
	}
}

func TestBrowsingAllowsGuestCSRFButNeverAuthenticatedSave(t *testing.T) {
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format("2006-01-02T15:04:05Z"))
	initSessionTestStore(t)
	browsing_mode.Configure(browsing_mode.Mode)
	defer browsing_mode.Configure("")
	for _, id := range []int{1, 42} {
		handler := browsing_mode.Guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s, err := Load(r)
			if err != nil {
				t.Fatal(err)
			}
			s.Values["user_id"], s.Values["csrf_token"] = id, "synthetic-csrf"
			if id > 1 {
				s.Values["authenticated"] = true
			}
			if err := Save(w, r, s); err != nil {
				t.Fatal(err)
			}
			w.Write([]byte("read"))
		}), func(context.Context) error { return nil })
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest("GET", "https://example.com/api/csrf-token", nil))
		if id > 1 {
			if len(response.Result().Cookies()) != 0 {
				t.Fatal("authenticated cookie save escaped")
			}
			continue
		}
		if len(response.Result().Cookies()) != 1 {
			t.Fatal("new guest did not receive CSRF session")
		}
		request := httptest.NewRequest("POST", "https://example.com/api/check-table-rights", nil)
		for _, c := range response.Result().Cookies() {
			request.AddCookie(c)
		}
		s, err := Load(request)
		if err != nil || s.Values["user_id"] != 1 || s.Values["csrf_token"] != "synthetic-csrf" {
			t.Fatal("guest CSRF did not roundtrip", err)
		}
	}
}

func TestBrowsingStorageFallbackRetainsOriginalSignIn(t *testing.T) {
	initSessionTestStore(t)
	writer := newRequestWithSessionCookie(t, func(_ *http.Request, s *sessions.Session) {
		s.Values["user_id"] = 42
		s.Values["device_id"] = "bound-device"
		s.Values["fingerprint_hash"] = "bound-fingerprint"
	})
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().Add(5*time.Minute).UTC().Format(time.RFC3339))
	if err := browsing_mode.Configure(browsing_mode.Mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { browsing_mode.Configure("") })
	for _, fingerprint := range []string{"", "different"} {
		req := httptest.NewRequest(http.MethodGet, "https://example.com/storage/test", nil)
		for _, cookie := range writer.Cookies() {
			req.AddCookie(cookie)
		}
		withBindingCookies(req, "bound-device", fingerprint)
		handler := browsing_mode.Guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s, err := Load(r)
			if err != nil || RequestCarriesSessionBinding(r, s) {
				t.Fatal("expected original sign-in with a missing or wrong binding", err)
			}
			guest := AnonymizeUnboundSession(r, s)
			s.Values["user_id"] = 1
			if err := Save(w, guest, s); err != nil {
				t.Fatal(err)
			}
		}), func(context.Context) error { return nil })
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != http.StatusOK || len(w.Result().Cookies()) != 0 {
			t.Fatal("storage fallback replaced the original sign-in")
		}
	}
	browsing_mode.Configure("")
	resumed := httptest.NewRequest(http.MethodGet, "https://example.com/api/user-profile", nil)
	for _, cookie := range writer.Cookies() {
		resumed.AddCookie(cookie)
	}
	withBindingCookies(resumed, "bound-device", "bound-fingerprint")
	s, err := Load(resumed)
	if err != nil || s.Values["user_id"] != 42 || !RequestCarriesSessionBinding(resumed, s) {
		t.Fatal("writer could not reuse the original correctly-bound sign-in", err)
	}
}
