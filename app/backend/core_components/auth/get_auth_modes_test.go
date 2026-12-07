// get_auth_modes_test.go
// Regression tests for auth bootstrap session handling around login_to_browse.
// Ensures auth-modes does not silently recreate guest sessions when login is required.
package auth

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/auth_generation"
	e_sessions "easelect/backend/core_components/sessions"

	gorillaSessions "github.com/gorilla/sessions"
)

var authModesTestKey = []byte("test-secret-key-32-bytes-padding!")

func setupAuthModesTestStore(t *testing.T) *gorillaSessions.CookieStore {
	t.Helper()
	orig := e_sessions.Store
	origName := e_sessions.SessionName
	testStore := gorillaSessions.NewCookieStore(authModesTestKey)
	testStore.Options = &gorillaSessions.Options{
		Path:     "/",
		MaxAge:   3600,
		HttpOnly: true,
		Secure:   false,
	}
	e_sessions.Store = testStore
	e_sessions.SessionName = "session"
	t.Cleanup(func() {
		e_sessions.Store = orig
		e_sessions.SessionName = origName
	})
	return testStore
}

func buildAuthModesReq(t *testing.T, store *gorillaSessions.CookieStore, target string, values map[interface{}]interface{}) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if values == nil {
		return req
	}

	cookieW := httptest.NewRecorder()
	cookieR := httptest.NewRequest(http.MethodGet, target, nil)
	sess, err := store.Get(cookieR, e_sessions.SessionName)
	if err != nil {
		t.Fatalf("setup: store.Get: %v", err)
	}
	for key, value := range values {
		sess.Values[key] = value
	}
	if saveErr := sess.Save(cookieR, cookieW); saveErr != nil {
		t.Fatalf("setup: sess.Save: %v", saveErr)
	}
	for _, c := range cookieW.Result().Cookies() {
		req.AddCookie(c)
	}
	return req
}

func savedAuthModesSessionFromResponse(t *testing.T, store *gorillaSessions.CookieStore, target string, rr *httptest.ResponseRecorder) *gorillaSessions.Session {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for _, c := range rr.Result().Cookies() {
		req.AddCookie(c)
	}
	sess, err := store.Get(req, e_sessions.SessionName)
	if err != nil {
		t.Fatalf("store.Get from response cookies: %v", err)
	}
	return sess
}

type authModesMockConfig struct {
	hideLogin          bool
	adminOnly          bool
	adminAllowed       bool
	policyError        bool
	loginToBrowse      bool
	registrationEnable bool
	userExists         bool
	adminMember        bool
	guestUIEndpoints   []string
	guestUIReadError   bool
	guestUIRowsError   bool
}

type authModesMockDriver struct{ cfg authModesMockConfig }
type authModesMockConn struct{ cfg authModesMockConfig }
type authModesMockTx struct{}

type authModesMockRows struct {
	cols           []string
	vals           []driver.Value
	done           bool
	empty          bool
	remaining      [][]driver.Value
	iterationError bool
}

func (d *authModesMockDriver) Open(_ string) (driver.Conn, error) {
	return &authModesMockConn{cfg: d.cfg}, nil
}

func (c *authModesMockConn) Prepare(_ string) (driver.Stmt, error) {
	return nil, fmt.Errorf("prepare not supported")
}
func (c *authModesMockConn) Close() error              { return nil }
func (c *authModesMockConn) Begin() (driver.Tx, error) { return &authModesMockTx{}, nil }
func (t *authModesMockTx) Commit() error               { return nil }
func (t *authModesMockTx) Rollback() error             { return nil }
func (r *authModesMockRows) Columns() []string         { return r.cols }
func (r *authModesMockRows) Close() error              { return nil }
func (r *authModesMockRows) Next(dest []driver.Value) error {
	if len(r.remaining) > 0 {
		copy(dest, r.remaining[0])
		r.remaining = r.remaining[1:]
		return nil
	}
	if r.iterationError {
		return fmt.Errorf("guest permission iteration failed")
	}
	if r.empty || r.done {
		return io.EOF
	}
	r.done = true
	copy(dest, r.vals)
	return nil
}

func authModesBoolRow(col string, val bool) driver.Rows {
	return &authModesMockRows{cols: []string{col}, vals: []driver.Value{val}}
}

