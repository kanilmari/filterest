// sessions_test.go
// Regression tests for session-store initialization, session recovery, and session-reset behavior.
// Covers the public helpers between Gorilla sessions, HTTP requests, and auth-cookie lifecycle so future refactors keep the session contract stable without requiring a database.
package e_sessions

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/sessions"
)

const (
	testSessionKey       = "12345678901234567890123456789012"
	testSessionSecretKey = "abcdefghijklmnopqrstuvwxyz123456"
)

func resetSessionTestGlobals() {
	Store = nil
	SessionName = "session"
	currentAuthCookieConfig = legacyAuthCookieConfig()
	_ = SetHTTPListenPort("")
}

func initSessionTestStore(t *testing.T) {
	t.Helper()
	resetSessionTestGlobals()
	t.Setenv("SESSION_KEY", testSessionKey)
	t.Setenv("SESSION_SECRET_KEY", testSessionSecretKey)
	t.Setenv("SESSION_COOKIE_MODE", "isolated")
	t.Setenv("SESSION_COOKIE_NAME", "")
	t.Setenv("INSTANCE_NAME", "test-instance")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "easelect_test")
	t.Setenv("PORT_NUMBER_IN_COOKIES", "0")
	InitSessionStore()
	t.Cleanup(resetSessionTestGlobals)
}

func newRequestWithSessionCookie(t *testing.T, mutate func(*http.Request, *sessions.Session)) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "https://example.com/protected", nil)
	rec := httptest.NewRecorder()
	session, err := Store.Get(req, SessionName)
	if err != nil {
		t.Fatalf("Store.Get returned error: %v", err)
	}
	mutate(req, session)
	if err := session.Save(req, rec); err != nil {
		t.Fatalf("session.Save returned error: %v", err)
	}
	for _, cookie := range rec.Result().Cookies() {
		req.AddCookie(cookie)
	}
	return req
}

func hasSetCookieContaining(values []string, want string) bool {
	for _, value := range values {
		if strings.Contains(value, want) {
			return true
		}
	}
	return false
}

func TestAllowInsecureDevProxy(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{name: "empty", value: "", want: false},
		{name: "true", value: "true", want: true},
		{name: "numeric one", value: "1", want: true},
		{name: "yes mixed case", value: "Yes", want: true},
		{name: "on", value: "on", want: true},
		{name: "false", value: "false", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ENVIRONMENT_TYPE", "dev")
			t.Setenv("ALLOW_INSECURE_DEV_PROXY", tt.value)
			if got := AllowInsecureDevProxy(); got != tt.want {
				t.Fatalf("AllowInsecureDevProxy() = %v, want %v", got, tt.want)
			}
			if got := ShouldUseSecureCookies(); got == tt.want {
				t.Fatalf("ShouldUseSecureCookies() = %v, expected inverse of %v", got, tt.want)
			}
		})
	}
}

// TestAllowInsecureDevProxyRequiresExplicitDevelopmentMode guards the narrowed
// switch. The environment variable alone used to drop the Secure flag from
// session and authentication cookies in any runtime, so one stray value in a
// production environment file let them travel over plain HTTP.
func TestAllowInsecureDevProxyRequiresExplicitDevelopmentMode(t *testing.T) {
	for _, environmentType := range []string{"prod", "production", "staging", "", "Dev"} {
		t.Run("environment_"+environmentType, func(t *testing.T) {
			t.Setenv("ENVIRONMENT_TYPE", environmentType)
			t.Setenv("ALLOW_INSECURE_DEV_PROXY", "true")
			if AllowInsecureDevProxy() {
				t.Fatalf("AllowInsecureDevProxy() honoured the switch with ENVIRONMENT_TYPE=%q", environmentType)
			}
			if !ShouldUseSecureCookies() {
				t.Fatalf("Secure cookie flag dropped with ENVIRONMENT_TYPE=%q", environmentType)
			}
		})
	}
}

func TestInitSessionStorePanicsWithoutSessionKey(t *testing.T) {
	resetSessionTestGlobals()
	t.Setenv("SESSION_KEY", "")
	t.Setenv("SESSION_SECRET_KEY", "")
	defer resetSessionTestGlobals()

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("InitSessionStore() did not panic without SESSION_KEY")
		}
	}()

	InitSessionStore()
}

