// login_factor_attempt_postgres_test.go
// Proves the sign-in code limit against the real attempt table and advisory lock.
// Between the sign-in handler and restricted.otp_send_events in a disposable cluster.
// Exists because only PostgreSQL can show parallel requests and restarts sharing one count.
package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	backend "easelect/backend/core_components"
)

const factorPostgresAccountID = 91002

func factorPostgresPendingCookie(t *testing.T, loginName string) *http.Cookie {
	t.Helper()
	response := postgresLogin(t, loginName, loginFixturePassword)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"otp_required":true`) {
		t.Fatalf("password step: %d %s", response.Code, response.Body.String())
	}
	return latestPostgresCookie(t, response)
}

func factorPostgresCode(t *testing.T, cookie *http.Cookie, ip, code string) *httptest.ResponseRecorder {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"otp_code": code, "csrf_token": "postgres-csrf"})
	request := httptest.NewRequestWithContext(loginNamePostgresContext(t), http.MethodPost, "/api/login", strings.NewReader(string(payload)))
	request.Header.Set("Content-Type", "application/json")
	request.RemoteAddr = ip + ":1234"
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	LoginAPIHandler(recorder, request)
	return recorder
}

func factorPostgresRetryAfter(t *testing.T, response *httptest.ResponseRecorder, low, high int) {
	t.Helper()
	seconds, err := strconv.Atoi(response.Header().Get("Retry-After"))
	if response.Code != http.StatusTooManyRequests || err != nil || seconds < low || seconds > high {
		t.Fatalf("want 429 with Retry-After %d–%d, got %d %q %s", low, high, response.Code, response.Header().Get("Retry-After"), response.Body.String())
	}
}

func TestSignInCodeLimitSharedThroughDatabasePostgres(t *testing.T) {
	db := loginNameDisposableCluster(t)
	t.Setenv("ENVIRONMENT_TYPE", "prod")
	resetLoginFailureLimiter()
	resetLoginIPGates()
	t.Cleanup(resetLoginFailureLimiter)
	pinHash, err := hashFixedPIN("2468")
	if err != nil {
		t.Fatal(err)
	}
	var loginName string
	if err = db.QueryRow(`UPDATE restricted.users_restricted SET login_verification_method='fixed_pin', fixed_pin_hash=$1
		WHERE id=$2 RETURNING login_name`, pinHash, factorPostgresAccountID).Scan(&loginName); err != nil {
		t.Fatal(err)
	}
	// Unrelated limits share the table; they must survive pruning and clearing.
	if _, err = db.Exec(`INSERT INTO restricted.otp_send_events(user_id,purpose,requested_at)
		VALUES($1,'profile_current_password',NOW()),($1,'login',NOW())`, factorPostgresAccountID); err != nil {
		t.Fatal(err)
	}
	count := func(purpose string) int {
		var rows int
		if err := db.QueryRow(`SELECT count(*) FROM restricted.otp_send_events WHERE user_id=$1 AND purpose=$2`,
			factorPostgresAccountID, purpose).Scan(&rows); err != nil {
			t.Fatal(err)
		}
		return rows
	}

	// Twenty wrong PINs at once, each from its own address: exactly five are checked.
	checks := countLoginFactorChecks(t)
	cookie := factorPostgresPendingCookie(t, loginName)
	var group sync.WaitGroup
	var mu sync.Mutex
	statuses := map[int]int{}
	start := make(chan struct{})
	for index := 0; index < 20; index++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			<-start
			response := factorPostgresCode(t, cookie, fmt.Sprintf("198.51.100.%d", index+1), "1357")
			mu.Lock()
			statuses[response.Code]++
			mu.Unlock()
		}(index)
	}
	close(start)
	group.Wait()
	if statuses[http.StatusUnauthorized] != 5 || statuses[http.StatusTooManyRequests] != 15 || checks.Load() != 5 {
		t.Fatalf("parallel wrong PINs: %v and %d compared, want 5 compared and 15 waiting", statuses, checks.Load())
	}
	if got := count("login_factor_failure:1"); got != 5 {
		t.Fatalf("recorded %d failures, want 5; refused requests must record nothing", got)
	}

	// A separate process and a new password step see the same count, and the
	// correct PIN is not even compared while the account waits.
	factorPostgresSecondProcess(t, db, cookie)
	factorPostgresRetryAfter(t, factorPostgresCode(t, factorPostgresPendingCookie(t, loginName), "198.51.100.31", "2468"), 1, 60)
	if checks.Load() != 5 || count("login_factor_failure:1") != 5 {
		t.Fatalf("waiting requests compared %d codes or changed the count", checks.Load())
	}

	// After the minute, one more code is checked and the wait doubles.
	if _, err = db.Exec(`UPDATE restricted.otp_send_events SET requested_at=requested_at-INTERVAL '61 seconds'
		WHERE user_id=$1 AND purpose='login_factor_failure:1'`, factorPostgresAccountID); err != nil {
		t.Fatal(err)
	}
	if response := factorPostgresCode(t, factorPostgresPendingCookie(t, loginName), "198.51.100.32", "1357"); response.Code != http.StatusUnauthorized {
		t.Fatalf("code after the wait: %d %s", response.Code, response.Body.String())
	}
	factorPostgresRetryAfter(t, factorPostgresCode(t, factorPostgresPendingCookie(t, loginName), "198.51.100.33", "2468"), 119, 120)

	// The correct PIN after the wait signs in and clears only this limit.
	if _, err = db.Exec(`UPDATE restricted.otp_send_events SET requested_at=requested_at-INTERVAL '121 seconds'
		WHERE user_id=$1 AND purpose='login_factor_failure:1'`, factorPostgresAccountID); err != nil {
		t.Fatal(err)
	}
	if response := factorPostgresCode(t, factorPostgresPendingCookie(t, loginName), "198.51.100.34", "2468"); response.Code != http.StatusOK ||
		!strings.Contains(response.Body.String(), `"authenticated":true`) {
		t.Fatalf("correct PIN after the wait: %d %s", response.Code, response.Body.String())
	}
	if got := count("login_factor_failure:1"); got != 0 {
		t.Fatalf("a completed sign-in left %d code failures", got)
	}
	if count("profile_current_password") != 1 || count("login") != 1 {
		t.Fatal("clearing the code limit removed other limits' events")
	}

	// A changed password advances the generation; earlier failures no longer count.
	for index := 0; index < 5; index++ {
		factorPostgresCode(t, factorPostgresPendingCookie(t, loginName), fmt.Sprintf("198.51.100.%d", 40+index), "1357")
	}
	if _, err = db.Exec(`UPDATE restricted.users_restricted SET authentication_generation=2 WHERE id=$1`, factorPostgresAccountID); err != nil {
		t.Fatal(err)
	}
	response := factorPostgresCode(t, factorPostgresPendingCookie(t, loginName), "198.51.100.50", "1357")
	if response.Code != http.StatusUnauthorized || !strings.Contains(response.Body.String(), `"attempts_remaining":4`) {
		t.Fatalf("first code of a new generation: %d %s", response.Code, response.Body.String())
	}
	if count("login_factor_failure:1") != 0 || count("login_factor_failure:2") != 1 || count("profile_current_password") != 1 {
		t.Fatal("an earlier generation's failures were not replaced by the new generation's")
	}
	// A request that passed its generation check before the change reaches the
	// store late: it records, prunes and clears nothing of the newer count.
	ctx := loginNamePostgresContext(t)
	if _, err = (databaseLoginFactorAttempts{}).reserve(ctx, factorPostgresAccountID, 1); !errors.Is(err, errLoginFactorGenerationChanged) {
		t.Fatalf("late earlier-generation reservation: %v", err)
	}
	if err = (databaseLoginFactorAttempts{}).clear(ctx, factorPostgresAccountID, 1); err != nil {
		t.Fatal(err)
	}
	if count("login_factor_failure:1") != 0 || count("login_factor_failure:2") != 1 {
		t.Fatal("a late earlier-generation request changed the newer count")
	}

	// Pruning removes only rows that cannot affect the running wait: the latest
	// failure 20 seconds ago is the fifth within the day before it, one of them
	// just over a day before now; three rows from 26 hours ago are irrelevant.
	if _, err = db.Exec(`DELETE FROM restricted.otp_send_events WHERE user_id=$1 AND purpose='login_factor_failure:2'`, factorPostgresAccountID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO restricted.otp_send_events(user_id,purpose,requested_at) SELECT $1,'login_factor_failure:2',NOW()-age
		FROM unnest(ARRAY[INTERVAL '26 hours',INTERVAL '26 hours',INTERVAL '26 hours',INTERVAL '24 hours 10 seconds',
			INTERVAL '23 hours',INTERVAL '23 hours',INTERVAL '23 hours',INTERVAL '20 seconds']) AS age`, factorPostgresAccountID); err != nil {
		t.Fatal(err)
	}
	reservation, err := (databaseLoginFactorAttempts{}).reserve(ctx, factorPostgresAccountID, 2)
	if err != nil || reservation.allowed || reservation.retryAfter < 30*time.Second || reservation.retryAfter > 40*time.Second {
		t.Fatalf("running wait after pruning: %+v %v, want about 40 seconds", reservation, err)
	}
	if got := count("login_factor_failure:2"); got != 5 {
		t.Fatalf("pruning kept %d rows, want the 5 that decide the wait", got)
	}
}

