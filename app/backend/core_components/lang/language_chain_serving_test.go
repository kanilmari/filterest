// language_chain_serving_test.go
// Proves which languages serve a language without a column of its own, and that a switched-off one is not served.
// Bridges the language registry's enabled flag and fallback chain with the translation readers.
// Exists because adding Japanese to every registry must not show Japanese where a site has it switched off.
package lang

import (
	"context"
	"reflect"
	"testing"
)

func TestServingLanguagesFollowTheEnabledFallbackChain(t *testing.T) {
	cases := []struct {
		name  string
		chain []languageChainLink
		want  []string
	}{
		{"unknown language", nil, nil},
		{"finished but switched off", []languageChainLink{{"ja", false, true}, {"en", true, false}}, nil},
		{"switched on", []languageChainLink{{"ja", true, false}, {"en", true, false}}, []string{"ja", "en"}},
		{"unfinished and switched off, as before", []languageChainLink{{"zh-CN", false, false}, {"en", true, false}}, []string{"zh-CN", "en"}},
		{"withheld fallback is skipped", []languageChainLink{{"zh-HK", true, false}, {"ja", false, true}, {"en", true, false}}, []string{"zh-HK", "en"}},
	}
	for _, tc := range cases {
		if got := servingLanguages(tc.chain); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: servingLanguages = %v, want %v", tc.name, got, tc.want)
		}
	}
}

const languageChainPostgresFixture = `
CREATE TABLE system_languages(language_code text PRIMARY KEY, is_enabled boolean, fallback_language_code text, coverage_status text, review_status text);
INSERT INTO system_languages VALUES ('en',true,NULL,'complete','approved'),('fi',true,'en','complete','approved'),
  ('zh-CN',false,'en','partial','needs_review'),('ja',false,'en','complete','machine_translated');
CREATE TABLE system_lang_keys(id serial PRIMARY KEY,lang_key text UNIQUE,fi text,en text,ch text,yue text);
CREATE TABLE system_lang_key_translations(lang_key_id integer,language_code text,translation text,UNIQUE(lang_key_id,language_code));
INSERT INTO system_lang_keys(lang_key,fi,en,ch) VALUES
  ('save','Tallenna','Save','保存'),
  ('column_only','Vain sarake','Only in the column',NULL),
  ('japanese_only',NULL,NULL,NULL);
INSERT INTO system_lang_key_translations
SELECT id,'en',en FROM system_lang_keys WHERE lang_key='save'
UNION ALL SELECT id,'ja','保存' FROM system_lang_keys WHERE lang_key='save'
UNION ALL SELECT id,'ja','日本語だけ' FROM system_lang_keys WHERE lang_key='japanese_only'
UNION ALL SELECT id,'zh-CN','保存' FROM system_lang_keys WHERE lang_key='save';
`

func TestFinishedSwitchedOffLanguageIsServedAsIfUnknownPostgres(t *testing.T) {
	var notices []string
	db := translationDisposableDB(t, &notices)
	if _, err := db.Exec(languageChainPostgresFixture); err != nil {
		t.Fatal(err)
	}

	english, err := ReadDisplayTranslations("en")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"ja", "ja-JP", "sv"} {
		served, err := ReadDisplayTranslations(code)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(served, english) {
			t.Fatalf("%s while switched off or unknown must be served English, got %v", code, served)
		}
		value, err := ReadDisplayTranslationContext(context.Background(), code, "save")
		if err != nil || value != "" {
			t.Fatalf("%s single key while switched off must be empty as for an unknown language, got %q %v", code, value, err)
		}
	}

	// Unfinished Chinese keeps being served its partial copy, switched off or not, as before.
	chinese, err := ReadDisplayTranslations("zh-CN")
	if err != nil || chinese["save"] != "保存" || chinese["column_only"] != "Only in the column" {
		t.Fatalf("unfinished zh-CN must keep its served copy, got %v %v", chinese, err)
	}
	if value, err := ReadDisplayTranslationContext(context.Background(), "zh-CN", "save"); err != nil || value != "保存" {
		t.Fatalf("unfinished zh-CN single key must keep its copy, got %q %v", value, err)
	}
}

func TestSwitchedOnLanguageFallsBackToTheEnglishColumnPostgres(t *testing.T) {
	var notices []string
	db := translationDisposableDB(t, &notices)
	if _, err := db.Exec(languageChainPostgresFixture + `UPDATE system_languages SET is_enabled=true WHERE language_code='ja';`); err != nil {
		t.Fatal(err)
	}

	served, err := ReadDisplayTranslations("ja")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"save": "保存", "column_only": "Only in the column", "japanese_only": "日本語だけ"}
	for key, value := range want {
		if served[key] != value {
			t.Fatalf("ja %s = %q, want %q (all: %v)", key, served[key], value, served)
		}
	}
	for key, value := range want {
		got, err := ReadDisplayTranslationContext(context.Background(), "ja", key)
		if err != nil || got != value {
			t.Fatalf("single key ja %s = %q %v, want %q", key, got, err, value)
		}
	}
	shell, err := readServedTranslationMap("ja")
	if err != nil || shell["column_only"] != "Only in the column" {
		t.Fatalf("the shell boot reader must use the same chain, got %v %v", shell, err)
	}

	finnish, err := ReadDisplayTranslations("fi")
	if err != nil || finnish["save"] != "Tallenna" || finnish["japanese_only"] != "" {
		t.Fatalf("Finnish must be unchanged by Japanese rows, got %v %v", finnish, err)
	}
}

func TestBulkAndSingleKeyAgreeOnALongerChainPostgres(t *testing.T) {
	var notices []string
	db := translationDisposableDB(t, &notices)
	// ja falls back to Finnish, then English. The key has no Japanese or Finnish
	// copy, a stale English row in the normalized table and the site's own English
	// in the column: both readers must reach the column.
	if _, err := db.Exec(languageChainPostgresFixture + `
		UPDATE system_languages SET is_enabled=true, fallback_language_code='fi' WHERE language_code='ja';
		INSERT INTO system_lang_keys(lang_key,fi,en) VALUES ('renamed','','Site wording');
		INSERT INTO system_lang_key_translations SELECT id,'en','Old wording' FROM system_lang_keys WHERE lang_key='renamed';`); err != nil {
		t.Fatal(err)
	}
	served, err := ReadDisplayTranslations("ja")
	if err != nil || served["renamed"] != "Site wording" {
		t.Fatalf("bulk ja renamed = %q %v, want the English column", served["renamed"], err)
	}
	single, err := ReadDisplayTranslationContext(context.Background(), "ja", "renamed")
	if err != nil || single != "Site wording" {
		t.Fatalf("single ja renamed = %q %v, want the English column", single, err)
	}
	if served["save"] != "保存" || served["column_only"] != "Vain sarake" {
		t.Fatalf("Japanese first, then Finnish: got %v", served)
	}
}
