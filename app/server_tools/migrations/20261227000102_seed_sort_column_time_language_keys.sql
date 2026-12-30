-- 20261227000102_seed_sort_column_time_language_keys.sql
-- Seeds time direction templates for the Sort by menu.
-- Connects legacy language columns and canonical locales on upgrades and fresh installs.
-- Keeps authored translations and repairs only blanks and exact English seed copies.
-- VERSION_DB: 9.13.26
-- VERSION_DB_OWNER: 20261227000109_record_database_release_sort_default_unset.sql

WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('sort_column_newest_first', '{column}, uusimmat ensin', '{column}, newest first', '{column}，最新优先', '{column}，最新優先', '{column}，最新先'),
    ('sort_column_oldest_first', '{column}, vanhimmat ensin', '{column}, oldest first', '{column}，最旧优先', '{column}，最舊優先', '{column}，最舊先')
), written AS (
    INSERT INTO public.system_lang_keys (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Sort by time direction. Keep {column} as the localized column name.'
    FROM copy
    WHERE NOT EXISTS (SELECT 1 FROM public.system_lang_keys existing WHERE existing.lang_key = copy.lang_key)
    RETURNING id, lang_key, fi, en, ch, yue
), repaired AS (
    -- lang.go prefers nonblank legacy columns. Repair them too, and return their
    -- new values: sibling CTEs otherwise read the snapshot before the update.
    UPDATE public.system_lang_keys AS existing
    SET fi = CASE WHEN NULLIF(btrim(existing.fi, E' \t\n\r\f' || chr(11)), '') IS NULL
                   OR existing.fi COLLATE "C" = copy.en COLLATE "C" THEN copy.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en, E' \t\n\r\f' || chr(11)), '') IS NULL THEN copy.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch, E' \t\n\r\f' || chr(11)), '') IS NULL
                   OR existing.ch COLLATE "C" = copy.en COLLATE "C" THEN copy.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue, E' \t\n\r\f' || chr(11)), '') IS NULL
                    OR existing.yue COLLATE "C" = copy.en COLLATE "C" THEN copy.yue ELSE existing.yue END
    FROM copy
    WHERE existing.lang_key = copy.lang_key
      AND (NULLIF(btrim(existing.fi, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.fi COLLATE "C" = copy.en COLLATE "C"
        OR NULLIF(btrim(existing.en, E' \t\n\r\f' || chr(11)), '') IS NULL
        OR NULLIF(btrim(existing.ch, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.ch COLLATE "C" = copy.en COLLATE "C"
        OR NULLIF(btrim(existing.yue, E' \t\n\r\f' || chr(11)), '') IS NULL OR existing.yue COLLATE "C" = copy.en COLLATE "C")
    RETURNING existing.id, existing.lang_key, existing.fi, existing.en, existing.ch, existing.yue
), served AS (
    SELECT * FROM written UNION ALL SELECT * FROM repaired UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue
    FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written UNION ALL SELECT id FROM repaired)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi),
    ('en', s.en),
    ('ch', s.ch),
    ('yue', s.yue),
    ('zh-CN', s.ch),
    ('zh-TW', copy.tw),
    ('zh-HK', s.yue)
 ) AS translated(language_code, translation)
JOIN public.system_languages AS language ON language.language_code = translated.language_code
WHERE NULLIF(btrim(translated.translation, E' \t\n\r\f' || chr(11)), '') IS NOT NULL
AND NOT EXISTS (
    SELECT 1 FROM public.system_lang_key_translations retained
    WHERE retained.lang_key_id = s.id AND retained.language_code = translated.language_code
      AND NULLIF(btrim(retained.translation, E' \t\n\r\f' || chr(11)), '') IS NOT NULL
      AND NOT (retained.language_code <> 'en' AND retained.translation COLLATE "C" = copy.en COLLATE "C")
)
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = 'manual', review_status = 'approved'
WHERE NULLIF(btrim(existing.translation, E' \t\n\r\f' || chr(11)), '') IS NULL
   OR (existing.language_code <> 'en' AND existing.translation COLLATE "C" = (
       SELECT copy.en FROM copy JOIN served USING (lang_key) WHERE served.id = existing.lang_key_id) COLLATE "C"
       AND existing.translation IS DISTINCT FROM EXCLUDED.translation);
