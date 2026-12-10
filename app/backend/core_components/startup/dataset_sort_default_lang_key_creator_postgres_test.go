// Exercises the real public bootstrap and constraints in an owned socket-only PG.
// Proves fill-only preservation and rollback, never an operator database repair.
package startup

import (
	"database/sql"
	"fmt"
	"reflect"
	"testing"

	"github.com/lib/pq"
)

func sortCopyExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("owned fixture SQL: %v", err)
	}
}
func sortCopyValue(t *testing.T, db *sql.DB, query string, args ...any) string {
	t.Helper()
	var value string
	if err := db.QueryRow(query, args...).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}
func sortCopyKeys() []string {
	var keys []string
	for _, seed := range datasetSortDefaultCopy {
		keys = append(keys, seed.key)
	}
	return keys
}
func sortCopySnapshot(t *testing.T, db *sql.DB) string {
	return sortCopyValue(t, db, `SELECT jsonb_build_object(
 'keys',COALESCE((SELECT jsonb_agg(to_jsonb(k) ORDER BY k.lang_key) FROM system_lang_keys k WHERE lang_key=ANY($1)),'[]'),
 'locales',COALESCE((SELECT jsonb_agg(to_jsonb(v) ORDER BY v.id) FROM system_lang_key_translations v
  JOIN system_lang_keys k ON k.id=v.lang_key_id WHERE k.lang_key=ANY($1)),'[]'),
 'sources',COALESCE((SELECT jsonb_agg(to_jsonb(s) ORDER BY s.id) FROM system_lang_key_sources s
  JOIN system_lang_keys k ON k.id=s.lang_key_id WHERE k.lang_key=ANY($1)),'[]'))::text`, pq.Array(sortCopyKeys()))
}
func sortCopyUnrelated(t *testing.T, db *sql.DB) string {
	return sortCopyValue(t, db, `SELECT jsonb_build_object(
 'keys',(SELECT md5(COALESCE(string_agg(to_jsonb(k)::text,'|' ORDER BY id),'')) FROM system_lang_keys k WHERE NOT(lang_key=ANY($1))),
 'locales',(SELECT md5(COALESCE(string_agg(to_jsonb(v)::text,'|' ORDER BY v.id),'')) FROM system_lang_key_translations v
 JOIN system_lang_keys k ON k.id=v.lang_key_id WHERE NOT(k.lang_key=ANY($1))),
 'languages',(SELECT jsonb_agg(to_jsonb(l) ORDER BY id) FROM system_languages l),
 'versions',(SELECT jsonb_agg(to_jsonb(v) ORDER BY id) FROM system_db_version v),
 'ledger',(SELECT jsonb_agg(to_jsonb(m) ORDER BY filename) FROM system_schema_migrations m))::text`, pq.Array(sortCopyKeys()))
}
func sortCopyRequire(t *testing.T, db *sql.DB) {
	t.Helper()
	if err := EnsureDatasetSortDefaultLangKeys(db); err != nil {
		t.Fatal(err)
	}
}
func sortCopyAssertLegacy(t *testing.T, db *sql.DB, key string, want [4]string) {
	t.Helper()
	var got [4]string
	if err := db.QueryRow(`SELECT fi,en,ch,yue FROM system_lang_keys WHERE lang_key=$1`, key).Scan(&got[0], &got[1], &got[2], &got[3]); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("legacy preservation failed for %s", key)
	}
}
func sortCopyLocaleRows(t *testing.T, db *sql.DB, key string) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT language_code,to_jsonb(v)::text FROM system_lang_key_translations v
 JOIN system_lang_keys k ON k.id=v.lang_key_id WHERE k.lang_key=$1 ORDER BY language_code`, key)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var code, value string
		if err := rows.Scan(&code, &value); err != nil {
			t.Fatal(err)
		}
		out[code] = value
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
func sortCopyCanonical(t *testing.T, db *sql.DB, key, code, text string) {
	t.Helper()
	got := sortCopyValue(t, db, `SELECT translation FROM system_lang_key_translations v JOIN system_lang_keys k
 ON k.id=v.lang_key_id WHERE k.lang_key=$1 AND language_code=$2`, key, code)
	if got != text {
		t.Fatalf("canonical copy differs for %s/%s", key, code)
	}
}

func TestDatasetSortDefaultRealBootstrapPreservationPostgres(t *testing.T) {
	db := translationBootstrapDB(t)
	if got := sortCopyValue(t, db, `SELECT count(*)::text FROM system_lang_keys WHERE lang_key=ANY($1)`, pq.Array(sortCopyKeys())); got != "0" {
		t.Fatal("released fixture must genuinely lack these seven keys")
	}
	t.Run("fresh-and-second-boot", func(t *testing.T) {
		outside := sortCopyUnrelated(t, db)
		sortCopyRequire(t, db)
		for _, seed := range datasetSortDefaultCopy {
			sortCopyAssertLegacy(t, db, seed.key, [4]string{seed.fi, seed.en, seed.ch, seed.yue})
			_, locales := resolveDatasetSortDefaultCopy(seed, [4]sql.NullString{}, nil)
			for _, locale := range locales {
				sortCopyCanonical(t, db, seed.key, locale.code, locale.value)
				got := sortCopyValue(t, db, `SELECT source_kind||'|'||review_status FROM system_lang_key_translations v
     JOIN system_lang_keys k ON k.id=v.lang_key_id WHERE k.lang_key=$1 AND language_code=$2`, seed.key, locale.code)
				if got != "manual|"+locale.review {
					t.Fatalf("new provenance differs: %s/%s", seed.key, locale.code)
				}
			}
		}
		before := sortCopySnapshot(t, db)
		sortCopyRequire(t, db)
		if sortCopySnapshot(t, db) != before {
			t.Fatal("second boot changed IDs, values, provenance or timestamps")
		}
		if sortCopyUnrelated(t, db) != outside {
			t.Fatal("creator changed unrelated rows, languages, DB version or ledger")
		}
	})
	seed := datasetSortDefaultCopy[1]
	cases := []struct {
		name      string
		legacy    [4]any
		canonical bool
		want      [4]string
	}{
		{"legacy-only", [4]any{"  Site FI  ", "Site EN", "Site CH", "Site YUE"}, false, [4]string{"  Site FI  ", "Site EN", "Site CH", "Site YUE"}},
		{"canonical-only", [4]any{nil, nil, nil, nil}, true, [4]string{"Canonical FI", "Canonical EN", "Canonical CH", seed.yue}},
		{"divergent", [4]any{"Legacy FI", "Legacy EN", "Legacy CH", "Legacy YUE"}, true, [4]string{"Legacy FI", "Legacy EN", "Legacy CH", "Legacy YUE"}},
		{"null-empty-whitespace", [4]any{nil, "", " \t\n\r\f\v", " "}, false, [4]string{seed.fi, seed.en, seed.ch, seed.yue}},
		{"unknown-nonempty", [4]any{"\u00a0", "Sort set default", "Unclassified CH", "Unclassified YUE"}, false, [4]string{"\u00a0", "Sort set default", "Unclassified CH", "Unclassified YUE"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sortCopyExec(t, db, `DELETE FROM system_lang_keys WHERE lang_key=ANY($1)`, pq.Array(sortCopyKeys()))
			sortCopyExec(t, db, `INSERT INTO system_lang_keys(lang_key,fi,en,ch,yue,creation_spec,created,updated)
   VALUES($1,$2,$3,$4,$5,'Site origin','2001-01-01Z','2002-01-01Z')`, seed.key, c.legacy[0], c.legacy[1], c.legacy[2], c.legacy[3])
			if c.canonical {
				for code, text := range map[string]string{"fi": "Canonical FI", "en": "Canonical EN", "zh-CN": "Canonical CH", "zh-TW": "Own TW", "zh-HK": "Own HK"} {
					sortCopyExec(t, db, `INSERT INTO system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status,created,updated)
     SELECT id,$2,$3,'import','unreviewed','2003-01-01Z','2004-01-01Z' FROM system_lang_keys WHERE lang_key=$1`, seed.key, code, text)
				}
			}
			preserved := sortCopyLocaleRows(t, db, seed.key)
			outside := sortCopyUnrelated(t, db)
			oldLegacy := sortCopyValue(t, db, `SELECT to_jsonb(k)::text FROM system_lang_keys k WHERE lang_key=$1`, seed.key)
			sortCopyRequire(t, db)
			sortCopyAssertLegacy(t, db, seed.key, c.want)
			for code, row := range preserved {
				if sortCopyLocaleRows(t, db, seed.key)[code] != row {
					t.Fatalf("changed existing canonical ID/provenance/review/timestamps for %s", code)
				}
			}
			if c.name == "divergent" || c.name == "legacy-only" || c.name == "unknown-nonempty" {
				if sortCopyValue(t, db, `SELECT to_jsonb(k)::text FROM system_lang_keys k WHERE lang_key=$1`, seed.key) != oldLegacy {
					t.Fatal("nonempty legacy row changed")
				}
			}
			if sortCopyValue(t, db, `SELECT creation_spec FROM system_lang_keys WHERE lang_key=$1`, seed.key) != "Site origin" {
				t.Fatal("creation context overwritten")
			}
			if sortCopyUnrelated(t, db) != outside {
				t.Fatal("unrelated data/version/ledger changed")
			}
			before := sortCopySnapshot(t, db)
			sortCopyRequire(t, db)
			if sortCopySnapshot(t, db) != before {
				t.Fatal("repeat changed full stored state")
			}
		})
	}
	t.Run("canonical-whitespace-extra-yue-and-unregistered-variant", func(t *testing.T) {
		sortCopyExec(t, db, `DELETE FROM system_lang_keys WHERE lang_key=ANY($1)`, pq.Array(sortCopyKeys()))
		sortCopyExec(t, db, `INSERT INTO system_lang_keys(lang_key,fi,en,ch,yue) VALUES($1,NULL,NULL,NULL,NULL)`, seed.key)
		sortCopyExec(t, db, `INSERT INTO system_languages(language_code,english_name,native_name,script_code,fallback_language_code)
   VALUES('yue','Synthetic Cantonese','Synthetic Cantonese','Hant','en') ON CONFLICT(language_code) DO NOTHING`)
		sortCopyExec(t, db, `INSERT INTO system_lang_key_translations(lang_key_id,language_code,translation,source_kind,review_status)
   SELECT id,c.code,c.text,'import','unreviewed' FROM system_lang_keys CROSS JOIN
   (VALUES('en',E'\t\n'),('yue','Exact authored yue'),('ja','Own Japanese'),('zh-HK','Own HK'))c(code,text) WHERE lang_key=$1`, seed.key)
		// Locale removal is fixture setup before the preservation snapshot, not repair code.
		sortCopyExec(t, db, `DELETE FROM system_lang_key_translations WHERE language_code='zh-TW'`)
		sortCopyExec(t, db, `UPDATE system_languages SET fallback_language_code='en' WHERE fallback_language_code='zh-TW'`)
		sortCopyExec(t, db, `DELETE FROM system_languages WHERE language_code='zh-TW'`)
		outside := sortCopyUnrelated(t, db)
		before := sortCopyLocaleRows(t, db, seed.key)
		sortCopyRequire(t, db)
		sortCopyAssertLegacy(t, db, seed.key, [4]string{seed.fi, seed.en, seed.ch, "Exact authored yue"})
		after := sortCopyLocaleRows(t, db, seed.key)
		for _, code := range []string{"yue", "ja", "zh-HK"} {
			if before[code] != after[code] {
				t.Fatalf("extra/variant row changed: %s", code)
			}
		}
		if _, ok := after["zh-TW"]; ok {
			t.Fatal("created an unregistered locale")
		}
		sortCopyCanonical(t, db, seed.key, "en", seed.en)
		if sortCopyUnrelated(t, db) != outside {
			t.Fatal("unregistered/extra locale test changed unrelated state")
		}
	})
}

func TestDatasetSortDefaultAtomicRollbackPostgres(t *testing.T) {
	db := translationBootstrapDB(t)
	sortCopyExec(t, db, `CREATE FUNCTION public.e2e_fail_sort_copy() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN IF NEW.lang_key_id=(SELECT id FROM system_lang_keys WHERE lang_key='sort_set_default')
 THEN RAISE EXCEPTION 'injected canonical copy failure'; END IF; RETURN NEW; END $$;
 CREATE TRIGGER e2e_fail_sort_copy BEFORE INSERT ON system_lang_key_translations FOR EACH ROW EXECUTE FUNCTION public.e2e_fail_sort_copy()`)
	before, outside := sortCopySnapshot(t, db), sortCopyUnrelated(t, db)
	if err := EnsureDatasetSortDefaultLangKeys(db); err == nil {
		t.Fatal("injected canonical failure was reported successful")
	}
	if sortCopySnapshot(t, db) != before || sortCopyUnrelated(t, db) != outside {
		t.Fatal("failed canonical stage committed partial legacy/locale writes")
	}
	sortCopyExec(t, db, `DROP TRIGGER e2e_fail_sort_copy ON system_lang_key_translations; DROP FUNCTION public.e2e_fail_sort_copy()`)
	sortCopyRequire(t, db)
	if got := sortCopyValue(t, db, `SELECT count(*)::text FROM system_lang_keys WHERE lang_key=ANY($1)`, pq.Array(sortCopyKeys())); got != "7" {
		t.Fatal(fmt.Sprintf("retry count %s", got))
	}
	if !reflect.DeepEqual(sortCopyKeys(), []string{"sort_default_for_everyone", "sort_default_for_me", "sort_default_saved_for_everyone", "sort_default_saved_for_me", "sort_default_scope_message", "sort_default_scope_title", "sort_set_default"}) {
		t.Fatal("scope drift")
	}
}