func TestInitSessionStoreSetsOptionsAndInstanceScopedSessionName(t *testing.T) {
	resetSessionTestGlobals()
	t.Setenv("SESSION_KEY", testSessionKey)
	t.Setenv("SESSION_SECRET_KEY", testSessionSecretKey)
	t.Setenv("INSTANCE_NAME", "demo name/with?chars")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "demo")
	t.Setenv("PORT_NUMBER_IN_COOKIES", "0")
	defer resetSessionTestGlobals()

	InitSessionStore()

	if Store == nil {
		t.Fatal("InitSessionStore() left Store nil")
	}
	if !strings.HasPrefix(SessionName, "session_instance_demo_name_with_chars_") {
		t.Fatalf("SessionName = %q, want stable hashed instance-specific name", SessionName)
	}
	if got := CurrentAuthCookieNames(); got.DeviceID != "device_id_"+strings.TrimPrefix(SessionName, "session_") || got.Fingerprint != "fingerprint_"+strings.TrimPrefix(SessionName, "session_") {
		t.Fatalf("CurrentAuthCookieNames() = %#v, want one shared instance namespace", got)
	}
	if Store.Options == nil {
		t.Fatal("InitSessionStore() left Store.Options nil")
	}
	if !Store.Options.Secure {
		t.Fatal("Store.Options.Secure = false, want true by default")
	}
	if Store.Options.Path != "/" {
		t.Fatalf("Store.Options.Path = %q, want /", Store.Options.Path)
	}
	if Store.Options.SameSite != http.SameSiteLaxMode {
		t.Fatalf("Store.Options.SameSite = %v, want Lax", Store.Options.SameSite)
	}
}

func TestInitSessionStorePrefersExplicitSessionCookieName(t *testing.T) {
	resetSessionTestGlobals()
	t.Setenv("SESSION_KEY", testSessionKey)
	t.Setenv("SESSION_SECRET_KEY", testSessionSecretKey)
	t.Setenv("INSTANCE_NAME", "replica-a")
	t.Setenv("SESSION_COOKIE_NAME", "lb_pool_session")
	t.Setenv("SESSION_COOKIE_MODE", "replica-pool")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "shared_app")
	t.Setenv("PORT_NUMBER_IN_COOKIES", "0")
	defer resetSessionTestGlobals()

	InitSessionStore()

	if SessionName != "lb_pool_session" {
		t.Fatalf("SessionName = %q, want explicit shared cookie name", SessionName)
	}
}

func TestResolveAuthCookieConfigSeparatesIsolatedInstances(t *testing.T) {
	t.Setenv("SESSION_COOKIE_MODE", "isolated")
	t.Setenv("SESSION_COOKIE_NAME", "")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "shared_name")
	t.Setenv("INSTANCE_NAME", "instance-a")

	first, err := resolveAuthCookieConfig()
	if err != nil {
		t.Fatalf("first resolveAuthCookieConfig() returned error: %v", err)
	}
	t.Setenv("INSTANCE_NAME", "instance-b")
	second, err := resolveAuthCookieConfig()
	if err != nil {
		t.Fatalf("second resolveAuthCookieConfig() returned error: %v", err)
	}

	if first.names.Session == second.names.Session || first.names.DeviceID == second.names.DeviceID || first.names.Fingerprint == second.names.Fingerprint {
		t.Fatalf("isolated cookie names overlap: first=%#v second=%#v", first.names, second.names)
	}
	if string(deriveScopedCookieKey(testSessionKey, "session-signing", first)) == string(deriveScopedCookieKey(testSessionKey, "session-signing", second)) {
		t.Fatal("isolated instances derived the same effective signing key")
	}
}

func TestResolveAuthCookieConfigBindsIsolatedKeysToDatabaseIdentity(t *testing.T) {
	t.Setenv("SESSION_COOKIE_MODE", "isolated")
	t.Setenv("SESSION_COOKIE_NAME", "")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "app_a")
	t.Setenv("INSTANCE_NAME", "accidentally-reused-instance-id")

	first, err := resolveAuthCookieConfig()
	if err != nil {
		t.Fatalf("first resolveAuthCookieConfig() returned error: %v", err)
	}
	t.Setenv("DB_NAME", "app_b")
	second, err := resolveAuthCookieConfig()
	if err != nil {
		t.Fatalf("second resolveAuthCookieConfig() returned error: %v", err)
	}

	if first.names != second.names {
		t.Fatalf("stable instance ID produced different cookie names: first=%#v second=%#v", first.names, second.names)
	}
	if string(deriveScopedCookieKey(testSessionKey, "session-signing", first)) == string(deriveScopedCookieKey(testSessionKey, "session-signing", second)) {
		t.Fatal("different databases derived the same effective signing key from a reused instance ID")
	}
}

