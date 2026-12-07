// get_auth_modes.go
// Returns the current user's authentication state and role information via HTTP.
// Bridges the session store and the frontend UI that toggles login/logout and admin elements.
// Exists to let the frontend conditionally render role-dependent UI without duplicating auth logic.
package auth

import (
	backend "easelect/backend/core_components"
	"easelect/backend/core_components/auth_generation"
	"easelect/backend/core_components/cookie_consent"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/middlewares"
	"easelect/backend/core_components/runtimepaths"
	e_sessions "easelect/backend/core_components/sessions"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	gorillaSessions "github.com/gorilla/sessions"
)

var authModesAuthenticationGenerationMatches = backend.AuthenticatedSessionMatches
var authModesFrontPageSettingsReader = backend.ReadFrontPageSettings
var authModesFrontPageSiteNameReader = backend.ConfiguredSiteName
var authModesSiteRootAvailable = func() bool { return backend.SiteRootAvailable(runtimepaths.Current().StorageRoot) }
var authModesCookieConsentReader = cookie_consent.Read

// AuthModesResponse keeps the public auth bootstrap payload stable for typed frontend callers.
type AuthModesResponse struct {
	NeedsButton                         string   `json:"needs_button"`
	RegistrationEnabled                 bool     `json:"registration_enabled"`
	LoginRequiredForBrowse              bool     `json:"login_required_for_browse"`
	ShowLoginButton                     bool     `json:"show_login_button"`
	OnlyAdminCanLogin                   bool     `json:"only_admin_can_login"`
	SeparateFrontPage                   bool     `json:"separate_front_page"`
	DisplayIndexHTMLAtStartup           bool     `json:"display_index_html_at_startup"`
	FrontPageButtonSiteName             string   `json:"front_page_button_site_name"`
	ShowHomeButtonInTopBarOnWideScreens bool     `json:"show_home_button_in_top_bar_on_wide_screens"`
	CategoryFilterButtonWidthMode       string   `json:"category_filter_button_width_mode"`
	GuestUIEndpoints                    []string `json:"guest_ui_endpoints,omitempty"`

	// CookieConsent is the site's cookie banner setting; off unless an administrator enabled it.
	CookieConsent cookie_consent.Settings `json:"cookie_consent"`
}

// GetAuthModesHandler tallentaa käyttäjän roolin sessioon
func GetAuthModesHandler(response_writer http.ResponseWriter, request *http.Request) {
	response_writer.Header().Set("Cache-Control", "no-store")

	loginSettings, policyErr := backend.ReadLoginAccessSettings(request.Context(), backend.Db)
	if policyErr != nil {
		httpresponse.RespondWithError(response_writer, http.StatusServiceUnavailable, "authentication_policy_unavailable")
		return
	}
	fmt.Printf("\033[32mGetAuthModesHandler\033[0m\n")

	loginToBrowse, loginToBrowseErr := middlewares.CheckLoginToBrowse()
	if loginToBrowseErr != nil {
		log.Printf("\033[31mvirhe: login_to_browse fetch failed: %s\033[0m\n", loginToBrowseErr.Error())
		loginToBrowse = true
	}

	// 1. Tarkistetaan, onko käyttäjä kirjautunut
	userID, err := e_sessions.GetUserIDFromSession(request)
	if err != nil || userID <= 0 {
		if loginToBrowse {
			response_writer.Header().Set("Content-Type", "application/json; charset=utf-8")
			responseData := buildAuthModesResponse(request, "login", loginToBrowse, loginSettings)
			if encodeErr := json.NewEncoder(response_writer).Encode(responseData); encodeErr != nil {
				log.Printf("\033[31mvirhe: %s\033[0m\n", encodeErr.Error())
				httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error encoding auth modes")
			}
			return
		}

		// Jos käyttäjää ei ole kirjautunut, oletetaan guest (userID=1)
		userID = 1
	}

	// 2. Päätellään, tarvitaanko login- vai logout-painiketta (guest = userID=1)
	var buttonState string
	if userID == 1 {
		buttonState = "login"
	} else {
		session, sessionErr := e_sessions.GetOrCreateSession(response_writer, request)
		if sessionErr != nil {
			log.Printf("\033[31mvirhe: %s\033[0m\n", sessionErr.Error())
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "session lookup failed")
			return
		}
		userExists, existsErr := authModesAuthenticationGenerationMatches(request.Context(), backend.DbConfidential, session, userID)
		if existsErr != nil {
			log.Printf("\033[31mvirhe: authentication generation check failed for user %d: %s\033[0m\n", userID, existsErr.Error())
			httpresponse.RespondWithError(response_writer, http.StatusServiceUnavailable, "authentication state unavailable")
			return
		} else if !userExists {
			clearAuthSessionValues(session)
			if saveErr := e_sessions.Save(response_writer, request, session); saveErr != nil {
				httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "session save failed")
				return
			}

			response_writer.Header().Set("Content-Type", "application/json; charset=utf-8")
			responseData := buildAuthModesResponse(request, "login", loginToBrowse, loginSettings)
			if encodeErr := json.NewEncoder(response_writer).Encode(responseData); encodeErr != nil {
				log.Printf("\033[31mvirhe: %s\033[0m\n", encodeErr.Error())
				httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error encoding auth modes")
			}
			return
		}
		buttonState = "logout"
	}

	// If login becomes required while a guest session is still present, clear the
	// stale guest identity so downstream middleware treats the browser as anonymous.
	if userID == 1 && loginToBrowse {
		session, sessionErr := e_sessions.GetOrCreateSession(response_writer, request)
		if sessionErr != nil {
			log.Printf("\033[31mvirhe: %s\033[0m\n", sessionErr.Error())
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "session lookup failed")
			return
		}
		clearAuthSessionValues(session)
		if saveErr := e_sessions.Save(response_writer, request, session); saveErr != nil {
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "session save failed")
			return
		}

		response_writer.Header().Set("Content-Type", "application/json; charset=utf-8")
		responseData := buildAuthModesResponse(request, "login", loginToBrowse, loginSettings)
		if encodeErr := json.NewEncoder(response_writer).Encode(responseData); encodeErr != nil {
			log.Printf("\033[31mvirhe: %s\033[0m\n", encodeErr.Error())
			httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error encoding auth modes")
		}
		return
	}

	userRole, resolveErr := backend.ResolveUserRole(userID)
	if resolveErr != nil {
		log.Printf("\033[31mvirhe: role resolution failed for user %d: %s\033[0m\n", userID, resolveErr.Error())
		if userID == 1 {
			userRole = "guest"
		} else {
			userRole = "basic"
		}
	}

	// Tallennetaan rooli ja tarvittaessa user_id sessioon
	session, err := e_sessions.GetOrCreateSession(response_writer, request)
	if err != nil {
		log.Printf("\033[31mvirhe: %s\033[0m\n", err.Error())
		// Emme lopeta, mutta kerromme, että sessio ei ehkä toimi
	}
	if _, ok := session.Values["user_id"].(int); !ok {
		session.Values["user_id"] = userID
	}
	session.Values["user_role"] = userRole

	if err := e_sessions.Save(response_writer, request, session); err != nil {
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "session save failed")
		return
	}

	// 4. Palautetaan JSON-muotoinen vastaus (tarvittava painike)
	response_writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	responseData := buildAuthModesResponse(request, buttonState, loginToBrowse, loginSettings)
	if err := json.NewEncoder(response_writer).Encode(responseData); err != nil {
		log.Printf("\033[31mvirhe: %s\033[0m\n", err.Error())
		httpresponse.RespondWithError(response_writer, http.StatusInternalServerError, "error encoding auth modes")
		return
	}
}

