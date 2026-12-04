// login_factor_attempt_limiter_test.go
// Proves the account-wide limit on sign-in PINs and authenticator codes.
// Between the real sign-in handler, signed session cookies and a movable clock.
// Each rule has its own test so a regression names the rule it breaks.
package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	backend "easelect/backend/core_components"

	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
)

const (
	factorTestCSRF     = "factor-limit-csrf"
	factorTestPIN      = "2468"
	factorTestWrongPIN = "1357"
	factorTestPassword = "correct-password"
)

var factorTestHashes = sync.OnceValues(func() (string, string) {
	password, err := bcrypt.GenerateFromPassword([]byte(factorTestPassword), bcrypt.MinCost)
	if err != nil {
		panic(err)
	}
	pin, err := bcrypt.GenerateFromPassword([]byte(factorTestPIN), bcrypt.MinCost)
	if err != nil {
		panic(err)
	}
	return string(password), string(pin)
})

type factorTest struct {
	t       *testing.T
	clock   *factorTestClock
	store   *memoryLoginFactorAttempts
	cookies *sessions.CookieStore
}

// newFactorTest signs user 42 in with a fixed PIN against the package's fake
// databases, the in-memory attempt store and one movable clock.
func newFactorTest(t *testing.T, method loginVerificationMethod, generation int64) *factorTest {
	t.Helper()
	t.Setenv("ENVIRONMENT_TYPE", "prod")
	t.Setenv("ALLOW_INSECURE_DEV_PROXY", "true")
	resetLoginFailureLimiter()
	resetLoginIPGates()
	t.Cleanup(resetLoginFailureLimiter)
	passwordHash, pinHash := factorTestHashes()
	config := credentialMockConfig{userLookupOK: true, userID: 42, hashedPassword: passwordHash,
		adminGroupMember: true, verificationMethod: string(method), authGeneration: generation}
	switch method {
	case verificationFixedPIN:
		config.fixedPINHash = pinHash
	case verificationTOTP:
		secret, err := generateTOTPSecret()
		if err != nil {
			t.Fatal(err)
		}
		config.totpSecret = secret
	}
	db, confidential, guest := backend.Db, backend.DbConfidential, backend.DbGuest
	backend.Db = openCredentialMockDB(t, config)
	backend.DbConfidential = openCredentialMockDB(t, config)
	backend.DbGuest = openCredentialMockDB(t, config)
	t.Cleanup(func() { backend.Db, backend.DbConfidential, backend.DbGuest = db, confidential, guest })
	clock := installFactorTestClock(t)
	return &factorTest{t: t, clock: clock, store: useMemoryLoginFactorAttempts(t, clock.read), cookies: prepareLoginHandlerSessionStore(t)}
}

// pendingCookie is the signed cookie a browser holds right after the password step.
func (test *factorTest) pendingCookie(generation int64) *http.Cookie {
	test.t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/login", nil)
	session, err := test.cookies.New(request, "session")
	if err != nil {
		test.t.Fatal(err)
	}
	setPendingLoginState(session, 42, "test-fingerprint", generation)
	session.Values["csrf_token"] = factorTestCSRF
	recorder := httptest.NewRecorder()
	if err = test.cookies.Save(request, recorder, session); err != nil {
		test.t.Fatal(err)
	}
	return recorder.Result().Cookies()[0]
}

func (test *factorTest) post(cookie *http.Cookie, ip string, body map[string]string) *httptest.ResponseRecorder {
	test.t.Helper()
	body["csrf_token"] = factorTestCSRF
	payload, _ := json.Marshal(body)
	request := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(string(payload)))
	request.Header.Set("Content-Type", "application/json")
	request.RemoteAddr = ip + ":1234"
	if cookie != nil {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	LoginAPIHandler(recorder, request)
	return recorder
}

func (test *factorTest) code(cookie *http.Cookie, ip, code string) *httptest.ResponseRecorder {
	test.t.Helper()
	return test.post(cookie, ip, map[string]string{"otp_code": code})
}

