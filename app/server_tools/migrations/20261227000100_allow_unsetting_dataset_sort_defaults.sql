-- Allow signed-in readers to remove a saved dataset sorting default.
-- Bridges the personal and administrator sort-default routes with the table privilege they need.
-- Exists because basic_user could insert and update a default but could not delete the row.
-- VERSION_DB: 9.13.26
-- VERSION_DB_OWNER: 20261227000109_record_database_release_sort_default_unset.sql
-- COMPLETION_MARKER: sort_default_unset

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'basic_user') THEN
        GRANT DELETE ON TABLE public.system_dataset_sort_defaults TO basic_user;
    END IF;

    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'guest_user') THEN
        REVOKE DELETE ON TABLE public.system_dataset_sort_defaults FROM guest_user;
    END IF;
END $$;

INSERT INTO public.system_data_repair_records(migration, action, detail)
SELECT 'sort_default_unset', 'completed', jsonb_build_object('file', '20261227000100_allow_unsetting_dataset_sort_defaults.sql')
WHERE NOT EXISTS (
    SELECT 1
    FROM public.system_data_repair_records
    WHERE migration = 'sort_default_unset' AND action = 'completed'
);
