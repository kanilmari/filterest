// check_fingerprint_test.go
// Regression tests for the browser-identity check that runs when the application starts.
// Covers the handler between the session store, the identity HMAC and the login page that follows it.
package auth

import (
	"bytes"
	"encoding/json"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	e_sessions "easelect/backend/core_components/sessions"

	"github.com/gorilla/securecookie"
)

// A browser update changes the identity of every signed-in browser at once.
// The check must end such a sign-in cleanly: the identity is cleared before the
// answer, so the login page that follows shows its form instead of sending the
// still signed-in session back to the application, which would refuse it again.
func TestCheckFingerprintEndsASignedInSessionWhoseBrowserNoLongerMatches(t *testing.T) {
	store := prepareLoginHandlerSessionStore(t)
	setupLoginHandlerMockDB(t, false)
	setupLoginHandlerFrontend(t)

	signedIn := httptest.NewRequest(http.MethodGet, "https://localhost/", nil)
	session, err := store.Get(signedIn, e_sessions.SessionName)
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	session.Values["user_id"] = 5
	session.Values["fingerprint_hash"] = HMACFingerprint("identity-before-the-update")
	saved := httptest.NewRecorder()
	if err := session.Save(signedIn, saved); err != nil {
		t.Fatalf("session.Save: %v", err)
	}

	check := httptest.NewRequest(http.MethodPost, "https://localhost/api/check-fingerprint",
		strings.NewReader(`{"fingerprint":"identity-after-the-update"}`))
	check.Header.Set("Content-Type", "application/json")
	for _, cookie := range saved.Result().Cookies() {
		check.AddCookie(cookie)
	}
	answer := httptest.NewRecorder()
	CheckFingerprintHandler(answer, check)

	if answer.Code != http.StatusForbidden {
		t.Fatalf("check status = %d, want %d (sign-in no longer valid)", answer.Code, http.StatusForbidden)
	}
	var body struct {
		AuthFailure bool `json:"auth_failure"`
	}
	if err := json.NewDecoder(answer.Body).Decode(&body); err != nil || !body.AuthFailure {
		t.Fatalf("check answer is not an authentication failure: %+v, %v", body, err)
	}

	login := httptest.NewRequest(http.MethodGet, "https://localhost/login", nil)
	for _, cookie := range answer.Result().Cookies() {
		login.AddCookie(cookie)
	}
	page := httptest.NewRecorder()
	LoginHandler(page, login)
	if page.Code != http.StatusOK {
		t.Fatalf("login page status = %d (Location %q), want the form instead of a redirect back",
			page.Code, page.Header().Get("Location"))
	}
}

// Both historical enrollment branches must be unreachable for every guest form.
func TestCheckFingerprintGuestIsReadOnlyNoOp(t *testing.T) {
	for _, userID := range []interface{}{nil, 1, 0, -1, "5"} {
		for _, oldFingerprint := range []string{"", HMACFingerprint("old-browser")} {
			for _, body := range []string{`{"fingerprint":"new-browser"}`, `{}`} {
				store := prepareLoginHandlerSessionStore(t)
				check := httptest.NewRequest(http.MethodPost, "https://localhost/api/check-fingerprint", strings.NewReader(body))
				carrier := httptest.NewRequest(http.MethodGet, "/", nil)
				session, err := store.Get(carrier, e_sessions.SessionName)
				if err != nil {
					t.Fatal(err)
				}
				if userID != nil {
					session.Values["user_id"] = userID
				}
				if oldFingerprint != "" {
					session.Values["fingerprint_hash"] = oldFingerprint
				}
				session.Values["device_id"] = "old-guest-device"
				saved := httptest.NewRecorder()
				if err := session.Save(carrier, saved); err != nil {
					t.Fatal(err)
				}
				for _, cookie := range saved.Result().Cookies() {
					check.AddCookie(cookie)
				}
				loaded, err := e_sessions.Load(check)
				if err != nil {
					t.Fatal(err)
				}
				before := maps.Clone(loaded.Values)
				answer := httptest.NewRecorder()
				CheckFingerprintHandler(answer, check)
				if answer.Code != http.StatusOK || answer.Body.String() != `{"ok":true}` {
					t.Fatalf("guest %v: status=%d body=%s", userID, answer.Code, answer.Body.String())
				}
				if len(answer.Header().Values("Set-Cookie")) != 0 || !reflect.DeepEqual(before, loaded.Values) {
					t.Fatalf("guest %v check wrote a cookie or changed session state", userID)
				}
			}
		}
	}
}