// password runs the real password step and returns the cookie it issues.
func (test *factorTest) password(ip string) *http.Cookie {
	test.t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	session, err := test.cookies.New(request, "session")
	if err != nil {
		test.t.Fatal(err)
	}
	session.Values["csrf_token"] = factorTestCSRF
	seeded := httptest.NewRecorder()
	if err = test.cookies.Save(request, seeded, session); err != nil {
		test.t.Fatal(err)
	}
	response := test.post(seeded.Result().Cookies()[0], ip, map[string]string{
		"username": "alice", "password": factorTestPassword, "fingerprint": "test-fingerprint"})
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"otp_required":true`) {
		test.t.Fatalf("password step: %d %s", response.Code, response.Body.String())
	}
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == "session" {
			return cookie
		}
	}
	test.t.Fatal("password step issued no session cookie")
	return nil
}

// wrong expects a checked, rejected code with the given attempts left.
func (test *factorTest) wrong(response *httptest.ResponseRecorder, remaining int) {
	test.t.Helper()
	var body map[string]interface{}
	if response.Code != http.StatusUnauthorized || json.Unmarshal(response.Body.Bytes(), &body) != nil ||
		body["error"] != "wrong_otp" || body["attempts_remaining"] != float64(remaining) {
		test.t.Fatalf("want wrong_otp with %d attempts left, got %d %s", remaining, response.Code, response.Body.String())
	}
}

// waiting expects the shared wait answer and returns its Retry-After seconds.
func (test *factorTest) waiting(response *httptest.ResponseRecorder) int {
	test.t.Helper()
	if response.Code != http.StatusTooManyRequests || response.Header().Get("Cache-Control") != "no-store" {
		test.t.Fatalf("want 429 no-store wait, got %d %v %s", response.Code, response.Header(), response.Body.String())
	}
	seconds, err := strconv.Atoi(response.Header().Get("Retry-After"))
	if err != nil || seconds < 1 {
		test.t.Fatalf("wait without a usable Retry-After: %q", response.Header().Get("Retry-After"))
	}
	return seconds
}

func factorTestIP(index int) string { return fmt.Sprintf("198.51.100.%d", index%250+1) }

func TestLoginFactorWaitStartsAtFifthFailureAndDoublesToOneHour(t *testing.T) {
	start := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	var failures []time.Time
	for index := 1; index <= 4; index++ {
		failures = append(failures, start.Add(time.Duration(index)*time.Minute))
		if retryAt := loginFactorRetryAt(failures); !retryAt.IsZero() {
			t.Fatalf("failure %d already started a wait until %s", index, retryAt)
		}
	}
	for level, want := range map[int]time.Duration{1: time.Minute, 2: 2 * time.Minute, 3: 4 * time.Minute,
		4: 8 * time.Minute, 5: 16 * time.Minute, 6: 32 * time.Minute, 7: time.Hour, 8: time.Hour, 40: time.Hour} {
		if got := loginFactorWait(level); got != want {
			t.Fatalf("wait number %d = %s, want %s", level, got, want)
		}
	}
	failures = append(failures, start.Add(5*time.Minute))
	if got := loginFactorRetryAt(failures); !got.Equal(start.Add(6 * time.Minute)) {
		t.Fatalf("fifth failure waits until %s, want one minute after it", got)
	}
}

func TestLoginFactorFailuresCountTogetherForADay(t *testing.T) {
	start := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	at := func(offsets ...time.Duration) []time.Time {
		var failures []time.Time
		for _, offset := range offsets {
			failures = append(failures, start.Add(offset))
		}
		return failures
	}
	// Wrong codes from separate sign-ins hours apart add up.
	spread := at(0, 3*time.Hour, 9*time.Hour, 15*time.Hour, 20*time.Hour)
	if got := loginFactorRetryAt(spread); !got.Equal(spread[4].Add(time.Minute)) {
		t.Fatalf("five failures within a day wait until %s, want one minute after the fifth", got)
	}
	// A failure more than a day before the latest no longer counts.
	old := at(0, 24*time.Hour, 24*time.Hour+time.Second, 24*time.Hour+2*time.Second, 24*time.Hour+3*time.Second)
	if got := loginFactorRetryAt(old); !got.IsZero() {
		t.Fatalf("a day-old failure still counted: wait until %s", got)
	}
	if got := loginFactorAttemptsLeft(old); got != 1 {
		t.Fatalf("attempts left = %d, want 1", got)
	}
}

// Removing rows older than the retention never changes a wait that is running.
func TestLoginFactorPruningNeverShortensARunningWait(t *testing.T) {
	random := rand.New(rand.NewPCG(20261202, 1))
	start := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	for sequence := 0; sequence < 2000; sequence++ {
		var failures []time.Time
		moment := start
		for count := 1 + random.IntN(40); count > 0; count-- {
			moment = moment.Add(time.Duration(random.Int64N(int64(3 * time.Hour))))
			failures = append(failures, moment)
		}
		full := loginFactorRetryAt(failures)
		now := moment.Add(time.Duration(random.Int64N(int64(2 * time.Hour))))
		var kept []time.Time
		for _, failure := range failures {
			if !failure.Before(now.Add(-loginFactorRetention)) {
				kept = append(kept, failure)
			}
		}
		if now.Before(full) && !loginFactorRetryAt(kept).Equal(full) {
			t.Fatalf("pruning at %s changed a running wait from %s to %s: %v", now, full, loginFactorRetryAt(kept), failures)
		}
	}
}

func TestSignInCodeSixthAttemptWaitsAndWaitIsNotExtended(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	checks := countLoginFactorChecks(t)
	cookie := test.pendingCookie(1)
	for attempt := 1; attempt <= 5; attempt++ {
		test.wrong(test.code(cookie, factorTestIP(attempt), factorTestWrongPIN), 5-attempt)
	}
	if got := test.waiting(test.code(cookie, factorTestIP(6), factorTestPIN)); got != 60 {
		t.Fatalf("sixth attempt Retry-After = %d, want 60", got)
	}
	test.clock.advance(59 * time.Second)
	if got := test.waiting(test.code(cookie, factorTestIP(7), factorTestWrongPIN)); got != 1 {
		t.Fatalf("refused attempts extended the wait: Retry-After %d, want 1", got)
	}
	if checked, refused, _ := test.store.counts(); checked != 5 || refused != 2 || checks.Load() != 5 {
		t.Fatalf("reserved %d, refused %d and compared %d codes, want 5, 2 and 5", checked, refused, checks.Load())
	}
	test.clock.advance(time.Second)
	test.wrong(test.code(cookie, factorTestIP(8), factorTestWrongPIN), 0)
	if got := test.waiting(test.code(cookie, factorTestIP(9), factorTestWrongPIN)); got != 120 {
		t.Fatalf("sixth failure Retry-After = %d, want 120", got)
	}
}

func TestSignInCodeWaitIsCappedAtOneHour(t *testing.T) {
	test := newFactorTest(t, verificationTOTP, 1)
	want := []int{60, 120, 240, 480, 960, 1920, 3600, 3600, 3600}
	for attempt := 1; attempt <= 4+len(want); attempt++ {
		// A fresh password step each time: the clock outlives one pending step.
		test.code(test.pendingCookie(1), factorTestIP(attempt), "000000x")
		if attempt < 5 {
			continue
		}
		got := test.waiting(test.code(test.pendingCookie(1), factorTestIP(attempt), "000000x"))
		if got != want[attempt-5] {
			t.Fatalf("Retry-After after failure %d = %d, want %d", attempt, got, want[attempt-5])
		}
		test.clock.advance(time.Duration(got) * time.Second)
	}
}

func TestSignInCodeLimitIsKeptPerAccount(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	// The cookie saved right after the password step, before any wrong code.
	saved := test.pendingCookie(1)
	for attempt := 1; attempt <= 5; attempt++ {
		test.wrong(test.code(saved, factorTestIP(attempt), factorTestWrongPIN), 5-attempt)
	}
	test.waiting(test.code(saved, factorTestIP(6), factorTestPIN))
	if checked, _, _ := test.store.counts(); checked != 5 {
		t.Fatalf("the saved cookie had %d codes checked, want 5", checked)
	}
}

func TestSignInCodeLimitSpansPasswordSteps(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	for attempt := 1; attempt <= 5; attempt++ {
		cookie := test.password(factorTestIP(attempt))
		test.wrong(test.code(cookie, factorTestIP(attempt), factorTestWrongPIN), 5-attempt)
	}
	cookie := test.password(factorTestIP(6))
	if got := test.waiting(test.code(cookie, factorTestIP(6), factorTestPIN)); got != 60 {
		t.Fatalf("new password step Retry-After = %d, want 60", got)
	}
}

func TestSignInCodeCorrectCodeClearsAccountFailures(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	for attempt := 1; attempt <= 4; attempt++ {
		test.wrong(test.code(test.pendingCookie(1), factorTestIP(attempt), factorTestWrongPIN), 5-attempt)
	}
	if response := test.code(test.pendingCookie(1), factorTestIP(5), factorTestPIN); response.Code != http.StatusOK {
		t.Fatalf("correct PIN: %d %s", response.Code, response.Body.String())
	}
	if _, _, cleared := test.store.counts(); cleared != 1 {
		t.Fatalf("correct PIN cleared the account %d times, want 1", cleared)
	}
	test.wrong(test.code(test.pendingCookie(1), factorTestIP(6), factorTestWrongPIN), 4)
}

func TestSignInCodeNewGenerationStartsFromNothing(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	for attempt := 1; attempt <= 5; attempt++ {
		test.wrong(test.code(test.pendingCookie(1), factorTestIP(attempt), factorTestWrongPIN), 5-attempt)
	}
	test.waiting(test.code(test.pendingCookie(1), factorTestIP(6), factorTestPIN))
	// A changed password advances the account's generation.
	_, pinHash := factorTestHashes()
	backend.DbConfidential = openCredentialMockDB(t, credentialMockConfig{userID: 42, adminGroupMember: true,
		verificationMethod: string(verificationFixedPIN), fixedPINHash: pinHash, authGeneration: 2})
	test.wrong(test.code(test.pendingCookie(2), factorTestIP(7), factorTestWrongPIN), 4)
}

func TestSignInCodePendingStepEndsAfterTenMinutes(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	cookie := test.pendingCookie(1)
	test.clock.advance(loginPendingFactorLifetime - time.Second)
	test.wrong(test.code(cookie, factorTestIP(1), factorTestWrongPIN), 4)
	test.clock.advance(time.Second)
	response := test.code(cookie, factorTestIP(2), factorTestPIN)
	if response.Code != http.StatusUnauthorized || !strings.Contains(response.Body.String(), `"no_pending_otp"`) {
		t.Fatalf("ten-minute-old step: %d %s", response.Code, response.Body.String())
	}
	if checked, _, _ := test.store.counts(); checked != 1 {
		t.Fatalf("expired step checked a code: %d checks, want 1", checked)
	}
	// A pending step without a signed start time comes from an earlier release.
	request := httptest.NewRequest(http.MethodPost, "/api/login", nil)
	session, _ := test.cookies.New(request, "session")
	setPendingLoginState(session, 42, "test-fingerprint", 1)
	delete(session.Values, "otp_pending_created_at")
	session.Values["csrf_token"] = factorTestCSRF
	recorder := httptest.NewRecorder()
	if err := test.cookies.Save(request, recorder, session); err != nil {
		t.Fatal(err)
	}
	response = test.code(recorder.Result().Cookies()[0], factorTestIP(3), factorTestPIN)
	if response.Code != http.StatusUnauthorized || !strings.Contains(response.Body.String(), `"no_pending_otp"`) {
		t.Fatalf("step without a start time: %d %s", response.Code, response.Body.String())
	}
}

func TestSignInAddressWindowExpiresOnlyWithTime(t *testing.T) {
	test := newFactorTest(t, verificationNone, 1)
	ip := "203.0.113.40"
	for index := 0; index < loginRateLimitMax-1; index++ {
		recordLoginFailure(ip)
	}
	// Another account signs in successfully from the same address.
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	session, _ := test.cookies.New(request, "session")
	session.Values["csrf_token"] = factorTestCSRF
	seeded := httptest.NewRecorder()
	if err := test.cookies.Save(request, seeded, session); err != nil {
		t.Fatal(err)
	}
	response := test.post(seeded.Result().Cookies()[0], ip, map[string]string{
		"username": "alice", "password": factorTestPassword, "fingerprint": "test-fingerprint"})
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"authenticated":true`) {
		t.Fatalf("own sign-in: %d %s", response.Code, response.Body.String())
	}
	if got := loginFailureCount(ip); got != loginRateLimitMax-1 {
		t.Fatalf("a completed sign-in changed the address's failures to %d, want %d", got, loginRateLimitMax-1)
	}
	recordLoginFailure(ip)
	if got := test.waiting(test.code(test.pendingCookie(1), ip, factorTestWrongPIN)); got > int(loginRateLimitWindow/time.Second) {
		t.Fatalf("address wait Retry-After = %d, longer than the window", got)
	}
}

