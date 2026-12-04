// login_credential_handler.go
// Handles the two-step JSON and legacy form login flows for authentication requests.
// Bridges credential checks, OTP delivery, and session creation for login requests.
// Exists to keep login entry-point branching and authentication handoff in one handler.

package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"easelect/backend/core_components/auth_generation"
	"easelect/backend/core_components/email"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/logging"
	"easelect/backend/core_components/otp"
	e_sessions "easelect/backend/core_components/sessions"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
)

func LoginAPIHandler(w http.ResponseWriter, r *http.Request) {

	// AJAX JSON flow (two-step OTP login) is the only supported sign-in path.
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "application/json") {
		handleLoginJSON(w, r)
		return
	}
	// The legacy form-POST login is removed. It used to remain reachable in
	// explicit development mode, where it authenticated through a separate and
	// weaker code path. Development now behaves exactly like production here.
	respondLegacyFormLoginDisabled(w)
}

// respondLegacyFormLoginDisabled answers a non-JSON sign-in attempt with the
// same refusal production has always returned, in every environment.
func respondLegacyFormLoginDisabled(w http.ResponseWriter) {
	log.Println("legacy form login is disabled in every environment 🔒")
	httpresponse.RespondWithError(w, http.StatusForbidden, "legacy_form_login_disabled")
}

// loginJSONRequest is the JSON body for the AJAX login flow.
type loginJSONRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	Fingerprint string `json:"fingerprint"`
	CSRFToken   string `json:"csrf_token"`
	OTPCode     string `json:"otp_code"`
}

// handleLoginJSON handles the AJAX 2-step login:
//   - Phase 1 (otp_code empty): verify credentials → send OTP → respond {otp_required}
//   - Phase 2 (otp_code present): verify OTP → authenticate → respond {authenticated}
func handleLoginJSON(w http.ResponseWriter, r *http.Request) {
	releaseLoginIP, blocked := beginFailedLoginAttempt(w, r)
	if blocked {
		respondLoginWait(w, loginFailureRetryAfter(getClientIP(r)))
		return
	}
	defer releaseLoginIP()

	var req loginJSONRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "invalid_request_body"})
		return
	}

	// Session & CSRF
	session, err := e_sessions.GetOrCreateSession(w, r)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
		return
	}

	sessionToken, _ := session.Values["csrf_token"].(string)
	if req.CSRFToken == "" || sessionToken == "" || req.CSRFToken != sessionToken {
		respondJSON(w, http.StatusForbidden, map[string]interface{}{"error": "csrf_token_invalid"})
		return
	}

	// Phase 2: OTP verification
	if req.OTPCode != "" {
		handleLoginOTPVerify(w, r, session, req)
		return
	}

	// Phase 1: Credential verification → send OTP
	handleLoginCredentials(w, r, session, req)
}

