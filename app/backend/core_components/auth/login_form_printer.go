// login_form_printer.go
// Renders the login form HTML template and dispatches GET/POST requests.
// Bridges the HTTP router, login template, and the JSON credential handler.
// Exists to manage session store setup and route login page rendering for the auth package.
package auth

import (
	"bytes"
	"context"
	backend "easelect/backend/core_components"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"easelect/backend/core_components/cookie_consent"
	frontendassets "easelect/backend/core_components/frontend_assets"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/logging"
	"easelect/backend/core_components/middlewares"
	e_sessions "easelect/backend/core_components/sessions"

	"github.com/google/uuid"
)

var (
	frontend_dir             string
	configuredSiteNameReader = backend.ConfiguredSiteName
	configuredFaviconReader  = backend.ConfiguredFaviconFile
)

// shouldShowLoginTourScreenshots keeps the dormant gallery contract available.
// Screenshot presentation is intentionally disabled for every site until new
// synthetic captures have passed content, authorship, and publication review.
// Why: an environment toggle must not re-enable withdrawn media by accident.
func shouldShowLoginTourScreenshots(_ string) bool {
	return false
}

// resolveLoginSiteName returns the public name shown on the login page.
// The administrator-owned First Run value wins over deployment and host fallbacks.
// Why: normal sign-in should adopt the chosen site identity immediately.
func resolveLoginSiteName(r *http.Request) string {
	ctx := context.Background()
	if r != nil {
		ctx = r.Context()
	}
	if siteName := configuredSiteNameReader(ctx, backend.Db); siteName != "" {
		return siteName
	}
	if r != nil {
		if host := normalizeLoginDisplayHost(r.Header.Get("X-Forwarded-Host")); host != "" {
			return host
		}
		if host := normalizeLoginDisplayHost(r.Host); host != "" {
			return host
		}
	}

	if siteName := strings.TrimSpace(os.Getenv("SITE_NAME")); siteName != "" {
		return siteName
	}
	return "Easelect"
}

// normalizeLoginDisplayHost formats a request host for user-facing login copy.
// Between proxy/client headers and the template data it strips ports and empty
// values while preserving a simple domain-style display value.
// Why: the login page should say filterest.com, not filterest.com:443 or a stale
// deployment fallback.
func normalizeLoginDisplayHost(rawHost string) string {
	host := strings.TrimSpace(rawHost)
	if host == "" {
		return ""
	}
	if firstHost, _, found := strings.Cut(host, ","); found {
		host = strings.TrimSpace(firstHost)
	}
	if splitHost, _, err := net.SplitHostPort(host); err == nil {
		host = splitHost
	}
	host = strings.Trim(host, "[]")
	host = strings.TrimSuffix(host, ".")
	return strings.ToLower(strings.TrimSpace(host))
}

// InitAuth records where the sign-in templates live. Sessions come from the
// shared store in e_sessions; this package keeps no copy of it.
func InitAuth(fe_dir string) {
	frontend_dir = fe_dir
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		pending, err := firstRunPendingReader(r.Context(), backend.Db)
		if err != nil {
			logging.Errorf("[LoginHandler] first-run state check failed: %v", err)
			httpresponse.RespondWithError(w, http.StatusServiceUnavailable, "Login is unavailable while setup state cannot be verified")
			return
		}
		if pending {
			http.Redirect(w, r, "/first-run", http.StatusSeeOther)
			return
		}
		session, _ := e_sessions.GetOrCreateSession(w, r)
		if session != nil && session.Values["user_id"] != nil {
			// Jos käyttäjä on muu kuin guest, eli jos user_id on jokin muu kuin 1, ohjataan etusivulle
			if uid, ok := session.Values["user_id"].(int); ok && uid != 1 {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
		}

		// fragment=1 → render the login template as-is (modal fetch path).
		// Direct GET /login always renders the standalone login page. The SPA
		// modal entry remains explicit at /?login-entry=1.

		showLoginForm(w, r, "")
		return
	}
	if r.Method == http.MethodPost {
		// The legacy form-POST login is removed in every environment. The page
		// signs in through the JSON flow at /api/login.
		respondLegacyFormLoginDisabled(w)
		return
	}
}

