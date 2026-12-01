-- 20261129009371_record_database_release_lossless_lang_key_archive.sql
-- Records the language-key archive that keeps every language row of an archived key (#937).
-- Replay records exactly one release row.
-- VERSION_DB: 9.13.11

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.11', 'Language-key archive keeps every language row with provenance and review state (#937)'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.11');