// handleLoginCredentials verifies username+password and follows the user's configured factor.
func handleLoginCredentials(w http.ResponseWriter, r *http.Request, session *sessions.Session, req loginJSONRequest) {
	if req.Username == "" || req.Password == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "username_and_password_required"})
		return
	}

	// One confidential snapshot; public columns are limited to id and enabled.
	userID, enabled, verification, err := lookupLoginCredentials(req.Username)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logging.Errorf("[login-json] credential lookup failed")
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "internal_error"})
		return
	}
	hash := verification.PasswordHash
	if errors.Is(err, sql.ErrNoRows) || !enabled {
		hash = dummyLoginPasswordHash
	}
	compareErr := compareLoginPassword([]byte(hash), []byte(req.Password))
	if err == nil && enabled && compareErr != nil && !errors.Is(compareErr, bcrypt.ErrMismatchedHashAndPassword) {
		logging.Errorf("[login-json] stored password hash invalid for user id=%d", userID)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "internal_error"})
		return
	}
	if err != nil || !enabled || compareErr != nil {
		recordLoginFailure(getClientIP(r))
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": "wrong_credentials"})
		return
	}
	if !enforceLoginAccess(w, r, session, userID) {
		return
	}
	if verification.APIOnly && !auth_generation.AutomationAPIRequest(r, "/api/login") {
		respondJSON(w, http.StatusForbidden, map[string]interface{}{"error": "automation_api_channel_required"})
		return
	}
	log.Printf("[login-json] credentials OK for user id=%d 🔑", userID)

	switch verification.Method {
	case verificationNone:
		completeLoginJSON(w, r, session, userID, req.Fingerprint, verification.AuthenticationGeneration, verification.APIOnly)
		return
	case verificationFixedPIN, verificationTOTP:
		setPendingLoginState(session, userID, req.Fingerprint, verification.AuthenticationGeneration)
		if err = e_sessions.Save(w, r, session); err != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
			return
		}
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"otp_required":        true,
			"verification_method": string(verification.Method),
		})
		return
	case verificationEmail:
		// Continue below through the rate-limited email challenge pipeline.
	default:
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "verification_method_unavailable"})
		return
	}

	// Email verification: generate and send a rate-limited one-time code.
	reservation, err := otp.ReserveSend(userID, otp.ProfileLogin)
	if err != nil {
		logging.Errorf("[login-json] rate limit check error: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "internal_error"})
		return
	}
	if !reservation.Allowed {
		respondJSON(w, http.StatusTooManyRequests, map[string]interface{}{
			"error": "too_many_otp_requests",
		})
		return
	}

	if verification.Email == "" {
		logging.Errorf("[login-json] no email configured for user %d", userID)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "email_not_found"})
		return
	}

	// Create OTP (5 minutes TTL)
	code, err := otp.CreateOTP(userID, otp.ProfileLogin, verification.Email)
	if err != nil {
		logging.Errorf("[login-json] OTP creation failed: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "otp_creation_failed"})
		return
	}

	// Send OTP email
	formattedCode := otp.FormatCode(code)
	if err = email.SendOTPEmail(verification.Email, formattedCode, "login"); err != nil {
		logging.Errorf("[login-json] email send failed: %v", err)
		if revokeErr := otp.RevokeOTP(userID, otp.ProfileLogin, code); revokeErr != nil {
			logging.Errorf("[login-json] failed to revoke undelivered OTP: %v", revokeErr)
		}
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "email_send_failed"})
		return
	}

	setPendingLoginState(session, userID, req.Fingerprint, verification.AuthenticationGeneration)
	if err = e_sessions.Save(w, r, session); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"otp_required":        true,
		"verification_method": string(verificationEmail),
		"masked_email":        maskEmail(verification.Email),
	})
}

