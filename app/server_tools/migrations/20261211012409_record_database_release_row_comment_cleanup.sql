-- Records the transaction-scoped cleanup of comments with known parent rows.
-- VERSION_DB: 9.13.20
INSERT INTO public.system_db_version (version, description)
SELECT '9.13.20', 'Remove linked comments in the parent row deletion transaction'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.20');
