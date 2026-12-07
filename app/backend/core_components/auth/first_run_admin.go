// first_run_admin.go
// Creates the first login-ready administrator from a one-time browser form.
// Bridges the server-owned first-run flag, restricted credentials, and admin membership in one transaction.
// Exists so a fresh Easelect/Filterest install never ships reusable administrator credentials.
package auth

import (
	"bytes"
	"context"
	"crypto/subtle"
	"database/sql"
	backend "easelect/backend/core_components"
	"easelect/backend/core_components/auth/credentials"
	frontendassets "easelect/backend/core_components/frontend_assets"
	"easelect/backend/core_components/httpresponse"
	"easelect/backend/core_components/logging"
	e_sessions "easelect/backend/core_components/sessions"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	firstRunConfigKey                = credentials.FirstRunSetupConfigKey
	installationEnvironmentConfigKey = "installation_environment"
	siteNameConfigKey                = "site_name"
	firstRunCreationSpec             = "first-run administrator browser setup"
	maximumSiteName                  = 100
)

var (
	errFirstRunClosed        = errors.New("first-run administrator setup is closed")
	errFirstRunUsernameTaken = errors.New("first-run administrator username is already in use")
	errFirstRunEmailTaken    = errors.New("first-run administrator email is already in use")
	firstRunPendingReader    = IsFirstRunAdminSetupPending
)

type firstRunAdminInput struct {
	SiteName           string
	Username           string
	DisplayName        string
	NamesMayEqual      string
	Email              string
	Password           string
	ConfirmPassword    string
	Environment        string
	VerificationMethod string
	FixedPIN           string
	ConfirmFixedPIN    string
	TOTPCode           string
	TOTPSecret         string
}

type firstRunAdminErrors struct {
	SiteName     string
	Username     string
	DisplayName  string
	NameChoice   string
	Email        string
	Password     string
	Environment  string
	Verification string
	Factor       string
	General      string
}

