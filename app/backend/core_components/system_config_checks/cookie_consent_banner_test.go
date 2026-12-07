// cookie_consent_banner_test.go
// Verifies that generic settings writers check the cookie banner setting before saving it.
// Connects inserts, updates and partial upserts with the shared cookie_consent parser.
// Refuses an unusable banner setting with the shared save-failed refusal.
package system_config_checks

import (
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"easelect/backend/core_components/cookie_consent"
	"easelect/backend/core_components/dbutils/queryfixture"
	"easelect/backend/core_components/httpresponse"
)

func TestCookieConsentBannerSettingOnGenericWrites(t *testing.T) {
	valid := map[string]interface{}{"enabled": true, "privacy_notice_url": "/system_about/4-tietosuojaseloste"}
	for _, tc := range []struct {
		name  string
		row   map[string]interface{}
		valid bool
	}{
		{"enabled", map[string]interface{}{"value_type": 5, "json_value": valid}, true},
		{"off", map[string]interface{}{"value_type": "5", "json_value": `{"enabled":false}`}, true},
		{"wrong type", map[string]interface{}{"value_type": 2, "boolean_value": true}, false},
		{"no link", map[string]interface{}{"value_type": 5, "json_value": `{"enabled":true}`}, false},
		{"unsafe link", map[string]interface{}{"value_type": 5, "json_value": `{"enabled":true,"privacy_notice_url":"javascript:x"}`}, false},
		{"unknown field", map[string]interface{}{"value_type": 5, "json_value": `{"enabled":false,"x":1}`}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.row["key"] = cookie_consent.SettingKey
			err := ValidateRow("system_config", tc.row)
			if tc.valid {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var refusal *httpresponse.Refusal
			if !errors.As(err, &refusal) || refusal.Status != 400 || refusal.LangKey != "save_failed" {
				t.Fatalf("refusal = %v", err)
			}
		})
	}
}

// A partial edit is checked as the complete resulting row, so turning the banner
// on without an address is refused even when the stored row was valid.
func TestCookieConsentBannerPartialUpdateChecksTheResultingRow(t *testing.T) {
	db := queryfixture.Open(t, func(query string, _ []driver.NamedValue) (driver.Rows, error) {
		if !strings.Contains(query, "FOR UPDATE") {
			t.Fatal("setting was not locked", query)
		}
		return queryfixture.Rows([]string{"config"}, []driver.Value{[]byte(`{"id":9,"key":"cookie_consent_banner","value_type":5,"json_value":{"enabled":false}}`)}), nil
	})
	if err := ValidateUpdate(db, "system_config", 9, map[string]interface{}{"json_value": `{"enabled":true}`}); err == nil {
		t.Fatal("enabling without a privacy notice address was accepted")
	}
	if err := ValidateUpdate(db, "system_config", 9, map[string]interface{}{"json_value": `{"enabled":true,"privacy_notice_url":"/p"}`}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateUpdate(db, "system_config", 9, map[string]interface{}{"value_type": 2}); err == nil {
		t.Fatal("changing the type of a valid banner row was accepted")
	}
}
