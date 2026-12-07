// cookie_consent_settings_test.go
// Verifies the cookie banner setting's strict parsing, its address rule and its database read.
// Connects stored JSON, generic-writer rows and the shared address examples with the browser twin.
// Keeps every missing, unreadable or invalid setting on the default: banner off.
package cookie_consent

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"easelect/backend/core_components/dbutils/queryfixture"
)

func TestParseAcceptsCanonicalSettings(t *testing.T) {
	for name, raw := range map[string]any{
		"bytes":  []byte(`{"enabled":true,"privacy_notice_url":"/system_about/4-tietosuojaseloste","texts":{"fi":"Oma teksti.","en-gb":"Own text."}}`),
		"string": `{"enabled":true,"privacy_notice_url":"/system_about/4-tietosuojaseloste","texts":{"fi":"Oma teksti.","en-gb":"Own text."}}`,
		"object": map[string]any{"enabled": true, "privacy_notice_url": "/system_about/4-tietosuojaseloste",
			"texts": map[string]any{"fi": "Oma teksti.", "en-gb": "Own text."}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			if !got.Enabled || got.PrivacyNoticeURL != "/system_about/4-tietosuojaseloste" ||
				got.Texts["fi"] != "Oma teksti." || got.Texts["en-gb"] != "Own text." || len(got.Texts) != 2 {
				t.Fatalf("unexpected settings %+v", got)
			}
		})
	}
	off, err := Parse(`{"enabled":false}`)
	if err != nil || off.Enabled || off.PrivacyNoticeURL != "" || off.Texts != nil {
		t.Fatalf("minimal off setting: %+v, %v", off, err)
	}
	encoded, _ := json.Marshal(off)
	if string(encoded) != `{"enabled":false}` {
		t.Fatalf("canonical off setting encodes as %s", encoded)
	}
}

func TestParseRefusesUnusableSettings(t *testing.T) {
	long := strings.Repeat("a", MaxTextLength+1)
	manyTexts := map[string]string{}
	for _, language := range []string{"aa", "ab", "ac", "ad", "ae", "af", "ag", "ah", "ai", "aj", "ak", "al", "am", "an", "ao", "ap", "aq"} {
		manyTexts[language] = "x"
	}
	many, _ := json.Marshal(map[string]any{"enabled": false, "texts": manyTexts})
	for name, raw := range map[string]any{
		"nil":                  nil,
		"not an object":        `[]`,
		"json string":          `"{\"enabled\":true}"`,
		"missing switch":       `{"privacy_notice_url":"/a"}`,
		"null switch":          `{"enabled":null}`,
		"text switch":          `{"enabled":"true"}`,
		"unknown field":        `{"enabled":false,"color":"red"}`,
		"trailing data":        `{"enabled":false}{"enabled":true}`,
		"enabled without link": `{"enabled":true}`,
		"unsafe link":          `{"enabled":true,"privacy_notice_url":"javascript:alert(1)"}`,
		"scheme-relative link": `{"enabled":true,"privacy_notice_url":"//evil.example/"}`,
		"bad language tag":     `{"enabled":false,"texts":{"Finnish":"x"}}`,
		"empty text":           `{"enabled":false,"texts":{"fi":"  "}}`,
		"control character":    `{"enabled":false,"texts":{"fi":"a\u0007b"}}`,
		"too long text":        `{"enabled":false,"texts":{"fi":"` + long + `"}}`,
		"too many texts":       many,
		"text as number":       `{"enabled":false,"texts":{"fi":1}}`,
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := Parse(raw); err == nil {
				t.Fatalf("accepted %v as %+v", raw, got)
			}
		})
	}
	if _, err := Parse(`{"enabled":false,"texts":{"fi":"Rivi yksi.\nRivi kaksi."}}`); err != nil {
		t.Fatalf("a line break in a text is allowed: %v", err)
	}
	if _, err := Parse(`{"enabled":false,"texts":{"fi":"` + strings.Repeat("ä", MaxTextLength) + `"}}`); err != nil {
		t.Fatalf("the limit counts characters, not bytes: %v", err)
	}
}