// handleLoginOTPVerify checks the OTP code and authenticates the session.
func handleLoginOTPVerify(w http.ResponseWriter, r *http.Request, session *sessions.Session, req loginJSONRequest) {
	userID, ok := session.Values["otp_pending_user_id"].(int)
	if !ok || userID == 0 {
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": "no_pending_otp"})
		return
	}
	// The password step ends ten minutes after it began. Its start time is signed
	// into the session and checked here on the server.
	if !pendingLoginStateCurrent(session, signInNow()) {
		clearPendingLoginState(session)
		if saveErr := e_sessions.Save(w, r, session); saveErr != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
			return
		}
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": "no_pending_otp"})
		return
	}
	if !enforceLoginAccess(w, r, session, userID) {
		return
	}
	fingerprint, _ := session.Values["otp_pending_fingerprint"].(string)

	verificationRecord, err := loadLoginVerificationRecord(userID)
	if err != nil {
		logging.Errorf("[login-json] failed to load pending verification for user %d: %v", userID, err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "verification_method_unavailable"})
		return
	}
	if verificationRecord.APIOnly && !auth_generation.AutomationAPIRequest(r, "/api/login") {
		respondJSON(w, http.StatusForbidden, map[string]interface{}{"error": "automation_api_channel_required"})
		return
	}
	pendingGeneration, generationOK := session.Values["otp_pending_authentication_generation"].(int64)
	if !generationOK || pendingGeneration != verificationRecord.AuthenticationGeneration {
		clearPendingLoginState(session)
		if saveErr := e_sessions.Save(w, r, session); saveErr != nil {
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
			return
		}
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": "credentials_changed"})
		return
	}

	verified := false
	attemptsRemaining := -1
	recordFactorFailure := false
	switch verificationRecord.Method {
	case verificationFixedPIN, verificationTOTP:
		if verificationRecord.Method == verificationFixedPIN {
			if _, hashErr := bcrypt.Cost([]byte(verificationRecord.PINHash)); hashErr != nil {
				logging.Errorf("[login-json] stored fixed PIN hash is invalid for user %d: %v", userID, hashErr)
				respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "verification_method_unavailable"})
				return
			}
		} else if _, secretErr := totpCodeForCounter(verificationRecord.TOTPSecret, uint64(time.Now().Unix()/totpPeriod)); secretErr != nil {
			logging.Errorf("[login-json] stored TOTP secret is invalid for user %d: %v", userID, secretErr)
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "verification_method_unavailable"})
			return
		}
		// Rejected codes are counted per account on the server, across every
		// session and password step, and recorded before the code is checked.
		reservation, reserveErr := loginFactorAttempts.reserve(r.Context(), userID, pendingGeneration)
		if errors.Is(reserveErr, errLoginFactorGenerationChanged) {
			clearPendingLoginState(session)
			if saveErr := e_sessions.Save(w, r, session); saveErr != nil {
				respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
				return
			}
			respondJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": "credentials_changed"})
			return
		}
		if reserveErr != nil {
			logging.Errorf("[login-json] sign-in code attempt could not be recorded for user %d: %v", userID, reserveErr)
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "verification_method_unavailable"})
			return
		}
		if !reservation.allowed {
			respondLoginWait(w, reservation.retryAfter)
			return
		}
		verified = checkLoginFactorCode(verificationRecord, req.OTPCode)
		if verified {
			clearLoginFactorFailures(userID, pendingGeneration)
		}
		attemptsRemaining = reservation.attemptsLeft
		recordFactorFailure = !verified
	case verificationEmail:
		verification, err := otp.VerifyOTP(userID, otp.ProfileLogin, req.OTPCode)
		if err != nil {
			logging.Errorf("[login-json] OTP verify error: %v", err)
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "otp_verify_error"})
			return
		}
		verified = verification.IsVerified()
		attemptsRemaining = verification.AttemptsRemaining
		recordFactorFailure = verification.Status == otp.VerificationInvalid ||
			verification.Status == otp.VerificationAttemptsExhausted
	case verificationNone:
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{"error": "no_pending_otp"})
		return
	}
	if !verified {
		if recordFactorFailure {
			recordLoginFailure(getClientIP(r))
		}
		if attemptsRemaining == 0 {
			clearPendingLoginState(session)
		}
		if verificationRecord.Method != verificationEmail {
			if saveErr := e_sessions.Save(w, r, session); saveErr != nil {
				respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
				return
			}
		}
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
			"error":              "wrong_otp",
			"attempts_remaining": attemptsRemaining,
		})
		return
	}

	// Clean up pending values
	clearPendingLoginState(session)

	completeLoginJSON(w, r, session, userID, fingerprint, pendingGeneration, verificationRecord.APIOnly)
}

