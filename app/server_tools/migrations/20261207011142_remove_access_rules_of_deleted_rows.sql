-- 20261207011142_remove_access_rules_of_deleted_rows.sql
-- Removes row-access rules whose row no longer exists, now and in every daily retention round.
-- A rule points to its row by number only (system_row_access_rules.row_id), so the database cannot
-- cascade a row delete to it, and the rule with its target person and free-text reason stayed for good.
-- Rules of a deleted dataset already go with it (table_uid cascades). The change history
-- (system_row_access_rule_events) is left to owner decision K122.
-- VERSION_DB: 9.13.17
-- VERSION_DB_OWNER: 20261207011199_record_database_release_privacy_retention.sql
-- COMPLETION_MARKER: row_access_rules_of_deleted_rows

-- Runs with its caller's rights; only the owner (the application's administrator
-- role, which also runs the daily round) may call it.
CREATE OR REPLACE FUNCTION public.app_prune_orphan_row_access_rules()
RETURNS bigint
LANGUAGE plpgsql
SET search_path = pg_catalog, public, pg_temp
AS $prune$
DECLARE
    target record;
    relation regclass;
    removed bigint := 0;
    step bigint;
BEGIN
    FOR target IN
        SELECT DISTINCT rules.table_uid,
               COALESCE(NULLIF(tables.schema_name, ''), 'public') AS schema_name,
               tables.table_name
        FROM public.system_row_access_rules AS rules
        JOIN public.system_db_tables AS tables ON tables.table_uid = rules.table_uid
        ORDER BY rules.table_uid
    LOOP
        relation := to_regclass(format('%I.%I', target.schema_name, target.table_name));
        -- Keep the rules of a table that cannot prove a row is gone: a missing
        -- table, an id that is not a whole number, or rows hidden by row-level security.
        CONTINUE WHEN relation IS NULL;
        CONTINUE WHEN NOT EXISTS (
            SELECT 1 FROM pg_catalog.pg_attribute AS attribute
            WHERE attribute.attrelid = relation AND attribute.attname = 'id'
              AND NOT attribute.attisdropped
              AND attribute.atttypid IN ('smallint'::regtype, 'integer'::regtype, 'bigint'::regtype));
        CONTINUE WHEN pg_catalog.row_security_active(relation);
        EXECUTE format(
            'DELETE FROM public.system_row_access_rules AS rules
              WHERE rules.table_uid = $1
                AND NOT EXISTS (SELECT 1 FROM %s AS target_rows WHERE target_rows.id = rules.row_id)', relation)
        USING target.table_uid;
        GET DIAGNOSTICS step = ROW_COUNT;
        removed := removed + step;
    END LOOP;
    RETURN removed;
END
$prune$;

REVOKE ALL ON FUNCTION public.app_prune_orphan_row_access_rules() FROM PUBLIC;

COMMENT ON FUNCTION public.app_prune_orphan_row_access_rules() IS
    'Removes row-access rules whose row no longer exists; returns how many. Run by the daily retention round.';

-- BOOTSTRAP_AFTER_DATA_SEED
SELECT public.app_prune_orphan_row_access_rules();

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_access_rules_of_deleted_rows', 'completed',
       jsonb_build_object('file', '20261207011142_remove_access_rules_of_deleted_rows.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'row_access_rules_of_deleted_rows' AND action = 'completed'
);