// The browser twin answers the same file in cookie_consent_site_settings.test.js.
func TestPrivacyNoticeURLSharedExamples(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "testing", "shared_contracts", "cookie_consent_settings_examples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Examples []struct {
			URL      string `json:"url"`
			Accepted bool   `json:"accepted"`
			Why      string `json:"why"`
		} `json:"privacy_notice_url_examples"`
	}
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	if len(contract.Examples) < 10 {
		t.Fatalf("only %d examples", len(contract.Examples))
	}
	for _, example := range contract.Examples {
		if got := ValidPrivacyNoticeURL(example.URL); got != example.Accepted {
			t.Errorf("%q (%s): accepted %v, want %v", example.URL, example.Why, got, example.Accepted)
		}
	}
	if ValidPrivacyNoticeURL("/" + strings.Repeat("a", MaxPrivacyNoticeURLLength)) {
		t.Error("an address over the length limit was accepted")
	}
}

func TestValidateRowNeedsJSONType(t *testing.T) {
	value := `{"enabled":true,"privacy_notice_url":"/system_about/4"}`
	if err := ValidateRow(map[string]interface{}{"key": SettingKey, "value_type": 5, "json_value": value}); err != nil {
		t.Fatalf("valid JSON row refused: %v", err)
	}
	if err := ValidateRow(map[string]interface{}{"key": SettingKey, "value_type": float64(5), "json_value": value}); err != nil {
		t.Fatalf("JSON row with a decoded number type refused: %v", err)
	}
	for _, kind := range []interface{}{nil, 2, "2", 1} {
		if err := ValidateRow(map[string]interface{}{"key": SettingKey, "value_type": kind, "json_value": value}); err == nil {
			t.Fatalf("value type %v accepted", kind)
		}
	}
}

func TestReadMissingInvalidAndFailingRowsAreOff(t *testing.T) {
	for _, tc := range []struct {
		name    string
		rows    []driver.Value
		missing bool
		failed  bool
		wantOn  bool
		wantErr bool
	}{
		{name: "missing row", missing: true},
		{name: "read failure", failed: true, wantErr: true},
		{name: "valid on", rows: []driver.Value{int64(5), []byte(`{"enabled":true,"privacy_notice_url":"/p"}`)}, wantOn: true},
		{name: "valid off", rows: []driver.Value{int64(5), []byte(`{"enabled":false}`)}},
		{name: "wrong type", rows: []driver.Value{int64(2), []byte(`{"enabled":true,"privacy_notice_url":"/p"}`)}, wantErr: true},
		{name: "null value", rows: []driver.Value{int64(5), nil}, wantErr: true},
		{name: "invalid json", rows: []driver.Value{int64(5), []byte(`{"enabled":true}`)}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := queryfixture.Open(t, func(query string, args []driver.NamedValue) (driver.Rows, error) {
				if !strings.Contains(query, "FROM system_config") || len(args) != 1 || args[0].Value != SettingKey {
					return nil, errors.New("unexpected query")
				}
				if tc.failed {
					return nil, errors.New("simulated read failure")
				}
				if tc.missing {
					return queryfixture.Rows([]string{"value_type", "json_value"}), nil
				}
				return queryfixture.Rows([]string{"value_type", "json_value"}, tc.rows), nil
			})
			got, err := Read(context.Background(), db)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %v", err, tc.wantErr)
			}
			if got.Enabled != tc.wantOn {
				t.Fatalf("enabled = %v, want %v", got.Enabled, tc.wantOn)
			}
		})
	}
	if got, err := Read(context.Background(), nil); err == nil || got.Enabled {
		t.Fatalf("missing database: %+v, %v", got, err)
	}
}
