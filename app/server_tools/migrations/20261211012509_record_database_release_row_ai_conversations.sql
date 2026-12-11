-- Records row-scoped AI conversation storage and atomic deletion.
-- VERSION_DB: 9.13.21
INSERT INTO public.system_db_version (version, description)
SELECT '9.13.21', 'Separate AI conversations for one exact row lifetime'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.21');
