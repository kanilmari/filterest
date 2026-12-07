-- 20261207009401_record_database_release_strict_administrator_rule.sql
-- Records the strict administrator rule (K94) for existing Filterest installations.
-- The public bootstrap writes the same database version after its own validation.
-- VERSION_DB: 9.13.15

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.15', 'One administrator rule: group, open account and administrator access (K94)'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.15');
