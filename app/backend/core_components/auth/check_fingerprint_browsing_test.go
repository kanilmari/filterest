// check_fingerprint_browsing_test.go
// An older tab can finish its fingerprint POST after the switch to a reader.
// The real handler must compare existing proofs without changing any identity.
package auth

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"easelect/backend/core_components/browsing_mode"
	e_sessions "easelect/backend/core_components/sessions"
)

func TestBrowsingFingerprintOnlyAcceptsExistingBoundIdentity(t *testing.T) {
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format(time.RFC3339))
	if err := browsing_mode.Configure(browsing_mode.Mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = browsing_mode.Configure("") })
	store := prepareLoginHandlerSessionStore(t)
	for _, tc := range []struct {
		name, device, stored, cookie, submitted string
		want                                    int
	}{
		{"matches", "device", "browser", "browser", "browser", 200},
		{"missing device", "", "browser", "browser", "browser", 403},
		{"wrong device", "different", "browser", "browser", "browser", 403},
		{"missing stored fingerprint", "device", "", "browser", "browser", 403},
		{"missing fingerprint cookie", "device", "browser", "", "browser", 403},
		{"wrong fingerprint cookie", "device", "browser", "different", "browser", 403},
		{"changed browser", "device", "browser", "browser", "different", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			carrier := httptest.NewRequest(http.MethodGet, "/", nil)
			session, err := store.Get(carrier, e_sessions.SessionName)
			if err != nil {
				t.Fatal(err)
			}
			session.Values["user_id"] = 5
			session.Values["device_id"] = "device"
			if tc.stored != "" {
				session.Values["fingerprint_hash"] = HMACFingerprint(tc.stored)
			}
			saved := httptest.NewRecorder()
			if err := session.Save(carrier, saved); err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/check-fingerprint", strings.NewReader(`{"fingerprint":"`+tc.submitted+`"}`))
			for _, cookie := range saved.Result().Cookies() {
				req.AddCookie(cookie)
			}
			if tc.device != "" {
				req.AddCookie(&http.Cookie{Name: e_sessions.DeviceIDCookieName(), Value: tc.device})
			}
			if tc.cookie != "" {
				req.AddCookie(&http.Cookie{Name: e_sessions.FingerprintCookieName(), Value: HMACFingerprint(tc.cookie)})
			}
			loaded, err := e_sessions.Load(req)
			if err != nil {
				t.Fatal(err)
			}
			before := maps.Clone(loaded.Values)
			// Check the handler itself before the outer cookie filter can hide a write.
			answer := httptest.NewRecorder()
			CheckFingerprintHandler(answer, req)
			if answer.Code != tc.want || len(answer.Header().Values("Set-Cookie")) != 0 || !reflect.DeepEqual(before, loaded.Values) {
				t.Fatalf("identity changed or unexpected response: status=%d", answer.Code)
			}
			var body map[string]any
			if err := json.Unmarshal(answer.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if tc.want == 200 && body["ok"] != true || tc.want == 403 && body["auth_failure"] != true {
				t.Fatal("wrong old-client response contract")
			}
		})
	}
	called := false
	guard := browsing_mode.Guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		CheckFingerprintHandler(w, r) // Existing anonymous no-op remains readable.
	}), func(context.Context) error { return nil })
	answer := httptest.NewRecorder()
	guard.ServeHTTP(answer, httptest.NewRequest(http.MethodPost, "/api/check-fingerprint", strings.NewReader(`{}`)))
	if !called || answer.Code != 200 || len(answer.Header().Values("Set-Cookie")) != 0 {
		t.Fatal("reader guard did not admit read-only fingerprint validation")
	}
	if browsing_mode.Allowed(http.MethodPost, "/api/reset-session") || browsing_mode.Allowed(http.MethodPost, "/api/login") {
		t.Fatal("reader admitted a session mutation")
	}
}
