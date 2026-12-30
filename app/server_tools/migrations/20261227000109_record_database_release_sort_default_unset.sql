-- Record the database release that lets readers remove a saved sorting default.
-- VERSION_DB: 9.13.26
INSERT INTO public.system_db_version (version, description)
SELECT '9.13.26', 'Allow removing a saved dataset sorting default'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.26');