func TestResolveAuthCookieConfigScopesReplicaKeysToDatabaseIdentity(t *testing.T) {
	t.Setenv("SESSION_COOKIE_MODE", "replica-pool")
	t.Setenv("SESSION_COOKIE_NAME", "shared_pool_session")
	t.Setenv("SESSION_SECRET_KEY", testSessionSecretKey)
	t.Setenv("INSTANCE_NAME", "node-a")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "app_a")

	first, err := resolveAuthCookieConfig()
	if err != nil {
		t.Fatalf("first resolveAuthCookieConfig() returned error: %v", err)
	}
	t.Setenv("INSTANCE_NAME", "node-b")
	secondReplica, err := resolveAuthCookieConfig()
	if err != nil {
		t.Fatalf("replica resolveAuthCookieConfig() returned error: %v", err)
	}
	if first.names != secondReplica.names {
		t.Fatalf("same replica pool names differ: first=%#v second=%#v", first.names, secondReplica.names)
	}
	if string(deriveScopedCookieKey(testSessionKey, "session-signing", first)) != string(deriveScopedCookieKey(testSessionKey, "session-signing", secondReplica)) {
		t.Fatal("same replica pool derived different effective signing keys")
	}

	t.Setenv("DB_NAME", "app_b")
	differentDatabase, err := resolveAuthCookieConfig()
	if err != nil {
		t.Fatalf("different DB resolveAuthCookieConfig() returned error: %v", err)
	}
	if string(deriveScopedCookieKey(testSessionKey, "session-signing", first)) == string(deriveScopedCookieKey(testSessionKey, "session-signing", differentDatabase)) {
		t.Fatal("different databases derived the same effective signing key")
	}
}

func TestResolveAuthCookieConfigRejectsUnsafeSharingDeclarations(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "easelect")
	t.Setenv("INSTANCE_NAME", "instance-a")

	t.Setenv("SESSION_COOKIE_MODE", "isolated")
	t.Setenv("SESSION_COOKIE_NAME", "shared_session")
	if _, err := resolveAuthCookieConfig(); err == nil || !strings.Contains(err.Error(), "replica-pool") {
		t.Fatalf("isolated explicit cookie error = %v, want replica-pool requirement", err)
	}

	t.Setenv("SESSION_COOKIE_MODE", "replica-pool")
	t.Setenv("SESSION_SECRET_KEY", testSessionSecretKey)
	t.Setenv("SESSION_COOKIE_NAME", "")
	if _, err := resolveAuthCookieConfig(); err == nil || !strings.Contains(err.Error(), "SESSION_COOKIE_NAME is required") {
		t.Fatalf("replica pool missing cookie error = %v, want SESSION_COOKIE_NAME requirement", err)
	}

	t.Setenv("SESSION_COOKIE_NAME", "invalid shared name")
	if _, err := resolveAuthCookieConfig(); err == nil || !strings.Contains(err.Error(), "must contain only") {
		t.Fatalf("invalid replica cookie name error = %v, want strict cookie-name validation", err)
	}

	t.Setenv("SESSION_COOKIE_NAME", "shared_session")
	t.Setenv("SESSION_SECRET_KEY", "")
	if _, err := resolveAuthCookieConfig(); err == nil || !strings.Contains(err.Error(), "SESSION_SECRET_KEY is required") {
		t.Fatalf("replica pool missing encryption key error = %v, want SESSION_SECRET_KEY requirement", err)
	}
}

func TestGetOrCreateSessionReturnsExistingSessionValues(t *testing.T) {
	initSessionTestStore(t)

	req := newRequestWithSessionCookie(t, func(_ *http.Request, session *sessions.Session) {
		session.Values["user_id"] = 42
	})
	rec := httptest.NewRecorder()

	session, err := GetOrCreateSession(rec, req)
	if err != nil {
		t.Fatalf("GetOrCreateSession() returned error: %v", err)
	}
	if got := session.Values["user_id"]; got != 42 {
		t.Fatalf("session.Values[user_id] = %v, want 42", got)
	}
}

