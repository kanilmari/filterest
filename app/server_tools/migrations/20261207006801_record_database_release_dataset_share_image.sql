-- 20261207006801_record_database_release_dataset_share_image.sql
-- Records the dataset share image role for existing Filterest installations (K68).
-- The public bootstrap writes the same database version after its own validation.
-- VERSION_DB: 9.13.14

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.14', 'Dataset share image: the picture a shared link to a dataset previews (K68)'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.14');