// Only the length of the wait differs; it must stay truthful.
func TestSignInWaitsShareOneAnswerApartFromLength(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	for attempt := 1; attempt <= 5; attempt++ {
		test.code(test.pendingCookie(1), factorTestIP(attempt), factorTestWrongPIN)
	}
	account := test.code(test.pendingCookie(1), factorTestIP(6), factorTestWrongPIN)
	blockedIP := "203.0.113.50"
	for index := 0; index < loginRateLimitMax; index++ {
		recordLoginFailure(blockedIP)
	}
	address := test.code(test.pendingCookie(1), blockedIP, factorTestWrongPIN)
	test.waiting(account)
	test.waiting(address)
	if account.Body.String() != address.Body.String() {
		t.Fatalf("waits differ: account %q, address %q", account.Body.String(), address.Body.String())
	}
	for _, name := range []string{"Content-Type", "Cache-Control", "Set-Cookie"} {
		if account.Header().Get(name) != address.Header().Get(name) {
			t.Fatalf("header %s differs: %q and %q", name, account.Header().Get(name), address.Header().Get(name))
		}
	}
	if strings.Contains(account.Body.String(), "attempts_remaining") || strings.Contains(account.Body.String(), "wrong_otp") {
		t.Fatalf("wait answer tells more than to wait: %s", account.Body.String())
	}
}