// factorPostgresSecondProcess submits the correct PIN from a fresh test process
// that shares only the database, and expects the account's wait.
func factorPostgresSecondProcess(t *testing.T, db *sql.DB, cookie *http.Cookie) {
	t.Helper()
	var socket string
	if err := db.QueryRow(`SELECT split_part(current_setting('unix_socket_directories'), ',', 1)`).Scan(&socket); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, executable, "-test.run=^TestSignInCodeLimitSecondProcessPostgres$", "-test.count=1", "-test.v")
	child.Env = append(os.Environ(),
		"FILTEREST_FACTOR_CHILD_DSN="+fmt.Sprintf("host=%s port=55132 user=test_owner dbname=login_name_disposable sslmode=disable connect_timeout=5", socket),
		"FILTEREST_FACTOR_CHILD_COOKIE="+cookie.Name+"="+cookie.Value)
	output, err := child.CombinedOutput()
	match := regexp.MustCompile(`SECOND_PROCESS status=(\d+) retry=(\d+)`).FindStringSubmatch(string(output))
	if err != nil || match == nil || match[1] != "429" {
		t.Fatalf("second process: %v %s", err, output)
	}
	if seconds, _ := strconv.Atoi(match[2]); seconds < 1 || seconds > 60 {
		t.Fatalf("second process Retry-After = %s, want 1–60", match[2])
	}
}

