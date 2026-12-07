-- 20261207006800_allow_dataset_share_image.sql
-- Lets a dataset have its own share image, the picture a shared link to the dataset previews (K68).
-- The dataset image registry accepted only a cover and a background; it now also accepts 'share'.
-- An upgraded database names the rule ck_system_dataset_media_role, while a database installed from the
-- public bootstrap has the same rule unnamed, so every check on media_role is replaced by one named rule.
-- No stored row changes.
-- VERSION_DB: 9.13.14
-- VERSION_DB_OWNER: 20261207006801_record_database_release_dataset_share_image.sql
-- COMPLETION_MARKER: dataset_share_image_role

DO $dataset_share_image_role$
DECLARE
    role_rule record;
BEGIN
    FOR role_rule IN
        SELECT rule.conname
        FROM pg_catalog.pg_constraint AS rule
        WHERE rule.conrelid = 'public.system_dataset_media'::regclass
          AND rule.contype = 'c'
          AND pg_catalog.pg_get_constraintdef(rule.oid) LIKE '%media_role%'
    LOOP
        EXECUTE format('ALTER TABLE public.system_dataset_media DROP CONSTRAINT %I', role_rule.conname);
    END LOOP;
    ALTER TABLE public.system_dataset_media
        ADD CONSTRAINT ck_system_dataset_media_role
        CHECK (media_role IN ('cover', 'background', 'share'));
END
$dataset_share_image_role$;

COMMENT ON TABLE public.system_dataset_media IS
    'One dataset-level cover, content-background or share image per role. storage_key is relative to the configured storage root.';

-- BOOTSTRAP_AFTER_DATA_SEED
INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'dataset_share_image_role', 'completed', jsonb_build_object('file','20261207006800_allow_dataset_share_image.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records WHERE migration='dataset_share_image_role' AND action='completed'
);
