-- 20261129009370_keep_every_language_in_lang_key_archive.sql
-- Gives the language-key archive room for every language row, with provenance and review state (#937 E5).
-- Existing archive rows keep their four columns and an empty list; nothing they hold is rewritten.
-- VERSION_DB: 9.13.11
-- VERSION_DB_OWNER: 20261129009371_record_database_release_lossless_lang_key_archive.sql
-- COMPLETION_MARKER: lossless_lang_key_archive

ALTER TABLE public.system_lang_keys_archive
    ADD COLUMN IF NOT EXISTS translations jsonb NOT NULL DEFAULT '[]'::jsonb;
DO $translations_array$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint
        WHERE conrelid = 'public.system_lang_keys_archive'::regclass
          AND conname = 'ck_system_lang_keys_archive_translations_array') THEN
        ALTER TABLE public.system_lang_keys_archive
            ADD CONSTRAINT ck_system_lang_keys_archive_translations_array
            CHECK (jsonb_typeof(translations) = 'array');
    END IF;
END $translations_array$;
COMMENT ON COLUMN public.system_lang_keys_archive.translations IS
    'Every system_lang_key_translations row of the archived key (language_code, translation, source_kind, review_status, created, updated), so a language without its own column can be restored.';

-- BOOTSTRAP_LANGUAGE_SEED
WITH copy(lang_key, fi, en, ch, tw, yue) AS (VALUES
    ('translations', 'Käännökset', 'Translations', '翻译', '翻譯', '翻譯')
), written AS (
    INSERT INTO public.system_lang_keys AS existing (lang_key, fi, en, ch, yue, creation_spec)
    SELECT lang_key, fi, en, ch, yue, 'Column of the language-key archive that keeps every language row of an archived key (#937).' FROM copy
    ON CONFLICT (lang_key) DO UPDATE
    SET fi = CASE WHEN NULLIF(btrim(existing.fi), '') IS NULL THEN EXCLUDED.fi ELSE existing.fi END,
        en = CASE WHEN NULLIF(btrim(existing.en), '') IS NULL THEN EXCLUDED.en ELSE existing.en END,
        ch = CASE WHEN NULLIF(btrim(existing.ch), '') IS NULL THEN EXCLUDED.ch ELSE existing.ch END,
        yue = CASE WHEN NULLIF(btrim(existing.yue), '') IS NULL THEN EXCLUDED.yue ELSE existing.yue END
    WHERE NULLIF(btrim(existing.fi), '') IS NULL OR NULLIF(btrim(existing.en), '') IS NULL
       OR NULLIF(btrim(existing.ch), '') IS NULL OR NULLIF(btrim(existing.yue), '') IS NULL
    RETURNING id, lang_key, fi, en, ch, yue
), served AS (
    SELECT * FROM written UNION ALL
    SELECT k.id, k.lang_key, k.fi, k.en, k.ch, k.yue FROM public.system_lang_keys k JOIN copy USING (lang_key)
    WHERE k.id NOT IN (SELECT id FROM written)
)
INSERT INTO public.system_lang_key_translations AS existing
    (lang_key_id, language_code, translation, source_kind, review_status)
SELECT s.id, translated.language_code, translated.translation, 'manual', 'approved'
FROM served s JOIN copy USING (lang_key)
CROSS JOIN LATERAL (VALUES
    ('fi', s.fi), ('en', s.en), ('ch', s.ch), ('yue', s.yue),
    ('zh', s.ch), ('zh-CN', s.ch), ('zh-TW', copy.tw), ('zh-HK', s.yue)
) AS translated(language_code, translation)
JOIN public.system_languages language ON language.language_code = translated.language_code
ON CONFLICT (lang_key_id, language_code) DO UPDATE
SET translation = EXCLUDED.translation, source_kind = EXCLUDED.source_kind, review_status = EXCLUDED.review_status
WHERE NULLIF(btrim(existing.translation), '') IS NULL;

-- BOOTSTRAP_AFTER_DATA_SEED
INSERT INTO public.system_column_details
    (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
SELECT registry.table_uid, col.column_name, col.data_type, col.ordinal_position, col.column_name, false, false
FROM information_schema.columns col JOIN public.system_db_tables registry
    ON registry.table_name = col.table_name AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public'
WHERE col.table_schema = 'public' AND col.table_name = 'system_lang_keys_archive'
    AND col.column_name = 'translations'
    AND NOT EXISTS (SELECT 1 FROM public.system_column_details existing
        WHERE existing.table_uid = registry.table_uid AND existing.column_name = col.column_name);

INSERT INTO public.system_data_repair_records(migration, action, detail)
SELECT 'lossless_lang_key_archive', 'completed', jsonb_build_object('file', '20261129009370_keep_every_language_in_lang_key_archive.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'lossless_lang_key_archive' AND action = 'completed');
