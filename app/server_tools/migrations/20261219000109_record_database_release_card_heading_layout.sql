-- Record the card heading appearance contract.
-- VERSION_DB: 9.13.22
INSERT INTO public.system_db_version (version, description)
SELECT '9.13.22', 'Optional multi-line result card headings'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.22');
