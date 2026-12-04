// login_factor_attempt_limiter.go
// Counts rejected sign-in PINs and authenticator codes per account on the server.
// Connects the second sign-in step to persistent attempt events every process shares.
// Exists so one account has one count, whichever browser, process or step submits.
package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	backend "easelect/backend/core_components"
)

const (
	// Five wrong codes are free. Wrong codes from every unfinished sign-in of the
	// same generation count together for a day; a correct code forgets them.
	loginFactorFreeFailures  = 5
	loginFactorFailureMemory = 24 * time.Hour
	// The fifth wrong code starts a one-minute wait; each further one doubles it
	// up to an hour.
	loginFactorInitialWait = time.Minute
	loginFactorMaximumWait = 60 * time.Minute
	// A running wait ends at most an hour after its latest failure and depends
	// only on the day before that failure, so older rows can never change it.
	loginFactorRetention = loginFactorFailureMemory + loginFactorMaximumWait
	// The purpose keeps one account generation's failures together. A new
	// password advances the generation and so starts from nothing.
	loginFactorPurposePrefix = "login_factor_failure:"
	// The password step stays usable for this long; the time is signed into the session.
	loginPendingFactorLifetime = 10 * time.Minute
)

// errLoginFactorGenerationChanged means the account's password or factor changed
// after this sign-in's password step; the step is no longer valid.
var errLoginFactorGenerationChanged = errors.New("authentication generation changed")

// signInNow is the clock for the pending second step; tests replace it.
var signInNow = time.Now

// checkLoginFactorCode compares a submitted PIN or authenticator code. It is a
// variable so tests can count how many codes were really compared.
var checkLoginFactorCode = func(record loginVerificationRecord, code string) bool {
	if record.Method == verificationFixedPIN {
		return verifyFixedPIN(record.PINHash, code)
	}
	return verifyTOTPAt(record.TOTPSecret, code, time.Now())
}

// loginFactorReservation answers whether a submitted code may be checked now.
type loginFactorReservation struct {
	allowed    bool
	retryAfter time.Duration
	// attemptsLeft is what the sign-in screen may show if this code is wrong.
	attemptsLeft int
}

// loginFactorAttemptStore records an attempt before its code is checked, so a
// crash, a lost answer or parallel requests can never check more codes than the
// limit allows. A correct code clears that generation's failures afterwards.
type loginFactorAttemptStore interface {
	reserve(ctx context.Context, userID int, generation int64) (loginFactorReservation, error)
	clear(ctx context.Context, userID int, generation int64) error
}

var loginFactorAttempts loginFactorAttemptStore = databaseLoginFactorAttempts{}

// loginFactorRetryAt returns when the next code may be checked, or the zero time.
// failures must be ascending. The wait is fixed by the latest failure and the
// failures in the day up to it, so a promised Retry-After never shortens.
func loginFactorRetryAt(failures []time.Time) time.Time {
	if len(failures) == 0 {
		return time.Time{}
	}
	last := failures[len(failures)-1]
	count := loginFactorFailuresRemembered(failures, last)
	if count < loginFactorFreeFailures {
		return time.Time{}
	}
	return last.Add(loginFactorWait(count - loginFactorFreeFailures + 1))
}

// loginFactorWait is one minute for the first wait, doubling with each further
// wrong code up to one hour. The account is never locked for longer.
func loginFactorWait(level int) time.Duration {
	wait := loginFactorInitialWait
	for step := 1; step < level && wait < loginFactorMaximumWait; step++ {
		wait *= 2
	}
	return min(wait, loginFactorMaximumWait)
}

// loginFactorFailuresRemembered counts failures in the day up to the moment.
func loginFactorFailuresRemembered(failures []time.Time, at time.Time) int {
	count := 0
	for _, failure := range failures {
		if !failure.After(at) && at.Sub(failure) < loginFactorFailureMemory {
			count++
		}
	}
	return count
}

// loginFactorAttemptsLeft tells how many more wrong codes are possible before a
// wait, counting the failures already recorded including the current attempt.
func loginFactorAttemptsLeft(failures []time.Time) int {
	if len(failures) == 0 {
		return loginFactorFreeFailures
	}
	return max(loginFactorFreeFailures-loginFactorFailuresRemembered(failures, failures[len(failures)-1]), 0)
}

func loginFactorPurpose(generation int64) string {
	return loginFactorPurposePrefix + strconv.FormatInt(generation, 10)
}

// databaseLoginFactorAttempts keeps the failures in restricted.otp_send_events,
// the user-keyed event table the current-password and code-delivery limits
// already use, under its own purpose. No schema change is needed: the purpose
// column has no fixed list and holds 50 characters.
type databaseLoginFactorAttempts struct{}