func authModesRegistrationRow(val bool) driver.Rows {
	jsonValue := []byte(`{"value":false}`)
	if val {
		jsonValue = []byte(`{"value":true}`)
	}
	return &authModesMockRows{
		cols: []string{"boolean_value", "json_value"},
		vals: []driver.Value{val, jsonValue},
	}
}

func authModesOneRow() driver.Rows {
	return &authModesMockRows{cols: []string{"?column?"}, vals: []driver.Value{1}}
}

func authModesEmptyRow(col string) driver.Rows {
	return &authModesMockRows{cols: []string{col}, empty: true}
}

func (c *authModesMockConn) Query(query string, args []driver.Value) (driver.Rows, error) {
	named := make([]driver.NamedValue, len(args))
	for i, v := range args {
		named[i] = driver.NamedValue{Ordinal: i + 1, Value: v}
	}
	return c.QueryContext(context.Background(), query, named)
}

func (c *authModesMockConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, "groups.name = 'guests'"):
		if c.cfg.guestUIReadError {
			return nil, fmt.Errorf("guest permissions unavailable")
		}
		rows := &authModesMockRows{cols: []string{"url_route_endpoint"}, empty: true, iterationError: c.cfg.guestUIRowsError}
		for _, endpoint := range c.cfg.guestUIEndpoints {
			rows.remaining = append(rows.remaining, []driver.Value{endpoint})
		}
		return rows, nil
	case isSignInLimitQuery(query):
		return answerSignInLimit(), nil
	case strings.Contains(query, "FROM system_config") && len(args) == 1:
		if c.cfg.policyError {
			return nil, fmt.Errorf("policy unavailable")
		}
		if args[0].Value == "show_login_button" {
			return authModesBoolRow("boolean_value", !c.cfg.hideLogin), nil
		}
		return authModesBoolRow("boolean_value", c.cfg.adminOnly), nil
	case strings.Contains(query, "administrator_account.admin_access_allowed IS TRUE"):
		// The one administrator rule: group, open account and administrator access together.
		return authModesBoolRow("exists", c.cfg.userExists && c.cfg.adminAllowed && c.cfg.adminMember), nil
	case strings.Contains(query, "login_to_browse"):
		return authModesBoolRow("boolean_value", c.cfg.loginToBrowse), nil
	case strings.Contains(query, "registration_enabled"):
		return authModesRegistrationRow(c.cfg.registrationEnable), nil
	case strings.Contains(query, "FROM system_users"):
		if c.cfg.userExists {
			return authModesOneRow(), nil
		}
		return authModesEmptyRow("?column?"), nil
	case strings.Contains(query, "FROM system_user_group_memberships"):
		if c.cfg.adminMember {
			return authModesOneRow(), nil
		}
		return authModesEmptyRow("?column?"), nil
	default:
		return nil, fmt.Errorf("unexpected query: %s", query)
	}
}

var authModesDriverCounter int64

func setupAuthModesMockDB(t *testing.T, cfg authModesMockConfig) {
	t.Helper()
	orig := backend.Db
	origAdmin := backend.DbAdmin
	origConfidential := backend.DbConfidential
	d := &authModesMockDriver{cfg: cfg}
	name := fmt.Sprintf("auth_modes_%d_%d", time.Now().UnixNano(), atomic.AddInt64(&authModesDriverCounter, 1))
	sql.Register(name, d)
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open mock: %v", err)
	}
	backend.Db = db
	backend.DbAdmin = nil
	backend.DbConfidential = db
	t.Cleanup(func() {
		_ = db.Close()
		backend.Db = orig
		backend.DbAdmin = origAdmin
		backend.DbConfidential = origConfidential
	})
}