func showLoginForm(w http.ResponseWriter, r *http.Request, errorMsg string) {
	frontendassets.SetShellNoStoreHeaders(w)
	standalonePage := r.URL.Query().Get("fragment") != "1"
	log.Println("showLoginForm() started 🪪")

	// --- Sessio & sessio-cookie ---
	session, err := e_sessions.GetOrCreateSession(w, r)
	if err != nil {
		log.Printf("[showLoginForm] session get failed: %v, resetting", err)
		session = e_sessions.NewSessionWithCookieOptions()
	}

	if _, errCookie := r.Cookie(e_sessions.SessionName); errCookie == nil {
		log.Println("session cookie found 🍪")
	} else {
		log.Println("session cookie not found – creating new 🔄")
	}

	// --- CSRF-token ---
	csrfToken, ok := session.Values["csrf_token"].(string)
	if !ok || csrfToken == "" {
		csrfToken = uuid.NewString()
		session.Values["csrf_token"] = csrfToken
		log.Println("new csrf token created 🔐")

		log.Println("attempting to save session (csrf-token)...")
		if err = e_sessions.Save(w, r, session); err != nil {
			respondAuthPageFailure(w, r, standalonePage)
			return
		}
		log.Println("session save OK ✅")
	} else {
		log.Println("existing csrf token")
	}

	// --- Templaatin renderöinti ---
	templatePath := filepath.Join(frontend_dir, "templates", "login.html")
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		fmt.Printf("\033[31merror: login template load failed: %s\033[0m\n", err.Error())
		respondAuthPageFailure(w, r, standalonePage)
		return
	}

	useMinified, flagErr := middlewares.ShouldUseMinifiedAssetsInDev()
	if flagErr != nil {
		fmt.Printf("\033[31merror: %s\033[0m\n", flagErr.Error())
		useMinified = true
	}

	siteName := resolveLoginSiteName(r)
	assetPaths := frontendassets.Resolve(frontend_dir, useMinified)
	loginToBrowse, loginToBrowseErr := middlewares.CheckLoginToBrowse()
	if loginToBrowseErr != nil {
		log.Printf("[showLoginForm] login_to_browse check failed; public return button stays hidden: %v", loginToBrowseErr)
		loginToBrowse = true
	}

	// The standalone sign-in page has no auth bootstrap, so it carries the banner
	// setting itself; the SPA's sign-in fragment uses the bootstrap's copy.
	cookieConsentSettings := ""
	if standalonePage {
		cookieConsentSettings = loginCookieConsentSettingsJSON(r.Context())
	}

	data := struct {
		frontendassets.ShellPageData
		ErrorMsg          string
		CSRFToken         string
		UseMinifiedAssets bool
		SiteName          string
		frontendassets.SiteFaviconData
		ShowBackButton      bool
		ShowTourScreenshots bool
		ImportsCSSPath      string
		LoginBundlePath     string
		// CookieConsentSettings is the canonical banner setting as JSON text.
		CookieConsentSettings string
	}{
		ShellPageData:       frontendassets.NewShellPageData(r),
		ErrorMsg:            errorMsg,
		CSRFToken:           csrfToken,
		UseMinifiedAssets:   useMinified,
		SiteName:            siteName,
		SiteFaviconData:     frontendassets.NewSiteFaviconData(frontend_dir, siteName, configuredFaviconReader(r.Context(), backend.Db)),
		ShowBackButton:      standalonePage && !loginToBrowse,
		ShowTourScreenshots: shouldShowLoginTourScreenshots(siteName),
		ImportsCSSPath:      assetPaths.ImportsCSSPath,
		LoginBundlePath:     assetPaths.LoginBundlePath,

		CookieConsentSettings: cookieConsentSettings,
	}

	log.Println("LoginHandler: Rendering template with CSRF token")

	// The page carries the session's CSRF token, so a copy kept by the browser
	// goes stale as soon as the session changes. Without this a browser restart
	// or the back button can show a cached page whose token no longer matches,
	// and the sign-in is refused.
	var rendered bytes.Buffer
	if err = tmpl.Execute(&rendered, data); err != nil {
		fmt.Printf("\033[31merror: login template execution failed: %s\033[0m\n", err.Error())
		respondAuthPageFailure(w, r, standalonePage)
		return
	}
	_, _ = w.Write(rendered.Bytes())

	log.Println("login template rendered successfully 🖼️")
}

// respondAuthPageFailure shares document recovery while preserving the fragment
// API's JSON error contract. Callers set no-store before session/template work.
func respondAuthPageFailure(w http.ResponseWriter, r *http.Request, standalone bool) {
	if standalone {
		frontendassets.RenderShellTemplateFailure(w, r)
		return
	}
	httpresponse.RespondWithError(w, http.StatusInternalServerError, "Internal server error")
}

// loginCookieConsentReader is replaceable in tests that render the page without a database.
var loginCookieConsentReader = cookie_consent.Read

// loginCookieConsentSettingsJSON returns the banner setting for the sign-in page.
// An unreadable or invalid setting is sent as off, the same as the bootstrap.
func loginCookieConsentSettingsJSON(ctx context.Context) string {
	settings, err := loginCookieConsentReader(ctx, backend.Db)
	if err != nil {
		log.Printf("[showLoginForm] cookie banner setting unavailable: %v", err)
	}
	encoded, err := json.Marshal(settings)
	if err != nil {
		return `{"enabled":false}`
	}
	return string(encoded)
}