func TestSignInCodeLimitHasNoLocalDevelopmentBypass(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	t.Setenv("ENVIRONMENT_TYPE", "dev")
	for attempt := 1; attempt <= 5; attempt++ {
		test.wrong(test.code(test.pendingCookie(1), "127.0.0.1", factorTestWrongPIN), 5-attempt)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(
		`{"otp_code":"`+factorTestPIN+`","csrf_token":"`+factorTestCSRF+`"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Bypass-Ratelimit", "test-mode")
	request.RemoteAddr = "127.0.0.1:1234"
	request.AddCookie(test.pendingCookie(1))
	recorder := httptest.NewRecorder()
	LoginAPIHandler(recorder, request)
	test.waiting(recorder)
}

func TestSignInCodeIsNotCheckedWhenItsAttemptCannotBeRecorded(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	test.store.reserveErr = errors.New("attempt table unavailable")
	checks := countLoginFactorChecks(t)
	ip := "203.0.113.60"
	response := test.code(test.pendingCookie(1), ip, factorTestPIN)
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "authenticated") {
		t.Fatalf("unrecorded attempt: %d %s", response.Code, response.Body.String())
	}
	if got := loginFailureCount(ip); got != 0 || checks.Load() != 0 {
		t.Fatalf("an unrecorded attempt compared %d codes and counted %d address failures", checks.Load(), got)
	}
}

func TestSignInCodeFromBeforeAPasswordChangeRecordsNothing(t *testing.T) {
	test := newFactorTest(t, verificationFixedPIN, 1)
	checks := countLoginFactorChecks(t)
	for attempt := 1; attempt <= 3; attempt++ {
		test.wrong(test.code(test.pendingCookie(1), factorTestIP(attempt), factorTestWrongPIN), 5-attempt)
	}
	// The password changes after this request passed its own generation check.
	test.store.generation[42] = 2
	response := test.code(test.pendingCookie(1), factorTestIP(4), factorTestPIN)
	if response.Code != http.StatusUnauthorized || !strings.Contains(response.Body.String(), `"credentials_changed"`) {
		t.Fatalf("stale generation: %d %s", response.Code, response.Body.String())
	}
	if checks.Load() != 3 || len(test.store.failures[42][loginFactorPurpose(1)]) != 3 {
		t.Fatalf("stale generation compared %d codes or changed the count", checks.Load())
	}
}
