// cookie_consent_settings.go
// Reads and checks the site's cookie banner setting (system_config cookie_consent_banner).
// Connects the settings table to the auth bootstrap, the sign-in page and generic setting writers.
// Keeps a missing, unreadable or invalid setting on the product default: banner off.
package cookie_consent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SettingKey names the system_config row. A missing row means the banner is off,
// so installations need no migration; an administrator adds the row to turn it on.
const SettingKey = "cookie_consent_banner"

// JSONValueType is the system_config value_type for JSON settings.
const JSONValueType = "5"

// MaxPrivacyNoticeURLLength bounds the link a site gives for its privacy notice.
const MaxPrivacyNoticeURLLength = 500

// MaxTextLength bounds one language's replacement banner text, in characters.
const MaxTextLength = 600

// maxTexts bounds how many languages one setting may carry.
const maxTexts = 16

var languageTagPattern = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

// httpsAddressPattern is the whole grammar for an outside address: an ASCII host
// name, an optional port and then a path, query or fragment. Both twins use the
// same pattern instead of their languages' URL parsers, which disagree on edges
// such as ports above 65535, user information and international host names.
var httpsAddressPattern = regexp.MustCompile(`^https://[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)*(:([0-9]{1,5}))?([/?#].*)?$`)

// Settings is the canonical setting every reader receives. The browser shows the
// banner only when Enabled is true; Texts replace the default banner text per
// interface language and fall back to the translated default for other languages.
type Settings struct {
	Enabled          bool              `json:"enabled"`
	PrivacyNoticeURL string            `json:"privacy_notice_url,omitempty"`
	Texts            map[string]string `json:"texts,omitempty"`
}

// stored keeps the written shape strict: unknown fields, a missing switch and
// null values are refused instead of being read as a default.
type stored struct {
	Enabled          *bool             `json:"enabled"`
	PrivacyNoticeURL *string           `json:"privacy_notice_url"`
	Texts            map[string]string `json:"texts"`
}

// Parse checks one stored JSON value and returns its canonical form. The value may
// arrive as bytes, a string or the decoded object a generic writer received.
func Parse(raw any) (Settings, error) {
	data, err := jsonBytes(raw)
	if err != nil {
		return Settings{}, err
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	var value stored
	if err := decoder.Decode(&value); err != nil {
		return Settings{}, fmt.Errorf("cookie banner setting is not a valid object: %w", err)
	}
	if decoder.More() {
		return Settings{}, errors.New("cookie banner setting has trailing data")
	}
	if value.Enabled == nil {
		return Settings{}, errors.New("cookie banner setting needs enabled true or false")
	}
	settings := Settings{Enabled: *value.Enabled}
	if value.PrivacyNoticeURL != nil {
		if !ValidPrivacyNoticeURL(*value.PrivacyNoticeURL) {
			return Settings{}, errors.New("privacy_notice_url must be a site path starting with / or an https address")
		}
		settings.PrivacyNoticeURL = *value.PrivacyNoticeURL
	}
	if settings.Enabled && settings.PrivacyNoticeURL == "" {
		return Settings{}, errors.New("an enabled cookie banner needs privacy_notice_url")
	}
	if len(value.Texts) > maxTexts {
		return Settings{}, fmt.Errorf("cookie banner setting has more than %d texts", maxTexts)
	}
	for language, text := range value.Texts {
		if !languageTagPattern.MatchString(language) {
			return Settings{}, fmt.Errorf("unknown language tag %q in texts", language)
		}
		if err := checkText(text); err != nil {
			return Settings{}, fmt.Errorf("text for %s: %w", language, err)
		}
		if settings.Texts == nil {
			settings.Texts = make(map[string]string, len(value.Texts))
		}
		settings.Texts[language] = text
	}
	return settings, nil
}

// ValidPrivacyNoticeURL accepts a path on the same site ("/system_about/4-...")
// or an https address. Its browser twin is isSafeCookieNoticeHref in
// frontend/core_components/cookie_consent/cookie_consent_site_settings.js; both
// answer testing/shared_contracts/cookie_consent_settings_examples.json.
func ValidPrivacyNoticeURL(value string) bool {
	if value == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > MaxPrivacyNoticeURLLength {
		return false
	}
	for _, character := range value {
		// U+FEFF is whitespace to the browser twin, so both refuse it.
		if unicode.IsSpace(character) || unicode.IsControl(character) || character == '\\' || character == '\ufeff' {
			return false
		}
	}
	if strings.HasPrefix(value, "/") {
		// "//host" would leave the site through a scheme-relative address.
		return !strings.HasPrefix(value, "//")
	}
	match := httpsAddressPattern.FindStringSubmatch(value)
	if match == nil {
		return false
	}
	if port := match[3]; port != "" {
		number, err := strconv.Atoi(port)
		return err == nil && number <= 65535
	}
	return true
}

// checkText keeps replacement copy to plain readable text; the browser inserts it
// as text, never as HTML, so the limits are about length and invisible characters.
func checkText(text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("text is empty")
	}
	if !utf8.ValidString(text) {
		return errors.New("text is not valid UTF-8")
	}
	if utf8.RuneCountInString(text) > MaxTextLength {
		return fmt.Errorf("text is longer than %d characters", MaxTextLength)
	}
	for _, character := range text {
		if unicode.IsControl(character) && character != '\n' {
			return errors.New("text contains control characters")
		}
	}
	return nil
}

// ValidateRow is the generic settings writers' check for this key.
func ValidateRow(row map[string]interface{}) error {
	if fmt.Sprint(row["value_type"]) != JSONValueType {
		return errors.New("cookie banner setting requires JSON value type 5")
	}
	_, err := Parse(row["json_value"])
	return err
}

// Read returns the effective setting. A missing row is the default (off) without
// an error; an unreadable or invalid row is also off, and the error says why.
func Read(ctx context.Context, db *sql.DB) (Settings, error) {
	if db == nil {
		return Settings{}, errors.New("settings database unavailable")
	}
	var valueType sql.NullInt64
	var raw []byte
	err := db.QueryRowContext(ctx, `SELECT value_type, json_value FROM system_config WHERE key = $1`, SettingKey).Scan(&valueType, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	if !valueType.Valid || fmt.Sprint(valueType.Int64) != JSONValueType || raw == nil {
		return Settings{}, errors.New("cookie banner setting is not a JSON setting")
	}
	settings, err := Parse(raw)
	if err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func jsonBytes(raw any) ([]byte, error) {
	switch value := raw.(type) {
	case nil:
		return nil, errors.New("cookie banner setting is empty")
	case []byte:
		return value, nil
	case json.RawMessage:
		return value, nil
	case string:
		return []byte(value), nil
	default:
		return json.Marshal(value)
	}
}