// TestSignInCodeLimitSecondProcessPostgres is the second process above. It has
// no memory of its own: no failures, no address window, nothing but the database.
func TestSignInCodeLimitSecondProcessPostgres(t *testing.T) {
	dsn := os.Getenv("FILTEREST_FACTOR_CHILD_DSN")
	if dsn == "" {
		t.Skip("runs only as the second process of TestSignInCodeLimitSharedThroughDatabasePostgres")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	old, conf, admin, guest := backend.Db, backend.DbConfidential, backend.DbAdmin, backend.DbGuest
	backend.Db, backend.DbConfidential, backend.DbAdmin, backend.DbGuest = db, db, db, db
	t.Cleanup(func() { backend.Db, backend.DbConfidential, backend.DbAdmin, backend.DbGuest = old, conf, admin, guest })
	oldFrontend := frontend_dir
	frontend_dir = filepath.Join("..", "..", "..", "frontend")
	t.Cleanup(func() { frontend_dir = oldFrontend })
	prepareLoginHandlerSessionStore(t)
	t.Setenv("SESSION_KEY", "disposable-login-handler-signing-key")
	t.Setenv("ENVIRONMENT_TYPE", "prod")
	name, value, _ := strings.Cut(os.Getenv("FILTEREST_FACTOR_CHILD_COOKIE"), "=")
	response := factorPostgresCode(t, &http.Cookie{Name: name, Value: value}, "198.51.100.30", "2468")
	fmt.Printf("SECOND_PROCESS status=%d retry=%s\n", response.Code, response.Header().Get("Retry-After"))
}
