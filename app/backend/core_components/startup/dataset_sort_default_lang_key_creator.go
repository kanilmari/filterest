// Completes missing sorting-default interface copy on ordinary startup.
// Connects reviewed product labels to both translation stores in one transaction.
// Preserves site copy, independent Chinese variants and second-boot state.
package startup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// Seven action/dialog labels from immutable migration 20260818000005. Keep
// keys and locale writes ordered; never replay that migration's overwriting SQL.
var datasetSortDefaultCopy = []datasetSortDefaultSeed{
	{"sort_default_for_everyone", "Kaikille", "Everyone", "所有人", "所有人", "所有人"},
	{"sort_default_for_me", "Vain minulle", "Only me", "仅对我", "只限我", "僅限本人"},
	{"sort_default_saved_for_everyone", "Lajittelu asetettiin oletukseksi kaikille.", "Sorting was set as the default for everyone.", "排序已设为所有人的默认值。", "排序已設為所有人嘅預設值。", "排序已設為所有人的預設值。"},
	{"sort_default_saved_for_me", "Lajittelu asetettiin oletukseksesi.", "Sorting was set as your default.", "排序已设为您的默认值。", "排序已設為你嘅預設值。", "排序已設為您的預設值。"},
	{"sort_default_scope_message", "Kenelle tämä lajittelu asetetaan oletukseksi?", "Who should use this sorting as their default?", "谁应使用此排序作为默认值？", "邊個應該使用呢個排序做預設？", "誰應使用此排序作為預設值？"},
	{"sort_default_scope_title", "Aseta lajittelun oletus", "Set sorting default", "设置排序默认值", "設定排序預設值", "設定排序預設值"},
	{"sort_set_default", "Aseta oletukseksi", "Set default", "设为默认", "設為預設", "設為預設"},
}

type datasetSortDefaultSeed struct{ key, fi, en, ch, yue, traditional string }
type datasetSortDefaultLocale struct{ code, value, review string }

// Exactly the same whitespace set in Go and PostgreSQL. Unknown-origin nonempty
// text, including humanized English defaults, is never classified as blank.
const datasetSortDefaultBlank = " \t\n\r\f\v"

var datasetSortDefaultReadLocales = []string{"en", "fi", "yue", "zh-CN", "zh-HK", "zh-TW"}

// EnsureDatasetSortDefaultLangKeys only fills missing product copy. It changes no
// schema, version or migration ledger; optional startup reports errors as errors.
func EnsureDatasetSortDefaultLangKeys(db *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return ensureDatasetSortDefaultLangKeys(ctx, db)
}

