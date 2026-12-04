// login_factor_attempt_fake_test.go
// An in-memory sign-in code store and a movable clock for handler tests.
// Between the sign-in handler and the database store it stands in for.
// Exists so every limit rule can be proved with chosen times and no database.
package auth

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// factorTestClock is one clock for the pending step and the fake store.
type factorTestClock struct {
	mu  sync.Mutex
	now time.Time
}

func (clock *factorTestClock) read() time.Time {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	return clock.now
}

func (clock *factorTestClock) advance(step time.Duration) {
	clock.mu.Lock()
	clock.now = clock.now.Add(step)
	clock.mu.Unlock()
}

func installFactorTestClock(t *testing.T) *factorTestClock {
	t.Helper()
	clock := &factorTestClock{now: time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)}
	original := signInNow
	signInNow = clock.read
	t.Cleanup(func() { signInNow = original })
	return clock
}

// memoryLoginFactorAttempts mirrors databaseLoginFactorAttempts: one list of
// failure times per account and generation, older generations dropped.
type memoryLoginFactorAttempts struct {
	mu         sync.Mutex
	now        func() time.Time
	failures   map[int]map[string][]time.Time
	reserveErr error
	// generation, when set, plays the account's current generation in the database.
	generation map[int]int64
	// checked counts reservations that let a code be checked; refused the rest.
	checked, refused, cleared int
}

func useMemoryLoginFactorAttempts(t *testing.T, now func() time.Time) *memoryLoginFactorAttempts {
	t.Helper()
	store := &memoryLoginFactorAttempts{now: now, failures: map[int]map[string][]time.Time{}, generation: map[int]int64{}}
	original := loginFactorAttempts
	loginFactorAttempts = store
	t.Cleanup(func() { loginFactorAttempts = original })
	return store
}

func (store *memoryLoginFactorAttempts) reserve(_ context.Context, userID int, generation int64) (loginFactorReservation, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if store.reserveErr != nil {
		return loginFactorReservation{}, store.reserveErr
	}
	if current, known := store.generation[userID]; known && current != generation {
		return loginFactorReservation{}, errLoginFactorGenerationChanged
	}
	now := store.now()
	purpose := loginFactorPurpose(generation)
	byPurpose := store.failures[userID]
	if byPurpose == nil {
		byPurpose = map[string][]time.Time{}
		store.failures[userID] = byPurpose
	}
	for other := range byPurpose {
		if other != purpose {
			delete(byPurpose, other)
		}
	}
	if retryAt := loginFactorRetryAt(byPurpose[purpose]); now.Before(retryAt) {
		store.refused++
		return loginFactorReservation{retryAfter: retryAt.Sub(now)}, nil
	}
	byPurpose[purpose] = append(byPurpose[purpose], now)
	store.checked++
	return loginFactorReservation{allowed: true, attemptsLeft: loginFactorAttemptsLeft(byPurpose[purpose])}, nil
}

func (store *memoryLoginFactorAttempts) clear(_ context.Context, userID int, generation int64) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	delete(store.failures[userID], loginFactorPurpose(generation))
	store.cleared++
	return nil
}

func (store *memoryLoginFactorAttempts) counts() (checked, refused, cleared int) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.checked, store.refused, store.cleared
}

// countLoginFactorChecks counts how many submitted codes were really compared.
func countLoginFactorChecks(t *testing.T) *atomic.Int64 {
	t.Helper()
	var checks atomic.Int64
	original := checkLoginFactorCode
	checkLoginFactorCode = func(record loginVerificationRecord, code string) bool {
		checks.Add(1)
		return original(record, code)
	}
	t.Cleanup(func() { checkLoginFactorCode = original })
	return &checks
}