// completeLoginJSON regenerates and persists an authenticated session after all configured checks pass.
func completeLoginJSON(w http.ResponseWriter, r *http.Request, session *sessions.Session, userID int, fingerprint string, authenticationGeneration int64, apiOnly bool) {
	if !enforceLoginAccess(w, r, session, userID) {
		return
	}
	session.Options.MaxAge = -1
	_ = e_sessions.Save(w, r, session)
	session, err := e_sessions.GetOrCreateSession(w, r)
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
		return
	}
	session.Options = e_sessions.SessionCookieOptions()

	if err = setAuthenticatedSessionIdentityAtGeneration(session, userID, authenticationGeneration); err != nil {
		logging.Errorf("[login-json] session identity setup failed for user %d: %v", userID, err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
		return
	}

	delete(session.Values, auth_generation.AutomationSessionKey)
	if apiOnly {
		session.Values[auth_generation.AutomationSessionKey] = true
	}

	// Device ID
	deviceCookie, err := r.Cookie(e_sessions.DeviceIDCookieName())
	var deviceID string
	if err != nil || deviceCookie.Value == "" {
		deviceID = uuid.NewString()
	} else {
		deviceID = deviceCookie.Value
	}
	session.Values["device_id"] = deviceID

	// Fingerprint. Every environment requires a real browser fingerprint.
	// Development used to substitute a fixed placeholder here, which produced an
	// authenticated session whose device binding matched every other such
	// session, so the pipeline fingerprint stage could not tell them apart.
	if fingerprint == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "fingerprint_required"})
		return
	}
	hmacFP := HMACFingerprint(fingerprint)
	session.Values["fingerprint_hash"] = hmacFP

	// Cookies
	e_sessions.SetFingerprintCookie(w, hmacFP)
	e_sessions.SetDeviceIDCookie(w, deviceID)

	// Save session
	if err = e_sessions.Save(w, r, session); err != nil {
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{"error": "session_error"})
		return
	}

	// The address's failure window is not cleared here; it expires with time, so
	// it counts the same however many accounts sign in from that address.
	log.Printf("[login-json] user id=%d authenticated successfully 🎉", userID)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"authenticated": true,
		"user_id":       userID,
		"redirect":      "/",
	})
}

// setPendingLoginState remembers who passed the password step and when. Rejected
// codes are counted per account on the server.
func setPendingLoginState(session *sessions.Session, userID int, fingerprint string, authenticationGeneration int64) {
	delete(session.Values, "otp_pending_attempts")
	session.Values["otp_pending_user_id"] = userID
	session.Values["otp_pending_fingerprint"] = fingerprint
	session.Values["otp_pending_authentication_generation"] = authenticationGeneration
	session.Values["otp_pending_created_at"] = signInNow().Unix()
}

func clearPendingLoginState(session *sessions.Session) {
	delete(session.Values, "otp_pending_user_id")
	delete(session.Values, "otp_pending_fingerprint")
	// A key that earlier releases wrote.
	delete(session.Values, "otp_pending_attempts")
	delete(session.Values, "otp_pending_authentication_generation")
	delete(session.Values, "otp_pending_created_at")
}

// pendingLoginStateCurrent accepts a password step for ten minutes. A session
// without a start time comes from an earlier release and must sign in again.
func pendingLoginStateCurrent(session *sessions.Session, now time.Time) bool {
	createdAt, ok := session.Values["otp_pending_created_at"].(int64)
	if !ok {
		return false
	}
	age := now.Sub(time.Unix(createdAt, 0))
	// A minute of tolerance covers clock differences between processes.
	return age > -time.Minute && age < loginPendingFactorLifetime
}

// clearLoginFactorFailures forgives the account's rejected codes after a correct
// one. It has its own deadline so a client that disconnects cannot prevent it;
// if it still fails, the failures only expire later, which is the safe side.
func clearLoginFactorFailures(userID int, generation int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := loginFactorAttempts.clear(ctx, userID, generation); err != nil {
		logging.Errorf("[login-json] sign-in code failures could not be cleared for user %d: %v", userID, err)
	}
}

// respondJSON writes a JSON response with the given status code.
func respondJSON(w http.ResponseWriter, status int, data map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// maskEmail masks an email for display: "user@example.com" → "u***@e***.com"
func maskEmail(addr string) string {
	parts := strings.SplitN(addr, "@", 2)
	if len(parts) != 2 {
		return "***"
	}
	local := parts[0]
	domain := parts[1]
	if len(local) > 1 {
		local = string(local[0]) + "***"
	}
	dotIdx := strings.LastIndex(domain, ".")
	if dotIdx > 1 {
		domain = string(domain[0]) + "***" + domain[dotIdx:]
	}
	return local + "@" + domain
}