func ensureDatasetSortDefaultLangKeys(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("begin sorting-default copy: %w", err)
	}
	defer tx.Rollback()
	for _, seed := range datasetSortDefaultCopy {
		// Avoid sequence/timestamp churn on repeats; still protect against concurrent
		// identity creation. The normal admin writer also acquires the key first.
		_, err = tx.ExecContext(ctx, `INSERT INTO system_lang_keys (lang_key, creation_spec)
   SELECT $1, 'Sorting-default interface copy (20260818000005).'
   WHERE NOT EXISTS (SELECT 1 FROM system_lang_keys WHERE lang_key=$1)
   ON CONFLICT (lang_key) DO NOTHING`, seed.key)
		if err != nil {
			return fmt.Errorf("create sorting-default key %s: %w", seed.key, err)
		}
		var id int64
		var legacy [4]sql.NullString
		// NO KEY UPDATE serializes text edits but stays compatible with a canonical
		// writer's FK KEY SHARE, avoiding its translation-first reverse-lock wait.
		err = tx.QueryRowContext(ctx, `SELECT id, fi, en, ch, yue FROM system_lang_keys
   WHERE lang_key=$1 FOR NO KEY UPDATE`, seed.key).Scan(&id, &legacy[0], &legacy[1], &legacy[2], &legacy[3])
		if err != nil {
			return fmt.Errorf("lock sorting-default key %s: %w", seed.key, err)
		}
		canonical, err := lockDatasetSortDefaultLocales(ctx, tx, id)
		if err != nil {
			return fmt.Errorf("lock sorting-default locales %s: %w", seed.key, err)
		}
		filled, locales := resolveDatasetSortDefaultCopy(seed, legacy, canonical)
		_, err = tx.ExecContext(ctx, `UPDATE system_lang_keys SET
   fi=CASE WHEN NULLIF(btrim(fi,$6),'') IS NULL THEN $2 ELSE fi END,
   en=CASE WHEN NULLIF(btrim(en,$6),'') IS NULL THEN $3 ELSE en END,
   ch=CASE WHEN NULLIF(btrim(ch,$6),'') IS NULL THEN $4 ELSE ch END,
   yue=CASE WHEN NULLIF(btrim(yue,$6),'') IS NULL THEN $5 ELSE yue END
   WHERE id=$1 AND (NULLIF(btrim(fi,$6),'') IS NULL OR NULLIF(btrim(en,$6),'') IS NULL
    OR NULLIF(btrim(ch,$6),'') IS NULL OR NULLIF(btrim(yue,$6),'') IS NULL)`,
			id, filled[0], filled[1], filled[2], filled[3], datasetSortDefaultBlank)
		if err != nil {
			return fmt.Errorf("fill sorting-default legacy %s: %w", seed.key, err)
		}
		for _, locale := range locales {
			_, err = tx.ExecContext(ctx, `INSERT INTO system_lang_key_translations AS existing
    (lang_key_id,language_code,translation,source_kind,review_status)
    SELECT $1,language_code,$3,'manual',$4 FROM system_languages WHERE language_code=$2
				AND NOT EXISTS (SELECT 1 FROM system_lang_key_translations AS present
				 WHERE present.lang_key_id=$1 AND present.language_code=$2
				 AND NULLIF(btrim(present.translation,$5),'') IS NOT NULL)
    ON CONFLICT (lang_key_id,language_code) DO UPDATE
    SET translation=EXCLUDED.translation,source_kind=EXCLUDED.source_kind,review_status=EXCLUDED.review_status
    WHERE NULLIF(btrim(existing.translation,$5),'') IS NULL`, id, locale.code, locale.value, locale.review, datasetSortDefaultBlank)
			if err != nil {
				return fmt.Errorf("fill sorting-default locale %s/%s: %w", seed.key, locale.code, err)
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit sorting-default copy: %w", err)
	}
	return nil
}

// Row-lock scans can return an EPQ-updated row after waiting while missing an
// insertion committed by that writer. A deleted/moved candidate can disappear
// from that scan too. Compare its locked ID/locale set with a fresh non-locking
// inventory (one coherent READ COMMITTED snapshot). Success means every row in
// the resolve snapshot is already locked and its value cannot change. Later
// independent inserts can follow that point; final write predicates preserve
// them. The closed-locale-derived scan budget bounds work, not a convergence
// claim under churn: exhaustion or any error rolls the whole creator back.
func lockDatasetSortDefaultLocales(ctx context.Context, tx *sql.Tx, id int64) (map[string]string, error) {
	for scan := 0; scan < len(datasetSortDefaultReadLocales)+2; scan++ {
		canonical := make(map[string]string)
		locked := make(map[int64]string)
		rows, err := tx.QueryContext(ctx, `SELECT id, language_code, translation FROM system_lang_key_translations
			WHERE lang_key_id=$1 AND language_code=ANY($2) ORDER BY language_code COLLATE "C" FOR UPDATE`, id, pq.Array(datasetSortDefaultReadLocales))
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var rowID int64
			var code, value string
			if err := rows.Scan(&rowID, &code, &value); err != nil {
				rows.Close()
				return nil, err
			}
			locked[rowID], canonical[code] = code, value
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return nil, err
		}
		fresh, err := tx.QueryContext(ctx, `SELECT id, language_code FROM system_lang_key_translations
			WHERE lang_key_id=$1 AND language_code=ANY($2) ORDER BY language_code COLLATE "C"`, id, pq.Array(datasetSortDefaultReadLocales))
		if err != nil {
			return nil, err
		}
		count, matches := 0, true
		for fresh.Next() {
			var rowID int64
			var code string
			if err := fresh.Scan(&rowID, &code); err != nil {
				fresh.Close()
				return nil, err
			}
			count++
			if locked[rowID] != code {
				matches = false
			}
		}
		if err := errors.Join(fresh.Err(), fresh.Close()); err != nil {
			return nil, err
		}
		if matches && count == len(locked) {
			return canonical, nil
		}
	}
	return nil, errors.New("sorting-default locale locks did not stabilize")
}

// Exact locale counterparts supply missing legacy text. Traditional variants stay
// independent: do not collapse zh-TW/zh-HK into yue or copy across those variants.
func resolveDatasetSortDefaultCopy(seed datasetSortDefaultSeed, legacy [4]sql.NullString, canonical map[string]string) ([4]string, []datasetSortDefaultLocale) {
	defaults := [4]string{seed.fi, seed.en, seed.ch, seed.yue}
	codes := [4]string{"fi", "en", "zh-CN", "yue"}
	var filled [4]string
	for index, code := range codes {
		filled[index] = legacy[index].String
		if !legacy[index].Valid || strings.Trim(filled[index], datasetSortDefaultBlank) == "" {
			filled[index] = canonical[code]
			if strings.Trim(filled[index], datasetSortDefaultBlank) == "" {
				filled[index] = defaults[index]
			}
		}
	}
	return filled, []datasetSortDefaultLocale{
		{"en", filled[1], "approved"}, {"fi", filled[0], "approved"},
		{"zh-CN", filled[2], "needs_review"}, {"zh-HK", seed.yue, "needs_review"},
		{"zh-TW", seed.traditional, "needs_review"},
	}
}
