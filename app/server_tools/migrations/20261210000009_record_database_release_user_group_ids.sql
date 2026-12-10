-- 20261210000009_record_database_release_user_group_ids.sql
-- Records server-generated group IDs after the additive allocator repair.
-- The public bootstrap records this version only after its complete acceptance.
-- VERSION_DB: 9.13.19

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.19', 'Complete server-generated user group IDs for name-only writes'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.19');