func TestCheckFingerprintAbsentOrInvalidSessionWritesNoCookies(t *testing.T) {
	prepareLoginHandlerSessionStore(t)
	for _, cookieValue := range []string{"", "not-a-valid-session"} {
		check := httptest.NewRequest(http.MethodPost, "/api/check-fingerprint", strings.NewReader("invalid-json"))
		if cookieValue != "" {
			check.AddCookie(&http.Cookie{Name: e_sessions.SessionName, Value: cookieValue})
		}
		answer := httptest.NewRecorder()
		CheckFingerprintHandler(answer, check)
		if answer.Code != http.StatusOK || len(answer.Header().Values("Set-Cookie")) != 0 {
			t.Fatalf("anonymous check = %d, cookies=%v", answer.Code, answer.Header().Values("Set-Cookie"))
		}
	}
}

func TestCheckFingerprintSignedInEnrollmentAndMatch(t *testing.T) {
	store := prepareLoginHandlerSessionStore(t)
	for _, enrolled := range []bool{false, true} {
		carrier := httptest.NewRequest(http.MethodGet, "/", nil)
		session, err := store.Get(carrier, e_sessions.SessionName)
		if err != nil {
			t.Fatal(err)
		}
		session.Values["user_id"] = 5
		if enrolled {
			session.Values["fingerprint_hash"] = HMACFingerprint("same-browser")
		}
		saved := httptest.NewRecorder()
		if err := session.Save(carrier, saved); err != nil {
			t.Fatal(err)
		}
		check := httptest.NewRequest(http.MethodPost, "/api/check-fingerprint", strings.NewReader(`{"fingerprint":"same-browser"}`))
		for _, cookie := range saved.Result().Cookies() {
			check.AddCookie(cookie)
		}
		answer := httptest.NewRecorder()
		CheckFingerprintHandler(answer, check)
		if answer.Code != http.StatusOK {
			t.Fatalf("signed-in check = %d", answer.Code)
		}
		loaded, err := e_sessions.Load(check)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Values["user_id"] != 5 || loaded.Values["fingerprint_hash"] != HMACFingerprint("same-browser") {
			t.Fatal("signed-in enrollment or match changed")
		}
		if enrolled && len(answer.Result().Cookies()) != 0 {
			t.Fatal("matching check rewrote cookies")
		}
		if !enrolled && len(answer.Result().Cookies()) != 2 {
			t.Fatal("enrollment did not write session and fingerprint cookies")
		}
	}
}

// fingerprintCheckAnswers is the contract fingerprint_checker.test.js replays in the browser.
func fingerprintCheckAnswers(t *testing.T) map[string]struct {
	Status int
	Body   map[string]interface{}
} {
	t.Helper()
	content, err := os.ReadFile("../../../testing/shared_contracts/fingerprint_check_answers.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(content, &raw); err != nil {
		t.Fatal(err)
	}
	answers := map[string]struct {
		Status int
		Body   map[string]interface{}
	}{}
	for _, name := range []string{"identity_not_saved", "accepted"} {
		answer := answers[name]
		if err := json.Unmarshal(raw[name], &answer); err != nil {
			t.Fatal(name, err)
		}
		answers[name] = answer
	}
	return answers
}

