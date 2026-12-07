// login_privacy_link_postgres_test.go
// Proves the sign-in privacy link's language migration on a fresh and an upgraded database (K111).
// Uses the existing opt-in disposable PostgreSQL fixture and the shipped public bootstrap.
// Exists so every shipped language shows the link and no released key is deleted.
package system_table_tools

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

const loginPrivacyLinkMigration = "20261207011100_replace_login_privacy_acceptance_with_link.sql"

func loginPrivacyLinkTranslations(t *testing.T, db *sql.DB) map[string][2]string {
	t.Helper()
	rows, err := db.Query(`SELECT tr.language_code, tr.translation, tr.review_status
	 FROM system_lang_key_translations tr JOIN system_lang_keys k ON k.id=tr.lang_key_id
	 WHERE k.lang_key='privacy_notice_login_read_link'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string][2]string{}
	for rows.Next() {
		var code, text, status string
		if err := rows.Scan(&code, &text, &status); err != nil {
			t.Fatal(err)
		}
		got[code] = [2]string{text, status}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestLoginPrivacyLinkMigrationFreshAndUpgradePostgres(t *testing.T) {
	db := frontPageDisposableDB(t)
	want := map[string][2]string{
		"fi":    {"Lue tietosuojaseloste", "approved"},
		"en":    {"Read the privacy notice", "approved"},
		"zh-CN": {"阅读隐私声明", "needs_review"},
		"zh-TW": {"閱讀隱私權聲明", "needs_review"},
		"zh-HK": {"閱讀私隱聲明", "needs_review"},
	}
	assertTranslations := func(label string) {
		t.Helper()
		got := loginPrivacyLinkTranslations(t, db)
		if len(got) != len(want) {
			t.Fatalf("%s: translations %v, want %v", label, got, want)
		}
		for code, entry := range want {
			if got[code] != entry {
				t.Fatalf("%s: %s = %v, want %v", label, code, got[code], entry)
			}
		}
	}
	assertTranslations("fresh installation")
	if count := frontPageCount(t, db, `SELECT count(*) FROM system_lang_keys WHERE lang_key LIKE 'privacy_notice_login_acceptance%'`); count != 0 {
		t.Fatalf("a new installation still seeds %d acceptance key(s)", count)
	}

	// An upgraded site has the released acceptance keys and no link key yet.
	frontPageExec(t, db, `DELETE FROM system_lang_keys WHERE lang_key='privacy_notice_login_read_link';
	 INSERT INTO system_lang_keys(lang_key,fi,en,ch,yue,creation_spec) VALUES
	  ('privacy_notice_login_acceptance_prefix','Kirjautuaksesi sinun on hyväksyttävä ','To sign in, you must accept the ','登录前，您必须接受','登入前，你必須接受','released'),
	  ('privacy_notice_login_acceptance_link','tietosuojaseloste','privacy notice','隐私声明','私隱聲明','released')`)
	content, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "migrations", loginPrivacyLinkMigration))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		frontPageExec(t, db, string(content))
	}
	assertTranslations("upgrade and replay")
	if count := frontPageCount(t, db, `SELECT count(*) FROM system_lang_keys WHERE lang_key LIKE 'privacy_notice_login_acceptance%'`); count != 2 {
		t.Fatalf("the upgrade removed released keys: %d left", count)
	}

	// A site's own wording survives a replay.
	frontPageExec(t, db, `UPDATE system_lang_key_translations SET translation='Tietosuojaseloste', review_status='approved'
	 WHERE language_code='zh-CN' AND lang_key_id=(SELECT id FROM system_lang_keys WHERE lang_key='privacy_notice_login_read_link')`)
	frontPageExec(t, db, string(content))
	if got := loginPrivacyLinkTranslations(t, db)["zh-CN"]; got != [2]string{"Tietosuojaseloste", "approved"} {
		t.Fatalf("replay overwrote a site's own translation: %v", got)
	}
}
