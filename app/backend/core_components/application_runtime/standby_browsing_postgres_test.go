// standby_browsing_postgres_test.go
// Proves ordinary authenticated readers against an actual physical standby.
// Reuses the shipped bootstrap, normal pipelines, roles and signed session checks.
// Synthetic fixture only; optional Chromium checks use no real site data.
package application_runtime

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/auth_generation"
	"easelect/backend/core_components/browsing_mode"
	"easelect/backend/core_components/lang"
	"easelect/backend/core_components/middlewares"
	"easelect/backend/core_components/router"
	esessions "easelect/backend/core_components/sessions"
	"easelect/backend/core_components/sign_in_deadline"
	"easelect/backend/core_components/sign_in_revocation"
	"github.com/lib/pq"
)

func standbyFixtureCookies(t *testing.T, uid int, role string, expired bool) []*http.Cookie {
	t.Helper()
	r := httptest.NewRequest("GET", "https://example.invalid/", nil)
	s, err := esessions.Load(r)
	if err != nil {
		t.Fatal(err)
	}
	id, err := sign_in_revocation.NewSignInID()
	if err != nil {
		t.Fatal(err)
	}
	s.Values["user_id"], s.Values["user_role"], s.Values["authenticated"] = uid, role, true
	s.Values["device_id"], s.Values["fingerprint_hash"] = "fixture-device", "fixture-fingerprint"
	s.Values["csrf_token"] = "fixture-csrf"
	s.Values[auth_generation.SessionKey], s.Values[sign_in_revocation.SessionKey] = int64(1), id
	deadline := time.Now().Add(time.Hour).Unix()
	if expired {
		deadline = time.Now().Add(-time.Hour).Unix()
	}
	s.Values[sign_in_deadline.SessionKey] = deadline
	w := httptest.NewRecorder()
	if err := esessions.Save(w, r, s); err != nil {
		t.Fatal(err)
	}
	return append(w.Result().Cookies(), &http.Cookie{Name: esessions.DeviceIDCookieName(), Value: "fixture-device"}, &http.Cookie{Name: esessions.FingerprintCookieName(), Value: "fixture-fingerprint"})
}