func TestGetAuthModesHandler_AuthenticationGenerationUsesConfidentialPoolAndFailsClosed(t *testing.T) {
	store := setupAuthModesTestStore(t)
	setupAuthModesMockDB(t, authModesMockConfig{loginToBrowse: false})

	originalMatcher := authModesAuthenticationGenerationMatches
	usedConfidentialPool := false
	authModesAuthenticationGenerationMatches = func(
		_ context.Context,
		database auth_generation.Querier,
		_ *gorillaSessions.Session,
		_ int,
	) (bool, error) {
		usedConfidentialPool = database == backend.DbConfidential
		return false, errors.New("simulated generation read failure")
	}
	t.Cleanup(func() { authModesAuthenticationGenerationMatches = originalMatcher })

	req := buildAuthModesReq(t, store, "/api/auth-modes", map[interface{}]interface{}{
		"user_id":                   42,
		"authentication_generation": int64(1),
	})
	rr := httptest.NewRecorder()

	GetAuthModesHandler(rr, req)

	if !usedConfidentialPool {
		t.Fatal("authentication generation check did not use the confidential pool")
	}
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status: got %d, want %d", rr.Code, http.StatusServiceUnavailable)
	}
}

func TestGetAuthModesHandler_LoginRequiredDoesNotCreateGuestSession(t *testing.T) {
	_ = setupAuthModesTestStore(t)
	setupAuthModesMockDB(t, authModesMockConfig{
		loginToBrowse:      true,
		registrationEnable: true,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/auth-modes", nil)
	rr := httptest.NewRecorder()

	GetAuthModesHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", rr.Code, http.StatusOK)
	}
	var body AuthModesResponse
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.NeedsButton != "login" {
		t.Fatalf("needs_button = %q, want %q", body.NeedsButton, "login")
	}
	if !body.RegistrationEnabled {
		t.Fatal("registration_enabled = false, want true")
	}
	if !body.LoginRequiredForBrowse {
		t.Fatal("login_required_for_browse = false, want true")
	}
	if len(rr.Result().Cookies()) != 0 {
		t.Fatalf("expected no session cookie to be set, got %d cookies", len(rr.Result().Cookies()))
	}
}

func TestGetAuthModesHandler_LoginRequiredClearsStaleGuestSession(t *testing.T) {
	store := setupAuthModesTestStore(t)
	setupAuthModesMockDB(t, authModesMockConfig{
		loginToBrowse:      true,
		registrationEnable: false,
	})
	req := buildAuthModesReq(t, store, "/api/auth-modes", map[interface{}]interface{}{
		"user_id":       1,
		"user_role":     "guest",
		"authenticated": true,
		"username":      "guest-user",
	})
	rr := httptest.NewRecorder()

	GetAuthModesHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", rr.Code, http.StatusOK)
	}
	var body AuthModesResponse
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.NeedsButton != "login" {
		t.Fatalf("needs_button = %q, want %q", body.NeedsButton, "login")
	}
	if !body.LoginRequiredForBrowse {
		t.Fatal("login_required_for_browse = false, want true")
	}
	sess := savedAuthModesSessionFromResponse(t, store, "/api/auth-modes", rr)
	if _, ok := sess.Values["user_id"]; ok {
		t.Fatalf("expected user_id to be cleared, got %#v", sess.Values["user_id"])
	}
	if _, ok := sess.Values["user_role"]; ok {
		t.Fatalf("expected user_role to be cleared, got %#v", sess.Values["user_role"])
	}
	if _, ok := sess.Values["authenticated"]; ok {
		t.Fatalf("expected authenticated to be cleared, got %#v", sess.Values["authenticated"])
	}
	if _, ok := sess.Values["username"]; ok {
		t.Fatalf("expected username to be cleared, got %#v", sess.Values["username"])
	}
}

func TestGetAuthModesHandler_ClearsDeletedLoggedInUserSession(t *testing.T) {
	store := setupAuthModesTestStore(t)
	setupAuthModesMockDB(t, authModesMockConfig{
		loginToBrowse:      false,
		registrationEnable: false,
		userExists:         false,
	})
	req := buildAuthModesReq(t, store, "/api/auth-modes", map[interface{}]interface{}{
		"user_id":       999,
		"user_role":     "basic",
		"authenticated": true,
		"username":      "deleted-user",
	})
	rr := httptest.NewRecorder()

	GetAuthModesHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", rr.Code, http.StatusOK)
	}
	var body AuthModesResponse
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.NeedsButton != "login" {
		t.Fatalf("needs_button = %q, want %q", body.NeedsButton, "login")
	}
	sess := savedAuthModesSessionFromResponse(t, store, "/api/auth-modes", rr)
	if _, ok := sess.Values["user_id"]; ok {
		t.Fatalf("expected user_id to be cleared, got %#v", sess.Values["user_id"])
	}
	if _, ok := sess.Values["user_role"]; ok {
		t.Fatalf("expected user_role to be cleared, got %#v", sess.Values["user_role"])
	}
	if _, ok := sess.Values["authenticated"]; ok {
		t.Fatalf("expected authenticated to be cleared, got %#v", sess.Values["authenticated"])
	}
	if _, ok := sess.Values["username"]; ok {
		t.Fatalf("expected username to be cleared, got %#v", sess.Values["username"])
	}
}