// FirstRunAdminHandler serves and submits the one-time administrator form.
// It remains public only while the database says setup is pending and no login-ready admin exists.
func FirstRunAdminHandler(w http.ResponseWriter, r *http.Request) {
	pending, err := firstRunPendingReader(r.Context(), backend.Db)
	if err != nil {
		logging.Errorf("[FirstRunAdminHandler] first-run state check failed: %v", err)
		httpresponse.RespondWithError(w, http.StatusServiceUnavailable, "First-run setup is unavailable")
		return
	}
	if !pending {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	ensureFirstRunAccessCode()
	frontendassets.SetShellNoStoreHeaders(w)

	switch r.Method {
	case http.MethodGet:
		input := firstRunAdminInput{Username: credentials.SuggestedAdministratorLoginName(), NamesMayEqual: "true"}
		if backend.DbAdmin == nil {
			respondAuthPageFailure(w, r, true)
			return
		}
		if err := backend.DbAdmin.QueryRowContext(r.Context(), `SELECT public.app_next_admin_display_name('admin',ARRAY[$1]::text[])`, input.Username).Scan(&input.DisplayName); err != nil {
			respondAuthPageFailure(w, r, true)
			return
		}
		showFirstRunAdminForm(w, r, input, firstRunAdminErrors{}, http.StatusOK)
	case http.MethodPost:
		handleFirstRunAdminPost(w, r)

	}
}

func handleFirstRunAdminPost(w http.ResponseWriter, r *http.Request) {
	if !firstRunSameOrigin(r) {
		httpresponse.RespondWithError(w, http.StatusForbidden, "forbidden")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		httpresponse.RespondWithError(w, http.StatusBadRequest, "form processing failed")
		return
	}
	if !requireFirstRunCode(w, r) {
		return
	}

	input := firstRunAdminInput{
		SiteName:           strings.TrimSpace(r.FormValue("site_name")),
		Username:           strings.TrimSpace(r.FormValue("username")),
		DisplayName:        strings.TrimSpace(r.FormValue("display_name")),
		NamesMayEqual:      r.FormValue("display_name_may_equal_login_name"),
		Email:              strings.TrimSpace(r.FormValue("email")),
		Password:           r.FormValue("password"),
		ConfirmPassword:    r.FormValue("confirm_password"),
		Environment:        strings.ToLower(strings.TrimSpace(r.FormValue("installation_environment"))),
		VerificationMethod: strings.ToLower(strings.TrimSpace(r.FormValue("verification_method"))),
		FixedPIN:           strings.TrimSpace(r.FormValue("fixed_pin")),
		ConfirmFixedPIN:    strings.TrimSpace(r.FormValue("confirm_fixed_pin")),
		TOTPCode:           strings.TrimSpace(r.FormValue("totp_code")),
	}

	session, err := e_sessions.GetOrCreateSession(w, r)
	if err != nil {
		showFirstRunAdminForm(w, r, input, firstRunAdminErrors{General: "session_error"}, http.StatusInternalServerError)
		return
	}
	postedToken := r.PostForm.Get("csrf_token")
	sessionToken, _ := session.Values["csrf_token"].(string)
	if postedToken == "" || sessionToken == "" || subtle.ConstantTimeCompare([]byte(postedToken), []byte(sessionToken)) != 1 {
		httpresponse.RespondWithError(w, http.StatusForbidden, "csrf_token_invalid")
		return
	}
	input.TOTPSecret, _ = session.Values["first_run_totp_secret"].(string)

	validationErrors := validateFirstRunAdminInput(input)
	if validationErrors != (firstRunAdminErrors{}) {
		showFirstRunAdminForm(w, r, input, validationErrors, http.StatusBadRequest)
		return
	}

	if err = createFirstRunAdmin(r.Context(), backend.Db, input); err != nil {
		switch {
		case errors.Is(err, errFirstRunClosed):
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		case errors.Is(err, errFirstRunUsernameTaken):
			showFirstRunAdminForm(w, r, input, firstRunAdminErrors{Username: "login_name_exists"}, http.StatusConflict)
		case errors.Is(err, errFirstRunEmailTaken):
			showFirstRunAdminForm(w, r, input, firstRunAdminErrors{Email: "email_exists"}, http.StatusConflict)
		default:
			if refusal := httpresponse.AccountNameRefusal(err); refusal != nil {
				errs := firstRunAdminErrors{DisplayName: refusal.LangKey}
				if refusal.LangKey == "login_name_exists" || refusal.LangKey == "login_name_reserved" || refusal.LangKey == "login_name_invalid" {
					errs = firstRunAdminErrors{Username: refusal.LangKey}
				}
				showFirstRunAdminForm(w, r, input, errs, refusal.Status)
				return
			}
			logging.Errorf("[FirstRunAdminHandler] administrator creation failed")
			showFirstRunAdminForm(w, r, input, firstRunAdminErrors{General: "first_run_admin_creation_failed"}, http.StatusInternalServerError)
		}
		return
	}

	delete(session.Values, "first_run_totp_secret")
	if err = e_sessions.Save(w, r, session); err != nil {
		httpresponse.RespondWithError(w, http.StatusInternalServerError, "session_error")
		return
	}

	http.Redirect(w, r, "/login?first-run-complete=1", http.StatusSeeOther)
}

// Existing pre-session CSRF tokens and SameSite=Lax cookies remain mandatory.
// Reject explicit foreign browser origins too; scripts without browser metadata
// still need the setup code, session cookie and CSRF token.
func firstRunSameOrigin(r *http.Request) bool {
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	source := r.Header.Get("Origin")
	if source == "" {
		source = r.Header.Get("Referer")
	}
	if source == "" {
		return true
	}
	origin, err := url.Parse(source)
	return err == nil && origin.User == nil && (origin.Scheme == "https" || origin.Scheme == "http") && strings.EqualFold(origin.Host, r.Host)
}

func validateFirstRunAdminInput(input firstRunAdminInput) firstRunAdminErrors {
	var validation firstRunAdminErrors
	if input.NamesMayEqual != "true" && input.NamesMayEqual != "false" {
		validation.NameChoice = "first_run_name_choice_invalid"
	}
	if input.DisplayName != "" && strings.EqualFold(strings.TrimSpace(input.DisplayName), strings.TrimSpace(input.Username)) {
		validation.DisplayName = "error_admin_display_name_equals_login_name"
	}
	if !isValidFirstRunSiteName(input.SiteName) {
		validation.SiteName = "first_run_site_name_invalid"
	}
	switch input.Environment {
	case "dev", "test", "qa", "prod":
	default:
		validation.Environment = "first_run_environment_invalid"
	}
	method, methodErr := parseLoginVerificationMethod(input.VerificationMethod)
	if methodErr != nil {
		validation.Verification = "first_run_verification_invalid"
	} else {
		switch method {
		case verificationFixedPIN:
			if !isValidFixedPIN(input.FixedPIN) {
				validation.Factor = "first_run_fixed_pin_invalid"
			} else if input.FixedPIN != input.ConfirmFixedPIN {
				validation.Factor = "first_run_fixed_pin_mismatch"
			}
		case verificationTOTP:
			if input.TOTPSecret == "" || !verifyTOTPAt(input.TOTPSecret, input.TOTPCode, time.Now()) {
				validation.Factor = "first_run_totp_invalid"
			}
		case verificationEmail:
			if !isPostmarkDeliveryConfiguredForAuth() || firstConfiguredAuthEnv("EMAIL_FROM_ADDRESS", "POSTMARK_FROM_ADDRESS") == "" {
				validation.Factor = "first_run_postmark_required"
			}
		}
	}
	if credentials.ValidateAdministratorUsername(input.Username) != nil {
		validation.Username = "first_run_username_invalid"
	}
	if credentials.ValidateAdministratorEmail(input.Email) != nil {
		validation.Email = "first_run_email_invalid"
	}
	// The shared administrator password policy counts characters rather than bytes, which is what the
	// translated "12-128 characters" message has always promised, and refuses what bcrypt cannot hash.
	if credentials.ValidatePassword(input.Password) != nil {
		validation.Password = "first_run_password_invalid"
	} else if input.Password != input.ConfirmPassword {
		validation.Password = "first_run_password_mismatch"
	}
	return validation
}

func isValidFirstRunSiteName(siteName string) bool {
	if siteName != strings.TrimSpace(siteName) {
		return false
	}
	runeCount := utf8.RuneCountInString(siteName)
	if runeCount < 1 || runeCount > maximumSiteName {
		return false
	}
	for _, value := range siteName {
		if unicode.IsControl(value) {
			return false
		}
	}
	return true
}

// IsFirstRunAdminSetupPending fails closed unless both required conditions hold.
// "No login-ready admin" is the credentials package's shared definition, so an API-only
// automation account cannot close the form before a person has an administrator to sign in with.
func IsFirstRunAdminSetupPending(ctx context.Context, db *sql.DB) (bool, error) {
	if db == nil {
		return false, errors.New("database is not initialized")
	}
	var pending bool
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(boolean_value, FALSE)
		       AND NOT EXISTS (
				SELECT 1`+credentials.LoginReadyAdministratorSource()+`
			)
		FROM system_config
		WHERE key = $1
	`, firstRunConfigKey).Scan(&pending)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return pending, err
}

// createFirstRunAdmin serializes concurrent attempts by locking the first-run row.
// Every account, credential, permission, and flag change shares one transaction.
// The account itself is written by the shared administrator definition in the credentials
// package, so the browser form and the operator recovery command create the same thing, and an
// existing login-ready administrator is recognized by that package's definition as well.
func createFirstRunAdmin(ctx context.Context, db *sql.DB, input firstRunAdminInput) error {
	method, err := parseLoginVerificationMethod(input.VerificationMethod)
	if err != nil {
		return err
	}
	var totpSecret string
	if method == verificationTOTP {
		totpSecret = normalizeTOTPSecret(input.TOTPSecret)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var firstRun bool
	if err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(boolean_value, FALSE)
		FROM system_config
		WHERE key = $1
		FOR UPDATE
	`, firstRunConfigKey).Scan(&firstRun); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errFirstRunClosed
		}
		return err
	}
	if !firstRun {
		return errFirstRunClosed
	}

	var existing int
	err = tx.QueryRowContext(ctx, `SELECT 1`+credentials.LoginReadyAdministratorSource()+` LIMIT 1`).Scan(&existing)
	if err == nil {
		return errFirstRunClosed
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	result, err := tx.ExecContext(ctx, `
		UPDATE system_config
		SET text_value = $1,
		    json_value = jsonb_build_object('value', $1::text),
		    updated = NOW()
		WHERE key = $2
	`, input.Environment, installationEnvironmentConfigKey)
	if err != nil {
		return err
	}
	if rows, rowsErr := result.RowsAffected(); rowsErr != nil || rows != 1 {
		if rowsErr != nil {
			return rowsErr
		}
		return errors.New("installation environment config is unavailable")
	}

	result, err = tx.ExecContext(ctx, `
		UPDATE system_config
		SET text_value = $1,
		    json_value = jsonb_build_object('value', $1::text),
		    updated = NOW()
		WHERE key = $2
	`, input.SiteName, siteNameConfigKey)
	if err != nil {
		return err
	}
	if rows, rowsErr := result.RowsAffected(); rowsErr != nil || rows != 1 {
		if rowsErr != nil {
			return rowsErr
		}
		return errors.New("site name config is unavailable")
	}

	if input.NamesMayEqual != "true" && input.NamesMayEqual != "false" {
		return errors.New("invalid account name choice")
	}
	result, err = tx.ExecContext(ctx, `UPDATE system_config
        SET boolean_value=$1, json_value=jsonb_build_object('value',$1::boolean), updated=NOW()
        WHERE key='display_name_may_equal_login_name'`, input.NamesMayEqual == "true")
	if err != nil {
		return err
	}
	if rows, rowsErr := result.RowsAffected(); rowsErr != nil || rows != 1 {
		if rowsErr != nil {
			return rowsErr
		}
		return errors.New("account name setting is unavailable")
	}

	if _, err = credentials.CreateAdministratorAccount(ctx, tx, credentials.AdministratorAccountInput{
		LoginName:          input.Username,
		DisplayName:        input.DisplayName,
		Email:              input.Email,
		Password:           input.Password,
		VerificationMethod: credentials.VerificationMethod(method),
		FixedPIN:           input.FixedPIN,
		TOTPSecret:         totpSecret,
		CreationSpec:       firstRunCreationSpec,
	}); err != nil {
		switch {
		case errors.Is(err, credentials.ErrAdministratorUsernameTaken):
			return errFirstRunUsernameTaken
		case errors.Is(err, credentials.ErrAdministratorEmailTaken):
			return errFirstRunEmailTaken
		default:
			return err
		}
	}

	result, err = tx.ExecContext(ctx, `
		UPDATE system_config
		SET boolean_value = FALSE,
		    json_value = jsonb_set(COALESCE(json_value, '{}'::jsonb), '{value}', 'false'::jsonb, TRUE),
		    updated = NOW()
		WHERE key = $1 AND boolean_value IS TRUE
	`, firstRunConfigKey)
	if err != nil {
		return err
	}
	if rows, rowsErr := result.RowsAffected(); rowsErr != nil || rows != 1 {
		if rowsErr != nil {
			return rowsErr
		}
		return errFirstRunClosed
	}

	return tx.Commit()
}