// A session cookie that cannot be written leaves the browser identity unsaved. The answer
// must say so before any cookie is sent: a fingerprint cookie beside a session that never
// got the same value reads as another browser. The answer is a server failure and not an
// authentication failure, so the browser resets nothing (fingerprint_checker.test.js reads
// the same contract), and the sign-in is left exactly as it was: still without its browser
// binding, so the protected stages go on refusing it, and still able to get the binding
// with the same cookies once the session can be written again.
func TestCheckFingerprintReportsAnEnrollmentThatCouldNotBeSaved(t *testing.T) {
	store := prepareLoginHandlerSessionStore(t)
	answers := fingerprintCheckAnswers(t)

	carrier := httptest.NewRequest(http.MethodGet, "/", nil)
	session, err := store.Get(carrier, e_sessions.SessionName)
	if err != nil {
		t.Fatal(err)
	}
	session.Values["user_id"] = 5
	session.Values["device_id"] = "device-of-this-browser"
	saved := httptest.NewRecorder()
	if err := session.Save(carrier, saved); err != nil {
		t.Fatal(err)
	}
	// The browser's cookie jar: every answer's cookies replace the ones it holds.
	jar := map[string]*http.Cookie{e_sessions.DeviceIDCookieName(): {Name: e_sessions.DeviceIDCookieName(), Value: "device-of-this-browser"}}
	keep := func(answer *httptest.ResponseRecorder) {
		for _, cookie := range answer.Result().Cookies() {
			jar[cookie.Name] = cookie
		}
	}
	keep(saved)
	request := func(method, target, body string) *http.Request {
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		for _, cookie := range jar {
			r.AddCookie(cookie)
		}
		return r
	}
	bound := func() bool {
		r := request(http.MethodGet, "/", "")
		loaded, err := e_sessions.Load(r)
		if err != nil || loaded.Values["user_id"] != 5 {
			t.Fatalf("the sign-in changed: %v %v", loaded.Values["user_id"], err)
		}
		return e_sessions.RequestCarriesSessionBinding(r, loaded)
	}
	expect := func(answer *httptest.ResponseRecorder, name string) {
		t.Helper()
		var body map[string]interface{}
		if err := json.NewDecoder(answer.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if want := answers[name]; answer.Code != want.Status || !reflect.DeepEqual(body, want.Body) {
			t.Errorf("answer = %d %v, want %s = %d %v", answer.Code, body, name, want.Status, want.Body)
		}
	}
	setCookieLimit := func(length int) {
		for _, codec := range store.Codecs {
			codec.(*securecookie.SecureCookie).MaxLength(length)
		}
	}

	if bound() {
		t.Fatal("the fixture's sign-in is bound before its enrollment")
	}
	before := maps.Clone(jar)

	// The session can still be read, but nothing more can be written into its cookie.
	setCookieLimit(len(jar[e_sessions.SessionName].Value))
	var output bytes.Buffer
	originalOutput := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(originalOutput) })
	failing := request(http.MethodPost, "/api/check-fingerprint", `{"fingerprint":"same-browser"}`)
	answer := httptest.NewRecorder()
	CheckFingerprintHandler(answer, failing)
	log.SetOutput(originalOutput)

	expect(answer, "identity_not_saved")
	if cookies := answer.Header().Values("Set-Cookie"); len(cookies) != 0 {
		t.Errorf("a failed enrollment sent %d cookie(s)", len(cookies))
	}
	if strings.Contains(output.String(), "saved to session") || !strings.Contains(output.String(), "writing the session failed") {
		t.Errorf("a failed enrollment was not logged as one: %q", output.String())
	}
	// A later stage of the same request could write the session; it must not carry an
	// identity the browser was never given.
	if loaded, err := e_sessions.Load(failing); err != nil || loaded.Values["fingerprint_hash"] != nil {
		t.Errorf("the unsaved identity stayed in the request's session: %v", err)
	}
	keep(answer)
	if !reflect.DeepEqual(before, jar) || bound() {
		t.Error("the failed enrollment changed the browser's cookies")
	}

	// The same browser, with the same cookies, once the session can be written again.
	setCookieLimit(4096)
	answer = httptest.NewRecorder()
	CheckFingerprintHandler(answer, request(http.MethodPost, "/api/check-fingerprint", `{"fingerprint":"same-browser"}`))
	keep(answer)
	expect(answer, "accepted")
	if !bound() {
		t.Error("the retry did not bind the sign-in to its browser")
	}
}