func (databaseLoginFactorAttempts) reserve(ctx context.Context, userID int, generation int64) (loginFactorReservation, error) {
	db := backend.DbConfidential
	if db == nil {
		return loginFactorReservation{}, errors.New("confidential database is not initialized")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return loginFactorReservation{}, fmt.Errorf("begin sign-in code reservation: %w", err)
	}
	defer tx.Rollback()

	// One transaction-scoped lock per account serializes every process, so
	// parallel codes cannot all read the same count before any of them is recorded.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, fmt.Sprintf("login-factor:%d", userID)); err != nil {
		return loginFactorReservation{}, fmt.Errorf("lock sign-in code attempts: %w", err)
	}
	// Only the account's current generation may record or prune anything. A
	// request that started before a password change stops here.
	var current int64
	if err = tx.QueryRowContext(ctx, `SELECT authentication_generation FROM restricted.users_restricted WHERE id = $1`, userID).Scan(&current); err != nil {
		return loginFactorReservation{}, fmt.Errorf("read sign-in code generation: %w", err)
	}
	if current != generation {
		return loginFactorReservation{}, errLoginFactorGenerationChanged
	}
	// The database clock is shared by every process; read it after the lock.
	var now time.Time
	if err = tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		return loginFactorReservation{}, fmt.Errorf("read sign-in code clock: %w", err)
	}
	purpose := loginFactorPurpose(generation)
	// Earlier generations and failures too old to affect any wait are removed.
	if _, err = tx.ExecContext(ctx, `
		DELETE FROM restricted.otp_send_events
		WHERE user_id = $1 AND starts_with(purpose, $2)
		  AND (purpose <> $3 OR requested_at < $4)
	`, userID, loginFactorPurposePrefix, purpose, now.Add(-loginFactorRetention)); err != nil {
		return loginFactorReservation{}, fmt.Errorf("prune sign-in code attempts: %w", err)
	}
	failures, err := readLoginFactorFailures(ctx, tx, userID, purpose)
	if err != nil {
		return loginFactorReservation{}, err
	}
	if retryAt := loginFactorRetryAt(failures); now.Before(retryAt) {
		// A refused request records nothing, so it can neither add nor extend a wait.
		if err = tx.Commit(); err != nil {
			return loginFactorReservation{}, fmt.Errorf("commit refused sign-in code attempt: %w", err)
		}
		return loginFactorReservation{retryAfter: retryAt.Sub(now)}, nil
	}
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO restricted.otp_send_events (user_id, purpose, requested_at)
		VALUES ($1, $2, $3)
	`, userID, purpose, now); err != nil {
		return loginFactorReservation{}, fmt.Errorf("record sign-in code attempt: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return loginFactorReservation{}, fmt.Errorf("commit sign-in code attempt: %w", err)
	}
	return loginFactorReservation{allowed: true, attemptsLeft: loginFactorAttemptsLeft(append(failures, now))}, nil
}

func readLoginFactorFailures(ctx context.Context, tx *sql.Tx, userID int, purpose string) ([]time.Time, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT requested_at FROM restricted.otp_send_events
		WHERE user_id = $1 AND purpose = $2
		ORDER BY requested_at
	`, userID, purpose)
	if err != nil {
		return nil, fmt.Errorf("read sign-in code attempts: %w", err)
	}
	defer rows.Close()
	var failures []time.Time
	for rows.Next() {
		var failure time.Time
		if err = rows.Scan(&failure); err != nil {
			return nil, fmt.Errorf("read sign-in code attempt: %w", err)
		}
		failures = append(failures, failure)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("read sign-in code attempts: %w", err)
	}
	return failures, nil
}

// clear removes only the given generation's failures, so a late answer to a
// request from before a password change cannot touch the newer count.
func (databaseLoginFactorAttempts) clear(ctx context.Context, userID int, generation int64) error {
	db := backend.DbConfidential
	if db == nil {
		return errors.New("confidential database is not initialized")
	}
	_, err := db.ExecContext(ctx, `
		DELETE FROM restricted.otp_send_events
		WHERE user_id = $1 AND purpose = $2
	`, userID, loginFactorPurpose(generation))
	return err
}

// respondLoginWait answers every sign-in wait with the same status, body and
// headers whichever limit applies; only the length of the wait differs.
func respondLoginWait(w http.ResponseWriter, retryAfter time.Duration) {
	seconds := max(int((retryAfter+time.Second-1)/time.Second), 1)
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusTooManyRequests, map[string]interface{}{"error": loginRateLimitErrorMessage})
}
