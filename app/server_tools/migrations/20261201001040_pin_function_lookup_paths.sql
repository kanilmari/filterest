-- 20261201001040_pin_function_lookup_paths.sql
-- Gives the reviewed article and row-access functions one complete, fixed lookup path.
-- Only the path setting changes: bodies, owners, execution rights and stored data stay as they are.
-- The four shared article helpers without their own path use the path of the function that calls them.
-- VERSION_DB: 9.13.12
-- VERSION_DB_OWNER: 20261201001041_record_database_release_function_lookup_paths.sql
-- COMPLETION_MARKER: function_lookup_paths

ALTER FUNCTION public.app_article_disclosure_defaults(integer) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_dataset_appearance_v2_rules() SET search_path = pg_catalog, pg_temp;
ALTER FUNCTION public.app_valid_article_values(jsonb) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_valid_article_opener_policy(jsonb) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_valid_article_sections(jsonb) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_check_article_bundles() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_enforce_article_bundles() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_lock_article_dataset_uid(integer) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_lock_article_dataset() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_article_bundle_name(integer, bigint, text) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_save_article_projection(integer, text, bigint, bigint, integer, integer[], text, bigint, bigint) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_initialize_article_dataset(integer) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_article_dataset_created() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_article_field_created() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_article_field_restricted() SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_reset_article_target(integer, bigint, bigint) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_delete_article_collection(bigint, bigint) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.app_save_article_opener_policy(integer, jsonb) SET search_path = pg_catalog, public, pg_temp;
ALTER FUNCTION public.resolve_effective_row_access(text, bigint, bigint, text, boolean, boolean) SET search_path = pg_catalog, public, pg_temp;

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'function_lookup_paths', 'completed', jsonb_build_object('file','20261201001040_pin_function_lookup_paths.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records WHERE migration='function_lookup_paths' AND action='completed'
);