// requestWithUnreadableSessionCookie returns a request to target carrying a
// session cookie signed with keys the current store no longer has, the way a
// browser presents a cookie after the keys or the cookie lifetime changed.
func requestWithUnreadableSessionCookie(t *testing.T, method, target string) *http.Request {
	t.Helper()
	resetSessionTestGlobals()
	t.Setenv("SESSION_KEY", testSessionKey)
	t.Setenv("SESSION_SECRET_KEY", testSessionSecretKey)
	t.Setenv("SESSION_COOKIE_MODE", "isolated")
	t.Setenv("SESSION_COOKIE_NAME", "")
	t.Setenv("INSTANCE_NAME", "corrupt-cookie-test")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "corrupt_cookie_test")
	t.Setenv("PORT_NUMBER_IN_COOKIES", "0")
	config, err := resolveAuthCookieConfig()
	if err != nil {
		t.Fatalf("resolveAuthCookieConfig returned error: %v", err)
	}
	oldStore := sessions.NewCookieStore([]byte("oldoldoldoldoldoldoldoldoldold12"))
	SessionName = config.names.Session

	oldReq := httptest.NewRequest(http.MethodGet, "https://example.com/protected", nil)
	oldRec := httptest.NewRecorder()
	oldSession, err := oldStore.Get(oldReq, SessionName)
	if err != nil {
		t.Fatalf("oldStore.Get returned error: %v", err)
	}
	oldSession.Values["user_id"] = 7
	if err := oldSession.Save(oldReq, oldRec); err != nil {
		t.Fatalf("oldSession.Save returned error: %v", err)
	}

	InitSessionStore()
	t.Cleanup(resetSessionTestGlobals)

	req := httptest.NewRequest(method, target, nil)
	for _, cookie := range oldRec.Result().Cookies() {
		req.AddCookie(cookie)
	}
	return req
}

// sessionCookieFor returns a readable session cookie holding values.
func sessionCookieFor(t *testing.T, values map[interface{}]interface{}) *http.Cookie {
	t.Helper()
	req := newRequestWithSessionCookie(t, func(_ *http.Request, session *sessions.Session) {
		for key, value := range values {
			session.Values[key] = value
		}
	})
	cookie, err := req.Cookie(SessionName)
	if err != nil {
		t.Fatalf("session cookie missing: %v", err)
	}
	return cookie
}

func TestGetOrCreateSessionClearsCorruptedCookie(t *testing.T) {
	req := requestWithUnreadableSessionCookie(t, http.MethodGet, "https://example.com/protected")
	rec := httptest.NewRecorder()

	session, err := GetOrCreateSession(rec, req)
	if err != nil {
		t.Fatalf("GetOrCreateSession() returned error: %v", err)
	}
	if got := session.Values["user_id"]; got != nil {
		t.Fatalf("session.Values[user_id] = %v, want cleared value after securecookie error", got)
	}
	if !hasSetCookieContaining(rec.Header().Values("Set-Cookie"), SessionName+"=; Path=/; Max-Age=0") {
		t.Fatalf("Set-Cookie headers %v do not contain a clearing cookie", rec.Header().Values("Set-Cookie"))
	}
}

// An unreadable cookie on an API call used to be replaced by a cookie without
// any options: the browser filed it under /api beside the real one, and the
// sign-in page and the API read different sessions from then on.
func TestGetOrCreateSessionWritesTheReplacementWithTheSessionCookieOptions(t *testing.T) {
	req := requestWithUnreadableSessionCookie(t, http.MethodPost, "https://example.com/api/check-fingerprint")
	rec := httptest.NewRecorder()

	session, err := GetOrCreateSession(rec, req)
	if err != nil {
		t.Fatalf("GetOrCreateSession() returned error: %v", err)
	}
	session.Values["fingerprint_hash"] = "replacement"
	if err := session.Save(req, rec); err != nil {
		t.Fatalf("session.Save returned error: %v", err)
	}

	written := ""
	for _, value := range rec.Header().Values("Set-Cookie") {
		if strings.HasPrefix(value, SessionName+"=") && !strings.HasPrefix(value, SessionName+"=;") {
			written = value
		}
	}
	if written == "" {
		t.Fatalf("no replacement session cookie in %v", rec.Header().Values("Set-Cookie"))
	}
	maxAge := "Max-Age=" + strconv.Itoa(int(SignInLifetime.Seconds()))
	for _, want := range []string{"Path=/;", "HttpOnly", "SameSite=Lax", maxAge} {
		if !strings.Contains(written, want) {
			t.Fatalf("replacement cookie %q lacks %q", written, want)
		}
	}
}

