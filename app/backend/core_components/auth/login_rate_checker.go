// login_rate_checker.go
// Provides IP-based rate limiting for login attempts within a fixed window.
// Bridges client IP extraction and the login handlers that check attempt thresholds.
// Exists to prevent brute-force login attacks by tracking per-IP attempt counts.
package auth

import (
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"easelect/backend/core_components/context_keys"
)

// authRateLimiter tracks login attempt counts per IP to prevent brute-force attacks.
var authRateLimiter = struct {
	sync.Mutex
	attempts map[string]*loginAttempt
}{attempts: make(map[string]*loginAttempt)}

// loginFailureRateLimiter is separate from the request-count limiter used by
// registration and first-run setup. Interactive login must count only rejected
// credentials or verification factors, never successful steps or harmless requests.
var loginFailureRateLimiter = struct {
	sync.Mutex
	attempts    map[string]*loginAttempt
	lastCleanup time.Time
}{attempts: make(map[string]*loginAttempt)}

type loginIPGate struct {
	mutex sync.Mutex
	refs  int
}

// loginIPGates serializes authentication work from one IP without serializing
// unrelated clients. Ref-counted entries are removed after the last waiter.
var loginIPGates = struct {
	sync.Mutex
	entries map[string]*loginIPGate
}{entries: make(map[string]*loginIPGate)}

type loginAttempt struct {
	count       int
	windowStart time.Time
}

const (
	loginRateLimitWindow = 15 * time.Minute
	loginRateLimitMax    = 10 // max login attempts per IP per window
	loginRateLimitHeader = "X-Dev-RateLimit-Would-Exceed"
)

const loginRateLimitErrorMessage = "Too many login attempts. Please try again later."

// checkLoginRateLimit returns true if the IP has exceeded the rate limit.
func checkLoginRateLimit(ip string) bool {
	authRateLimiter.Lock()
	defer authRateLimiter.Unlock()

	now := time.Now()
	entry, exists := authRateLimiter.attempts[ip]
	if !exists || now.Sub(entry.windowStart) > loginRateLimitWindow {
		authRateLimiter.attempts[ip] = &loginAttempt{count: 1, windowStart: now}
		return false
	}
	entry.count++
	return entry.count > loginRateLimitMax
}

// isLoginFailureRateLimited checks an IP's current failed-login window without
// consuming an attempt. Failures are recorded only at the authentication branch
// that actually rejects a password or verification factor.
func isLoginFailureRateLimited(ip string) bool {
	loginFailureRateLimiter.Lock()
	defer loginFailureRateLimiter.Unlock()

	now := time.Now()
	entry, exists := loginFailureRateLimiter.attempts[ip]
	if !exists {
		return false
	}
	if now.Sub(entry.windowStart) > loginRateLimitWindow {
		delete(loginFailureRateLimiter.attempts, ip)
		return false
	}
	return entry.count >= loginRateLimitMax
}

// recordLoginFailure adds one rejected password or verification factor to the IP window.
func recordLoginFailure(ip string) {
	loginFailureRateLimiter.Lock()
	defer loginFailureRateLimiter.Unlock()

	now := time.Now()
	if loginFailureRateLimiter.lastCleanup.IsZero() || now.Sub(loginFailureRateLimiter.lastCleanup) > loginRateLimitWindow {
		for storedIP, storedEntry := range loginFailureRateLimiter.attempts {
			if now.Sub(storedEntry.windowStart) > loginRateLimitWindow {
				delete(loginFailureRateLimiter.attempts, storedIP)
			}
		}
		loginFailureRateLimiter.lastCleanup = now
	}
	entry, exists := loginFailureRateLimiter.attempts[ip]
	if !exists || now.Sub(entry.windowStart) > loginRateLimitWindow {
		loginFailureRateLimiter.attempts[ip] = &loginAttempt{count: 1, windowStart: now}
		return
	}
	entry.count++
}

// loginFailureRetryAfter tells a blocked address how long its window still runs.
// A completed sign-in never clears the window; it expires only with time.
func loginFailureRetryAfter(ip string) time.Duration {
	loginFailureRateLimiter.Lock()
	defer loginFailureRateLimiter.Unlock()
	entry, exists := loginFailureRateLimiter.attempts[ip]
	if !exists {
		return 0
	}
	return max(entry.windowStart.Add(loginRateLimitWindow).Sub(time.Now()), 0)
}

func lockLoginIP(ip string) func() {
	loginIPGates.Lock()
	gate := loginIPGates.entries[ip]
	if gate == nil {
		gate = &loginIPGate{}
		loginIPGates.entries[ip] = gate
	}
	gate.refs++
	loginIPGates.Unlock()

	gate.mutex.Lock()
	return func() {
		gate.mutex.Unlock()
		loginIPGates.Lock()
		gate.refs--
		if gate.refs == 0 {
			delete(loginIPGates.entries, ip)
		}
		loginIPGates.Unlock()
	}
}

// beginFailedLoginAttempt prevents a same-IP burst from passing the limit check
// concurrently. The caller must defer the returned release function.
func beginFailedLoginAttempt(w http.ResponseWriter, r *http.Request) (release func(), blocked bool) {
	release = lockLoginIP(getClientIP(r))
	if shouldBlockFailedLoginAttempt(w, r) {
		release()
		return nil, true
	}
	return release, false
}

// isLocalDevelopmentLoginRequest reports whether the login rate-limit
// exemptions may apply at all. They exist for test suites and tooling that run
// on the developer's own machine, so they are limited to explicit development
// mode AND a request that actually arrives from this machine. A development
// server reached over the network is rate limited exactly like production.
func isLocalDevelopmentLoginRequest(clientIP string) bool {
	if os.Getenv("ENVIRONMENT_TYPE") != "dev" {
		return false
	}
	return isLoopbackClientIP(clientIP)
}

// isLoopbackClientIP reports whether the firewall-verified client address is
// this machine itself. An unparseable or empty address is never loopback.
func isLoopbackClientIP(clientIP string) bool {
	address := net.ParseIP(strings.TrimSpace(clientIP))
	return address != nil && address.IsLoopback()
}

// shouldBlockFailedLoginAttempt applies the production/dev policy to the
// failure-only login counter without incrementing it.
func shouldBlockFailedLoginAttempt(w http.ResponseWriter, r *http.Request) bool {
	clientIP := getClientIP(r)
	localDevelopment := isLocalDevelopmentLoginRequest(clientIP)

	if localDevelopment && r.Header.Get("X-Bypass-Ratelimit") == "test-mode" {
		return false
	}

	if !isLoginFailureRateLimited(clientIP) {
		return false
	}

	if localDevelopment {
		w.Header().Set(loginRateLimitHeader, "true")
		log.Printf("\033[33mwarning: failed-login rate limit would have blocked local ip=%s outside dev\033[0m", clientIP)
		return false
	}

	return true
}

// getClientIP extracts the client IP address from the trusted firewall context.
// It falls back to RemoteAddr for tests and non-standard middleware order.
func getClientIP(r *http.Request) string {
	if ip, ok := r.Context().Value(context_keys.ClientIPKey{}).(string); ok && ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr // fallback
	}
	return host
}
