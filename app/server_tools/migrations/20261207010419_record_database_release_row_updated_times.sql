-- 20261207010419_record_database_release_row_updated_times.sql
-- Record the row "updated" time migration for existing Filterest installations.
-- The public bootstrap writes the same database version after its own validation.
-- VERSION_DB: 9.13.16

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.16', 'Row updated times move on every content change'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.16');