// A browser that still holds such a copy sends it before the root cookie on
// every request below /api; the copies are cleared and the root cookie kept.
func TestGetOrCreateSessionClearsSessionCookiesFiledBelowTheRoot(t *testing.T) {
	initSessionTestStore(t)
	strayCookie := sessionCookieFor(t, map[interface{}]interface{}{"csrf_token": "stray-token"})
	rootCookie := sessionCookieFor(t, map[interface{}]interface{}{"csrf_token": "page-token"})

	req := httptest.NewRequest(http.MethodPost, "https://example.com/api/login", nil)
	req.AddCookie(strayCookie)
	req.AddCookie(rootCookie)
	rec := httptest.NewRecorder()

	if _, err := GetOrCreateSession(rec, req); err != nil {
		t.Fatalf("GetOrCreateSession() returned error: %v", err)
	}
	headers := rec.Header().Values("Set-Cookie")
	for _, path := range []string{"/api", "/api/login"} {
		if !slices.Contains(headers, SessionName+"=; Path="+path+"; Max-Age=0") {
			t.Fatalf("Set-Cookie headers %v do not clear the copy under %s", headers, path)
		}
	}
	if hasSetCookieContaining(headers, SessionName+"=; Path=/; Max-Age=0") {
		t.Fatalf("Set-Cookie headers %v clear the root session cookie", headers)
	}
}

// An encoded address must never clear the root cookie: "/%3B/x" decodes to
// "/;/x", and writing "/;" as a cookie path would come out as "/".
func TestGetOrCreateSessionNeverClearsTheRootCookieForAnEncodedPath(t *testing.T) {
	initSessionTestStore(t)
	req := httptest.NewRequest(http.MethodGet, "https://example.com/%3B/x", nil)
	req.AddCookie(sessionCookieFor(t, map[interface{}]interface{}{"csrf_token": "stray-token"}))
	req.AddCookie(sessionCookieFor(t, map[interface{}]interface{}{"csrf_token": "page-token"}))
	rec := httptest.NewRecorder()

	if _, err := GetOrCreateSession(rec, req); err != nil {
		t.Fatalf("GetOrCreateSession() returned error: %v", err)
	}
	headers := rec.Header().Values("Set-Cookie")
	if hasSetCookieContaining(headers, SessionName+"=; Path=/; Max-Age=0") {
		t.Fatalf("Set-Cookie headers %v clear the root session cookie", headers)
	}
	if !slices.Contains(headers, SessionName+"=; Path=/%3B; Max-Age=0") {
		t.Fatalf("Set-Cookie headers %v do not clear the copy under the encoded directory", headers)
	}
}

func TestGetOrCreateSessionLeavesASingleSessionCookieAlone(t *testing.T) {
	initSessionTestStore(t)
	req := httptest.NewRequest(http.MethodPost, "https://example.com/api/login", nil)
	req.AddCookie(sessionCookieFor(t, map[interface{}]interface{}{"csrf_token": "page-token"}))
	rec := httptest.NewRecorder()

	if _, err := GetOrCreateSession(rec, req); err != nil {
		t.Fatalf("GetOrCreateSession() returned error: %v", err)
	}
	if headers := rec.Header().Values("Set-Cookie"); len(headers) != 0 {
		t.Fatalf("a single session cookie produced Set-Cookie headers %v", headers)
	}
}

