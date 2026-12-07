// startup_japanese_copy_test.go
// Proves every startup seed key has Japanese exactly once and that startup writes it under the migration's rules.
// Bridges the startup seed catalogues, the Japanese migration and system_lang_key_translations.
// Exists so a startup key added later is not silently left without Japanese, nor a site's own text overwritten (#185).
package startup

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const japaneseMigrationFile = "20261202001850_add_japanese_interface_language.sql"

func TestEveryStartupSeedKeyHasJapaneseOnce(t *testing.T) {
	migration, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "migrations", japaneseMigrationFile))
	if err != nil {
		t.Fatal(err)
	}
	inMigration := func(key string) bool {
		return strings.Contains(string(migration), "\n    ('"+strings.ReplaceAll(key, "'", "''")+"', ")
	}
	placeholder := regexp.MustCompile(`\$[a-z_]+|</?[a-z0-9]+>`)
	seen := map[string]bool{}
	for _, seeds := range startupSeedCatalogues() {
		for _, seed := range seeds {
			if seen[seed.langKey] {
				continue
			}
			seen[seed.langKey] = true
			japanese, inStartup := startupJapaneseCopy[seed.langKey]
			if inStartup == inMigration(seed.langKey) {
				t.Errorf("%s must have Japanese in exactly one place (startup %v, migration %v)", seed.langKey, inStartup, inMigration(seed.langKey))
				continue
			}
			if inStartup && !slices.Equal(placeholder.FindAllString(seed.en, -1), placeholder.FindAllString(japanese, -1)) {
				t.Errorf("%s Japanese loses a placeholder or tag of %q", seed.langKey, seed.en)
			}
		}
	}
	for key := range startupJapaneseCopy {
		if !seen[key] {
			t.Errorf("Japanese for %s, which no startup catalogue seeds", key)
		}
	}
}

func TestStartupJapaneseCopyFollowsTheMigrationRulesPostgres(t *testing.T) {
	db := translationBootstrapDB(t)
	execSQL := func(query string) {
		t.Helper()
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	EnsureLoginPageLangKeys(db)
	EnsureLoginSecondStepLangKeys(db)
	execSQL(`UPDATE system_lang_keys SET en='Our own welcome' WHERE lang_key='login_page_intro_site_html'`)
	execSQL(`INSERT INTO system_lang_key_translations (lang_key_id, language_code, translation, source_kind, review_status)
		SELECT id, 'ja', 'サイトの言葉', 'manual', 'approved' FROM system_lang_keys WHERE lang_key='reset_password'`)

	EnsureStartupJapaneseCopy(db)
	EnsureStartupJapaneseCopy(db)

	japanese := func(key string) (string, string, string) {
		t.Helper()
		var text, kind, review string
		err := db.QueryRow(`SELECT t.translation, t.source_kind, t.review_status FROM system_lang_key_translations t
			JOIN system_lang_keys k ON k.id = t.lang_key_id WHERE k.lang_key = $1 AND t.language_code = 'ja'`, key).Scan(&text, &kind, &review)
		if err != nil && !strings.Contains(err.Error(), "no rows") {
			t.Fatal(err)
		}
		return text, kind, review
	}
	if text, kind, review := japanese("login_page_tab_tour"); text != "紹介" || kind != "machine" || review != "needs_review" {
		t.Fatalf("startup key must get marked Japanese, got %q %q %q", text, kind, review)
	}
	if text, _, _ := japanese("login_page_intro_site_html"); text != "" {
		t.Fatalf("a key whose English the site changed must keep its English, got %q", text)
	}
	if text, kind, _ := japanese("reset_password"); text != "サイトの言葉" || kind != "manual" {
		t.Fatalf("the site's own Japanese must stay, got %q %q", text, kind)
	}

	execSQL(`DELETE FROM system_lang_key_translations WHERE language_code = 'ja'`)
	execSQL(`DELETE FROM system_languages WHERE language_code = 'ja'`)
	EnsureStartupJapaneseCopy(db)
	var rows int
	if err := db.QueryRow(`SELECT count(*) FROM system_lang_key_translations WHERE language_code = 'ja'`).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("a registry without Japanese must get no Japanese rows, got %d %v", rows, err)
	}
}
