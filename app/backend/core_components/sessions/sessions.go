// sessions.go
// Initializes and exposes the shared Gorilla session store for the Easelect runtime.
// Bridges environment-driven session settings to auth, pipeline, and handler code.
// Exists to keep cookie/session behavior consistent across standalone, multi-instance,
// and load-balanced Easelect deployments.
package e_sessions

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/gorilla/sessions"
)

// reCookieNameSafe strips characters that are invalid in HTTP cookie names.
// RFC 6265 allows US-ASCII printable chars except CTLs, spaces, and separators.
var reCookieNameSafe = regexp.MustCompile(`[^a-zA-Z0-9_.-]`)

// Store on globaali sessiostore, jota muut paketit (esim. middlewares) tarvitsevat
var Store *sessions.CookieStore

// SessionName is the cookie name, made unique per instance to avoid conflicts
var SessionName = "session"

// IsMissingSessionKey shares the startup and store rule for both session keys.
// Trim only for detection: existing real keys keep their original bytes.
func IsMissingSessionKey(value string) bool {
	value = strings.TrimSpace(value)
	return value == "" || strings.HasPrefix(value, "replace-me")
}

// AllowInsecureDevProxy enables HTTP cookie delivery for same-Wi-Fi Vite/LAN
// testing. It is dev-only and opt-in because production and normal local usage
// must keep Secure cookies enforced.
//
// The switch is now honoured only in explicit development mode. Previously the
// environment variable alone disabled the Secure cookie flag in any runtime, so
// one stray value in a production environment file silently allowed session and
// authentication cookies to travel over plain HTTP.
func AllowInsecureDevProxy() bool {
	if strings.TrimSpace(os.Getenv("ENVIRONMENT_TYPE")) != "dev" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("ALLOW_INSECURE_DEV_PROXY"))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// ShouldUseSecureCookies returns the effective Secure flag for auth/session
// cookies. The default stays true; only explicit dev-LAN opt-in disables it.
func ShouldUseSecureCookies() bool {
	return !AllowInsecureDevProxy()
}

// sanitizeSessionCookieName keeps only characters that remain valid in cookie
// names after environment-driven overrides.
func sanitizeSessionCookieName(raw string) string {
	return reCookieNameSafe.ReplaceAllString(strings.TrimSpace(raw), "_")
}

// resolveSessionName returns the validated session name from the shared
// authentication-cookie identity contract.
func resolveSessionName() string {
	config, err := resolveAuthCookieConfig()
	if err != nil {
		return ""
	}
	return config.names.Session
}

// InitSessionStore alustaa sessiostoren ja asettaa sen asetukset
func InitSessionStore() {
	config, err := resolveAuthCookieConfig()
	if err != nil {
		panic(fmt.Errorf("invalid authentication-cookie configuration: %w", err))
	}
	currentAuthCookieConfig = config
	SessionName = config.names.Session

	// Luo store vain, jos se puuttuu
	if Store == nil {
		secretKey := os.Getenv("SESSION_KEY")
		if IsMissingSessionKey(secretKey) {
			if strings.TrimSpace(secretKey) == "" {
				err := fmt.Errorf("SESSION_KEY environment variable is not set; see app/docs/instructions_and_documentation/runtime_contract.md#session-encryption")
				fmt.Printf("\033[31merror: %s\033[0m\n", err.Error())
				panic(err)
			}
			// Startup validation permits placeholders only in dev. Never use the
			// published value to sign cookies, even there; restart ends these sessions.
			secretKey = rand.Text()
			fmt.Printf("\033[33mwarning: SESSION_KEY is a placeholder — using a temporary signing key for this process\033[0m\n")
		}

		// Scope signing and optional encryption keys to this isolated instance or
		// explicitly declared replica pool before constructing CookieStore.
		scopedSigningKey := deriveScopedCookieKey(secretKey, "session-signing", config)
		encKey := os.Getenv("SESSION_SECRET_KEY")
		if IsMissingSessionKey(encKey) {
			// Signing alone proves the payload was not tampered with, but leaves
			// it readable by whoever holds the cookie. Startup refuses a missing
			// encryption key outside development, so only a developer's own
			// machine reaches this branch -- and there a second, independent key
			// derived from the signing secret costs nothing and needs no further
			// configuration. A separate SESSION_SECRET_KEY stays preferable,
			// because then the two keys do not share one secret.
			fmt.Printf("\033[33mwarning: SESSION_SECRET_KEY is not set — deriving the session encryption key from SESSION_KEY; set SESSION_SECRET_KEY to keep the two keys independent\033[0m\n")
			Store = sessions.NewCookieStore(scopedSigningKey, deriveScopedCookieKey(secretKey, "session-encryption-derived", config))
		} else {
			derived := deriveScopedCookieKey(encKey, "session-encryption", config)
			Store = sessions.NewCookieStore(scopedSigningKey, derived)
		}
	}

	// Assigning Options alone would leave the signature's own age at the
	// library's thirty-day default, which is set once when the store is built.
	// The browser would be told seven days while the server went on accepting a
	// signature for thirty -- so a session cookie kept elsewhere and presented on
	// day eight would still be read, and, since a used sign-in is renewed, given
	// seven fresh days. MaxAge sets both the options and every codec, so the age
	// the server enforces is SignInLifetime too.
	Store.MaxAge(int(SignInLifetime.Seconds()))
	Store.Options = SessionCookieOptions()
}

// SessionCookieOptions returns the options every session cookie is written
// with: the store applies them to each session it loads, and the sign-in and
// login-page handlers apply them to a session they replace. The lifetime is
// SignInLifetime, shared with the two binding cookies, so a session written
// anywhere lasts exactly as long as the bindings written beside it.
func SessionCookieOptions() *sessions.Options {
	return &sessions.Options{
		Path:     "/",
		MaxAge:   int(SignInLifetime.Seconds()),
		HttpOnly: true,
		Secure:   ShouldUseSecureCookies(),
		SameSite: http.SameSiteLaxMode, // CSRF-suoja
	}
}

// NewSessionWithCookieOptions returns an empty session that will be written
// with SessionCookieOptions, like every session the store loads. A session made
// with sessions.NewSession alone has empty options, and its cookie then carries
// no Path, HttpOnly, SameSite or lifetime: the browser files it under the
// directory of the request that set it (for an API call, /api) beside the real
// one, and from then on the sign-in page and the API read different sessions,
// so the page's CSRF token never matches again. Every handler that replaces an
// unreadable or missing session uses this instead.
func NewSessionWithCookieOptions() *sessions.Session {
	session := sessions.NewSession(GetStore(), SessionName)
	session.Options = SessionCookieOptions()
	session.IsNew = true
	return session
}

// GetStore palauttaa osoittimen sessiostoreen
func GetStore() *sessions.CookieStore {
	return Store
}