func showFirstRunAdminForm(w http.ResponseWriter, r *http.Request, input firstRunAdminInput, errs firstRunAdminErrors, status int) {
	frontendassets.SetShellNoStoreHeaders(w)
	session, err := e_sessions.GetOrCreateSession(w, r)
	if err != nil {
		logging.Errorf("[showFirstRunAdminForm] session get failed: %v, resetting", err)
		session = e_sessions.NewSessionWithCookieOptions()
	}

	// Every rendered form gets a fresh factor and CSRF binding. The signed
	// session cookie binds them together; POST never accepts a submitted secret.
	// A visitor cannot transfer their displayed key into another visitor's form.
	csrfToken := uuid.NewString()
	totpSecret, err := generateTOTPSecret()
	if err != nil {
		respondAuthPageFailure(w, r, true)
		return
	}
	session.Values["csrf_token"] = csrfToken
	session.Values["first_run_totp_secret"] = totpSecret
	if err = e_sessions.Save(w, r, session); err != nil {
		respondAuthPageFailure(w, r, true)
		return
	}

	tmpl, err := template.ParseFiles(filepath.Join(frontend_dir, "templates", "first_run_admin.html"))
	if err != nil {
		logging.Errorf("[showFirstRunAdminForm] template load failed: %v", err)
		respondAuthPageFailure(w, r, true)
		return
	}
	if input.Environment == "" {
		if isExplicitDevEnvironment() {
			input.Environment = "dev"
		} else {
			input.Environment = "prod"
		}
	}
	if input.VerificationMethod == "" {
		input.VerificationMethod = string(verificationNone)
	}
	initialSection := "settings"
	if errs.SiteName != "" || errs.DisplayName != "" || errs.Username != "" || errs.Email != "" || errs.Password != "" || errs.General != "" {
		initialSection = "credentials"
	}
	faviconSiteName := input.SiteName
	if faviconSiteName == "" {
		faviconSiteName = resolveLoginSiteName(r)
	}
	shellPage := frontendassets.NewShellPageData(r)
	// First Run always returns a document; it has no SPA fragment renderer.
	shellPage.StandalonePage = true
	data := struct {
		frontendassets.ShellPageData
		FirstRunSiteName   string
		Username           string
		DisplayName        string
		NamesMayEqual      string
		DisplayNameErr     string
		NameChoiceErr      string
		Email              string
		Environment        string
		VerificationMethod string
		TOTPSecret         string
		InitialSection     string
		frontendassets.SiteFaviconData
		SiteNameErr     string
		UsernameErr     string
		EmailErr        string
		PasswordErr     string
		EnvironmentErr  string
		VerificationErr string
		FactorErr       string
		GeneralErr      string
		CSRFToken       string
	}{
		ShellPageData:    shellPage,
		FirstRunSiteName: input.SiteName, Username: input.Username, Email: input.Email,
		DisplayName: input.DisplayName, NamesMayEqual: input.NamesMayEqual, DisplayNameErr: errs.DisplayName, NameChoiceErr: errs.NameChoice,
		Environment: input.Environment, VerificationMethod: input.VerificationMethod,
		TOTPSecret: totpSecret, InitialSection: initialSection,
		SiteFaviconData: frontendassets.NewSiteFaviconData(frontend_dir, faviconSiteName, configuredFaviconReader(r.Context(), backend.Db)),
		SiteNameErr:     errs.SiteName, UsernameErr: errs.Username, EmailErr: errs.Email,
		PasswordErr: errs.Password, EnvironmentErr: errs.Environment,
		VerificationErr: errs.Verification, FactorErr: errs.Factor, GeneralErr: errs.General,
		CSRFToken: csrfToken,
	}
	var rendered bytes.Buffer
	if err = tmpl.Execute(&rendered, data); err != nil {
		logging.Errorf("[showFirstRunAdminForm] template execution failed: %v", err)
		respondAuthPageFailure(w, r, true)
		return
	}
	w.WriteHeader(status)
	_, _ = w.Write(rendered.Bytes())
}
