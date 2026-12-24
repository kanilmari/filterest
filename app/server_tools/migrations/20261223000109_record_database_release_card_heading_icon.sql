-- Record the card heading symbol appearance contract.
-- VERSION_DB: 9.13.23
INSERT INTO public.system_db_version (version, description)
SELECT '9.13.23', 'Optional single-line card heading symbols'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.23');
