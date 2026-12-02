-- 20261201001041_record_database_release_function_lookup_paths.sql
-- Record the function lookup path migration for existing Filterest installations.
-- The public bootstrap writes the same database version after its own validation.
-- VERSION_DB: 9.13.12

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.12', 'Fixed lookup paths of article and row-access functions'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.12');
