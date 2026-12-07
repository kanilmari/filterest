-- 20261207011140_remove_row_group_memberships_of_deleted_rows.sql
-- Removes row-group memberships whose row no longer exists, now and in every daily retention round.
-- A membership points to its row by number only (system_row_group_memberships.row_id), so the database
-- cannot cascade a row delete to it, and the membership API refuses to touch a missing row. The generic
-- delete removes a row's memberships itself where its pool may; this sweep covers the rest: limited pools,
-- foreign-key cascades and other delete paths, and the memberships deleted rows left behind earlier.
-- VERSION_DB: 9.13.17
-- VERSION_DB_OWNER: 20261207011199_record_database_release_privacy_retention.sql
-- COMPLETION_MARKER: row_group_memberships_of_deleted_rows

-- Runs with its caller's rights; only the owner (the application's administrator
-- role, which also runs the daily round) may call it.
CREATE OR REPLACE FUNCTION public.app_prune_orphan_row_group_memberships()
RETURNS bigint
LANGUAGE plpgsql
SET search_path = pg_catalog, public, pg_temp
AS $prune$
DECLARE
    target record;
    relation regclass;
    orphan text;
    removed bigint := 0;
    step bigint;
BEGIN
    FOR target IN
        SELECT DISTINCT memberships.table_uid,
               COALESCE(NULLIF(tables.schema_name, ''), 'public') AS schema_name,
               tables.table_name
        FROM public.system_row_group_memberships AS memberships
        JOIN public.system_db_tables AS tables ON tables.table_uid = memberships.table_uid
        ORDER BY memberships.table_uid
    LOOP
        relation := to_regclass(format('%I.%I', target.schema_name, target.table_name));
        -- Keep the memberships of a table that cannot prove a row is gone: a missing
        -- table, an id that is not a whole number, or rows hidden by row-level security.
        CONTINUE WHEN relation IS NULL;
        CONTINUE WHEN NOT EXISTS (
            SELECT 1 FROM pg_catalog.pg_attribute AS attribute
            WHERE attribute.attrelid = relation AND attribute.attname = 'id'
              AND NOT attribute.attisdropped
              AND attribute.atttypid IN ('smallint'::regtype, 'integer'::regtype, 'bigint'::regtype));
        CONTINUE WHEN pg_catalog.row_security_active(relation);
        orphan := format('NOT EXISTS (SELECT 1 FROM %s AS target_rows WHERE target_rows.id = memberships.row_id)', relation);
        -- A setting's membership also names the setting's key, and a restored setting
        -- may carry a stale row number: a keyed membership belongs to its key, not its
        -- number (row_group_membership_editor.go; the delete path uses the same rule).
        IF relation = 'public.system_config'::regclass THEN
            orphan := format('(memberships.target_stable_key IS NULL AND %s)
                OR (memberships.target_stable_key IS NOT NULL AND NOT EXISTS (
                    SELECT 1 FROM public.system_config AS settings
                    WHERE settings.key = memberships.target_stable_key))', orphan);
        END IF;
        EXECUTE format(
            'DELETE FROM public.system_row_group_memberships AS memberships
              WHERE memberships.table_uid = $1 AND (%s)', orphan)
        USING target.table_uid;
        GET DIAGNOSTICS step = ROW_COUNT;
        removed := removed + step;
    END LOOP;
    RETURN removed;
END
$prune$;

REVOKE ALL ON FUNCTION public.app_prune_orphan_row_group_memberships() FROM PUBLIC;

COMMENT ON FUNCTION public.app_prune_orphan_row_group_memberships() IS
    'Removes row-group memberships whose row no longer exists; returns how many. Run by the daily retention round.';

-- BOOTSTRAP_AFTER_DATA_SEED
SELECT public.app_prune_orphan_row_group_memberships();

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_group_memberships_of_deleted_rows', 'completed',
       jsonb_build_object('file', '20261207011140_remove_row_group_memberships_of_deleted_rows.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'row_group_memberships_of_deleted_rows' AND action = 'completed'
);