func TestStandbyAuthenticatedBrowsingPostgres(t *testing.T) {
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format("2006-01-02T15:04:05Z"))
	owner, roles := bootstrapStartupFixture(t)
	t.Setenv("ENVIRONMENT_TYPE", "prod")
	if _, err := owner.Exec(`INSERT INTO system_users(id,username,enabled,main_group_id,admin_access_allowed) VALUES(501,'standby_basic',true,2,false),(502,'standby_admin',true,1,true);
INSERT INTO system_user_group_memberships(user_id,group_id) VALUES(501,2),(502,1);
INSERT INTO restricted.users_restricted(id,login_name,password,email,login_verification_method) VALUES(501,'standby_basic','unused fixture password','basic@example.invalid','none'),(502,'standby_admin_login','unused fixture password','admin@example.invalid','none');`); err != nil {
		t.Fatal(err)
	}
	prepareStandbyBrowserFixture(t, owner)
	runBootstrapStartup(t)
	basic, admin, expired := standbyFixtureCookies(t, 501, "basic", false), standbyFixtureCookies(t, 502, "admin", false), standbyFixtureCookies(t, 501, "basic", true)
	call := func(handler http.Handler, method, path string, cookies []*http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://example.invalid"+path, nil)
		r.Header.Set("Accept", "application/json")
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	ordinary := middlewares.WithStartupRequestBarrier(http.DefaultServeMux)
	type readCase struct {
		label, path string
		cookies     []*http.Cookie
		status      int
	}
	cases := []readCase{
		{"basic list", "/api/get-results?dataset=palvelukatalogi", basic, 200},
		{"basic article", "/api/get-results?dataset=palvelukatalogi&view_key=article_view&id=1", basic, 200},
		{"admin list", "/api/get-results?dataset=palvelukatalogi", admin, 200},
		{"basic profile", "/api/user-profile", basic, 200},
		{"guest list", "/api/get-results?dataset=palvelukatalogi", nil, 200},
		{"basic private dataset", "/api/get-results?dataset=system_audit_log", basic, 403},
		{"admin private dataset", "/api/get-results?dataset=system_audit_log", admin, 200},
		{"expired profile", "/api/user-profile", expired, 401},
	}
	for _, c := range cases {
		if w := call(ordinary, "GET", c.path, c.cookies); w.Code != c.status {
			t.Fatalf("source %s status=%d body=%s", c.label, w.Code, w.Body.String())
		}
	}

	var socket, sourceData string
	var port int
	if err := owner.QueryRow(`SELECT current_setting('unix_socket_directories'),current_setting('port')::int,current_setting('data_directory')`).Scan(&socket, &port, &sourceData); err != nil {
		t.Fatal(err)
	}
	standby := filepath.Join(t.TempDir(), "standby")
	bin := "/usr/lib/postgresql/16/bin/"
	run := func(name string, args ...string) {
		t.Helper()
		if output, err := exec.Command(bin+name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", name, err, output)
		}
	}
	run("pg_basebackup", "-h", socket, "-p", fmt.Sprint(port), "-U", "fixture_owner", "-D", standby, "-X", "stream", "-R", "--checkpoint=fast")
	run("pg_ctl", "-D", standby, "-l", filepath.Join(filepath.Dir(standby), "standby.log"), "-o", fmt.Sprintf("-h '' -k '%s' -p %d", socket, port+1), "-w", "start")
	t.Cleanup(func() { run("pg_ctl", "-D", standby, "-m", "immediate", "-w", "stop") })
	open := func(role string) *sql.DB {
		connector, err := pq.NewConnector(fmt.Sprintf("host=%s port=%d user=%s dbname=postgres sslmode=disable", socket, port+1, pq.QuoteLiteral(role)))
		if err != nil {
			t.Fatal(err)
		}
		db := sql.OpenDB(browsing_mode.Connector(connector))
		t.Cleanup(func() { db.Close() })
		if err := db.Ping(); err != nil {
			t.Fatal(err)
		}
		return db
	}
	readerOwner := open(roles.Names["readonly"])
	var freeze string
	if err := owner.QueryRow("SELECT pg_current_wal_lsn()").Scan(&freeze); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		var reached bool
		if err := readerOwner.QueryRow("SELECT pg_last_wal_replay_lsn()>=$1::pg_lsn", freeze).Scan(&reached); err != nil {
			t.Fatal(err)
		}
		if reached {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("standby did not reach freeze")
		}
		time.Sleep(50 * time.Millisecond)
	}
	backend.Db, backend.DbAdmin, backend.DbLifecycle = readerOwner, readerOwner, open(roles.Names["readonly"])
	backend.DbBasic, backend.DbGuest, backend.DbReaderOnly, backend.DbConfidential = open(roles.Names["basic"]), open(roles.Names["guest"]), open(roles.Names["readonly"]), open(roles.Names["confidential"])
	expectedSchema := os.Getenv("FILTEREST_TEST_BROWSING_SCHEMA")
	if expectedSchema == "" {
		expectedSchema = browsing_mode.CurrentSchema
	}
	if err := browsing_mode.Configure("standby-" + expectedSchema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { browsing_mode.Configure("") })
	if err := browsing_mode.ValidateDatabase(context.Background(), readerOwner); err != nil {
		t.Fatal(err)
	}
	http.DefaultServeMux = http.NewServeMux()
	if err := router.RegisterStandbyRoutes(backend.Db); err != nil {
		t.Fatal(err)
	}
	handler := browsing_mode.Guard(standbyBrowserHandler(), func(ctx context.Context) error { return browsing_mode.ValidateDatabase(ctx, readerOwner) }, browsing_mode.GuardOptions{Notice: lang.BrowsingUnavailableNotice, Document: router.BrowsingDocumentAllowed})
	for _, c := range cases {
		w := call(handler, "GET", c.path, c.cookies)
		if w.Code != c.status {
			t.Fatalf("standby %s status=%d body=%s", c.label, w.Code, w.Body.String())
		}
		if len(w.Result().Cookies()) != 0 && c.label != "guest list" && c.label != "expired profile" {
			t.Fatalf("standby %s changed cookies", c.label)
		}
		if c.status == 200 && strings.Contains(c.path, "get-results") && !strings.Contains(w.Body.String(), `"data"`) {
			t.Fatalf("%s missing rows", c.label)
		}
	}
	for _, path := range []string{"/api/update-row", "/api/login", "/api/logout"} {
		if w := call(handler, "POST", path, admin); w.Code != 503 {
			t.Fatalf("write admitted: %s %d", path, w.Code)
		}
	}
	// This directly exercises the real adapter's transaction options. PostgreSQL
	// rejects the limited reader pool, without inspecting its SQL.
	tx, err := readerOwner.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("UPDATE system_users SET username='must-not-write' WHERE id=501"); err == nil {
		tx.Rollback()
		t.Fatal("standby accepted a write")
	}
	tx.Rollback()
	var count int
	if err := readerOwner.QueryRow("SELECT count(*) FROM system_users WHERE username='must-not-write'").Scan(&count); err != nil || count != 0 {
		t.Fatal("standby changed", err)
	}
	runStandbyBrowserProbe(t, handler, basic, admin)
	t.Log("synthetic ordinary basic/admin reads and expiry matched primary; cookie/write boundary held on real standby")
}