// clearAuthSessionValues removes authenticated identity keys between a stale
// browser cookie and the next auth bootstrap response.
// It exists so every stale-session path clears the same session fields.
func clearAuthSessionValues(session *gorillaSessions.Session) {
	auth_generation.ClearIdentity(session)
}

// buildAuthModesResponse adds presentation switches equally to every bootstrap response.
// Optional settings use their own defaults independently of Home or authentication.
func buildAuthModesResponse(request *http.Request, button string, loginToBrowse bool, loginSettings backend.LoginAccessSettings) AuthModesResponse {
	response := AuthModesResponse{NeedsButton: button, RegistrationEnabled: middlewares.CheckRegistrationEnabled(),
		LoginRequiredForBrowse: loginToBrowse, ShowLoginButton: loginSettings.ShowLoginButton, OnlyAdminCanLogin: loginSettings.OnlyAdminCanLogin}
	mode, modeErr := readCategoryFilterButtonWidthMode(request.Context(), backend.Db)
	response.CategoryFilterButtonWidthMode = mode
	if modeErr != nil {
		log.Printf("[GetAuthModesHandler] category button width setting unavailable: %v", modeErr)
	}
	// An unreadable or invalid banner setting leaves the banner off; consent
	// for optional content is still asked where that content appears.
	cookieConsent, cookieErr := authModesCookieConsentReader(request.Context(), backend.Db)
	response.CookieConsent = cookieConsent
	if cookieErr != nil {
		log.Printf("[GetAuthModesHandler] cookie banner setting unavailable: %v", cookieErr)
	}
	if button == "login" {
		endpoints, err := readGuestUIEndpoints(request.Context(), backend.Db)
		if err != nil {
			log.Printf("\033[31merror: guest UI permissions unavailable: %v\033[0m", err)
		} else {
			response.GuestUIEndpoints = endpoints
		}
	}
	settings, err := authModesFrontPageSettingsReader(request.Context(), backend.Db)
	if err != nil {
		log.Printf("[GetAuthModesHandler] front page presentation settings unavailable: %v", err)
		return response
	}
	response.SeparateFrontPage = settings.SeparateFrontPage
	// Effective readiness avoids reloading a fallback SPA shell forever when the
	// operator has enabled the setting before placing a valid index.html.
	response.DisplayIndexHTMLAtStartup = settings.DisplayIndexHTMLAtStartup &&
		(!loginToBrowse || button == "logout") && authModesSiteRootAvailable()
	response.ShowHomeButtonInTopBarOnWideScreens = (response.SeparateFrontPage || response.DisplayIndexHTMLAtStartup) && settings.ShowHomeButtonInTopBarOnWideScreens
	if settings.FrontPageButtonShowsSiteName {
		response.FrontPageButtonSiteName = authModesFrontPageSiteNameReader(request.Context(), backend.Db)
	}
	return response
}
