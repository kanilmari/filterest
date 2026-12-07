-- 20261202001851_record_database_release_japanese_language.sql
-- Records Japanese as a machine-translated interface language, switched off until a site turns it on (#185).
-- Replay records exactly one release row.
-- VERSION_DB: 9.13.14

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.14', 'Japanese interface language with machine-translated copy, off by default (#185)'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.14');