func TestDirectoriesAboveListsTheDirectoriesBelowTheRoot(t *testing.T) {
	tests := []struct {
		path string
		want []string
	}{
		{path: "/", want: nil},
		{path: "/login", want: []string{"/login"}},
		{path: "/api/login", want: []string{"/api", "/api/login"}},
		{path: "/api/app/tasks/", want: []string{"/api", "/api/app", "/api/app/tasks", "/api/app/tasks/"}},
		// Escaped as the browser sent it, the copy's own path is cleared.
		{path: "/%3B/x", want: []string{"/%3B", "/%3B/x"}},
		// A literal semicolon would be dropped by the cookie writer, turning "/;"
		// into "/" -- such directories are never cleared.
		{path: "/;/x", want: nil},
	}
	for _, test := range tests {
		if got := directoriesAbove(test.path); !slices.Equal(got, test.want) {
			t.Fatalf("directoriesAbove(%q) = %v, want %v", test.path, got, test.want)
		}
	}
	if got := directoriesAbove(strings.Repeat("/a", 20)); len(got) != maxStrayCookieDirectories {
		t.Fatalf("directoriesAbove of a deep path returned %d directories, want the bound %d", len(got), maxStrayCookieDirectories)
	}
}

func TestGetUserIDFromSessionHandlesSuccessAndValidationErrors(t *testing.T) {
	initSessionTestStore(t)

	successReq := newRequestWithSessionCookie(t, func(_ *http.Request, session *sessions.Session) {
		session.Values["user_id"] = 99
	})
	userID, err := GetUserIDFromSession(successReq)
	if err != nil {
		t.Fatalf("GetUserIDFromSession() returned error: %v", err)
	}
	if userID != 99 {
		t.Fatalf("GetUserIDFromSession() = %d, want 99", userID)
	}

	missingReq := newRequestWithSessionCookie(t, func(_ *http.Request, session *sessions.Session) {})
	if _, err := GetUserIDFromSession(missingReq); err == nil || !strings.Contains(err.Error(), "user_id missing") {
		t.Fatalf("GetUserIDFromSession() missing user_id error = %v, want missing error", err)
	}

	wrongTypeReq := newRequestWithSessionCookie(t, func(_ *http.Request, session *sessions.Session) {
		session.Values["user_id"] = "99"
	})
	if _, err := GetUserIDFromSession(wrongTypeReq); err == nil || !strings.Contains(err.Error(), "not an int") {
		t.Fatalf("GetUserIDFromSession() wrong-type error = %v, want type error", err)
	}
}

func TestResetSessionHandlerRejectsCrossOriginPost(t *testing.T) {
	initSessionTestStore(t)

	postReq := httptest.NewRequest(http.MethodPost, "https://example.com/api/reset-session", nil)
	postReq.Host = "example.com"
	postReq.Header.Set("Origin", "https://evil.example")
	postRec := httptest.NewRecorder()
	ResetSessionHandler(postRec, postReq)
	if postRec.Code != http.StatusForbidden {
		t.Fatalf("origin mismatch status = %d, want 403", postRec.Code)
	}
}

func TestResetSessionHandlerClearsAuthCookiesOnValidPost(t *testing.T) {
	initSessionTestStore(t)
	cookieNames := CurrentAuthCookieNames()

	req := httptest.NewRequest(http.MethodPost, "https://example.com/api/reset-session", nil)
	req.Host = "example.com"
	req.Header.Set("Origin", "https://example.com")
	req.AddCookie(&http.Cookie{Name: cookieNames.Session, Value: "abc"})
	req.AddCookie(&http.Cookie{Name: "session_other", Value: "def"})
	req.AddCookie(&http.Cookie{Name: cookieNames.DeviceID, Value: "dev"})
	req.AddCookie(&http.Cookie{Name: cookieNames.Fingerprint, Value: "fp"})
	rec := httptest.NewRecorder()

	ResetSessionHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ResetSessionHandler status = %d, want 200", rec.Code)
	}

	setCookies := rec.Header().Values("Set-Cookie")
	for _, expected := range []string{
		cookieNames.Session + "=;",
		cookieNames.DeviceID + "=;",
		cookieNames.Fingerprint + "=;",
	} {
		if !hasSetCookieContaining(setCookies, expected) {
			t.Fatalf("Set-Cookie headers %v do not contain %q", setCookies, expected)
		}
	}
	if hasSetCookieContaining(setCookies, "session_other=;") {
		t.Fatalf("Set-Cookie headers %v unexpectedly clear a sibling instance cookie", setCookies)
	}
	if !strings.Contains(rec.Body.String(), `"success": true`) {
		t.Fatalf("response body = %q, want success json", rec.Body.String())
	}
}

