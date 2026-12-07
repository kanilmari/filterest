-- 20261207011199_record_database_release_privacy_retention.sql
-- Records the privacy retention batch for existing Filterest installations: the sign-in privacy link (K111) and the
-- removal of row-group memberships whose row is gone. The public bootstrap writes the same database version itself.
-- VERSION_DB: 9.13.17

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.17', 'Privacy retention: sign-in privacy link (K111), removal of memberships and access rules of deleted rows, dataset number on comments and chats'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.17');