func TestGetAuthModesHandler_GuestBrowsingAllowedCreatesGuestSession(t *testing.T) {
	store := setupAuthModesTestStore(t)
	setupAuthModesMockDB(t, authModesMockConfig{
		loginToBrowse:      false,
		registrationEnable: false,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/auth-modes", nil)
	rr := httptest.NewRecorder()

	GetAuthModesHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", rr.Code, http.StatusOK)
	}
	var body AuthModesResponse
	if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.NeedsButton != "login" {
		t.Fatalf("needs_button = %q, want %q", body.NeedsButton, "login")
	}
	if body.LoginRequiredForBrowse {
		t.Fatal("login_required_for_browse = true, want false")
	}
	sess := savedAuthModesSessionFromResponse(t, store, "/api/auth-modes", rr)
	userID, ok := sess.Values["user_id"].(int)
	if !ok {
		t.Fatalf("expected saved session user_id to be int, got %#v", sess.Values["user_id"])
	}
	if userID != 1 {
		t.Fatalf("expected guest session user_id=1, got %d", userID)
	}
	if role := sess.Values["user_role"]; role != "guest" {
		t.Fatalf("expected guest session user_role=guest, got %#v", role)
	}
}

func TestAuthModesKeepsLoginStateIndependentOfButtonVisibility(t *testing.T) {
	for _, onlyAdmin := range []bool{false, true} {
		t.Run(fmt.Sprint(onlyAdmin), func(t *testing.T) {
			store := setupAuthModesTestStore(t)
			setupAuthModesMockDB(t, authModesMockConfig{hideLogin: true, adminOnly: onlyAdmin, registrationEnable: true})
			req := buildAuthModesReq(t, store, "/api/auth-modes", nil)
			rr := httptest.NewRecorder()
			GetAuthModesHandler(rr, req)
			if rr.Code != http.StatusOK {
				t.Fatalf("status=%d", rr.Code)
			}
			var body AuthModesResponse
			if err := json.NewDecoder(rr.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.NeedsButton != "login" || body.ShowLoginButton || body.OnlyAdminCanLogin != onlyAdmin || body.LoginRequiredForBrowse {
				t.Fatalf("visibility altered state or guest access: %+v", body)
			}
			if body.RegistrationEnabled == onlyAdmin {
				t.Fatalf("effective registration policy incorrect: %+v", body)
			}
			session := savedAuthModesSessionFromResponse(t, store, "/api/auth-modes", rr)
			if session.Values["user_id"] != 1 {
				t.Fatalf("guest principal lost: %#v", session.Values["user_id"])
			}
		})
	}
}

func TestAdminOnlyModeBlocksBothDirectRegistrationRoutes(t *testing.T) {
	setupAuthModesMockDB(t, authModesMockConfig{adminOnly: true, registrationEnable: true})
	for _, handler := range []http.HandlerFunc{RegisterHandler, RegisterAPIHandler} {
		req := httptest.NewRequest(http.MethodPost, "/api/register_ndYOyXV0INOK3F", nil)
		rr := httptest.NewRecorder()
		handler(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Fatalf("direct registration bypassed admin-only policy: %d", rr.Code)
		}
	}
}

func TestAuthModesPolicyReadFailureDoesNotPublishPermissiveDefaults(t *testing.T) {
	setupAuthModesMockDB(t, authModesMockConfig{policyError: true})
	rr := httptest.NewRecorder()
	GetAuthModesHandler(rr, httptest.NewRequest(http.MethodGet, "/api/auth-modes", nil))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("policy failure returned %d", rr.Code)
	}
}