func TestResetSessionHandlerAllowsHTTPOriginForInsecureDevProxy(t *testing.T) {
	initSessionTestStore(t)
	// The insecure-proxy switch is honoured only in explicit development mode.
	t.Setenv("ENVIRONMENT_TYPE", "dev")
	t.Setenv("ALLOW_INSECURE_DEV_PROXY", "true")

	req := httptest.NewRequest(http.MethodPost, "https://example.com/api/reset-session", nil)
	req.Host = "example.com"
	req.Header.Set("Origin", "http://192.168.1.20:8082")
	rec := httptest.NewRecorder()

	ResetSessionHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ResetSessionHandler status = %d, want 200 when insecure dev proxy is enabled", rec.Code)
	}
}

func TestResetSessionHandlerAllowsLocalViteOriginInDev(t *testing.T) {
	initSessionTestStore(t)
	t.Setenv("ENVIRONMENT_TYPE", "dev")
	t.Setenv("VITE_DEV_PORT", "5173")

	req := httptest.NewRequest(http.MethodPost, "https://localhost:8082/api/reset-session", nil)
	req.Host = "localhost:8082"
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()

	ResetSessionHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("ResetSessionHandler status = %d, want 200 for local Vite dev origin", rec.Code)
	}
}

// Neither header means nothing proves the request came from this site. The
// check used to fall through in that case, so anything able to reach the route
// could sign the person out.
func TestResetSessionHandlerRejectsPostWithoutOriginOrReferer(t *testing.T) {
	initSessionTestStore(t)
	t.Setenv("ENVIRONMENT_TYPE", "prod")
	t.Setenv("ALLOW_INSECURE_DEV_PROXY", "false")

	req := httptest.NewRequest(http.MethodPost, "https://example.com/api/reset-session", nil)
	req.Host = "example.com"
	rec := httptest.NewRecorder()

	ResetSessionHandler(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("headerless reset status = %d, want 403", rec.Code)
	}
}

// Local test suites and tooling are not browsers and send no such header, so
// development on this machine keeps working.
func TestResetSessionHandlerAllowsHeaderlessLocalRequestInDev(t *testing.T) {
	initSessionTestStore(t)
	t.Setenv("ENVIRONMENT_TYPE", "dev")
	t.Setenv("ALLOW_INSECURE_DEV_PROXY", "false")

	req := httptest.NewRequest(http.MethodPost, "https://localhost:8082/api/reset-session", nil)
	req.Host = "localhost:8082"
	rec := httptest.NewRecorder()

	ResetSessionHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("headerless local reset status = %d, want 200 in dev", rec.Code)
	}
}

// A development server reached over the network is refused exactly like a
// deployed site: the exemption is for this machine, not for development mode.
func TestResetSessionHandlerRejectsHeaderlessRemoteRequestInDev(t *testing.T) {
	initSessionTestStore(t)
	t.Setenv("ENVIRONMENT_TYPE", "dev")
	t.Setenv("ALLOW_INSECURE_DEV_PROXY", "false")

	req := httptest.NewRequest(http.MethodPost, "https://filterest.example/api/reset-session", nil)
	req.Host = "filterest.example"
	rec := httptest.NewRecorder()

	ResetSessionHandler(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("headerless remote reset status = %d, want 403", rec.Code)
	}
}

// The Referer fallback stays in place for a request that carries no Origin.
func TestResetSessionHandlerAcceptsMatchingRefererWithoutOrigin(t *testing.T) {
	initSessionTestStore(t)
	t.Setenv("ENVIRONMENT_TYPE", "prod")
	t.Setenv("ALLOW_INSECURE_DEV_PROXY", "false")

	req := httptest.NewRequest(http.MethodPost, "https://example.com/api/reset-session", nil)
	req.Host = "example.com"
	req.Header.Set("Referer", "https://example.com/some/page")
	rec := httptest.NewRecorder()

	ResetSessionHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("matching referer status = %d, want 200", rec.Code)
	}
}

func TestResetSessionHandlerRejectsLocalViteOriginOutsideDev(t *testing.T) {
	initSessionTestStore(t)
	t.Setenv("ENVIRONMENT_TYPE", "prod")
	t.Setenv("VITE_DEV_PORT", "5173")

	req := httptest.NewRequest(http.MethodPost, "https://localhost:8082/api/reset-session", nil)
	req.Host = "localhost:8082"
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()

	ResetSessionHandler(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("ResetSessionHandler status = %d, want 403 outside dev", rec.Code)
	}
}
