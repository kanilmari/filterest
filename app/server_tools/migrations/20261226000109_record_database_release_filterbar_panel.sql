-- Record the compact filter-panel language keys.
-- VERSION_DB: 9.13.25
INSERT INTO public.system_db_version (version, description)
SELECT '9.13.25', 'Filterbar hide, clear, and range labels'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.25');
