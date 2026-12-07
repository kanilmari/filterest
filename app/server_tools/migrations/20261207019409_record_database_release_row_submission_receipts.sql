-- 20261207019409_record_database_release_row_submission_receipts.sql
-- Records the new-row save receipts for existing Filterest installations (#194).
-- The public bootstrap writes the same database version after its own validation.
-- VERSION_DB: 9.13.18

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.18', 'New-row save receipts: a resent save returns its first result (#194)'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.18');
