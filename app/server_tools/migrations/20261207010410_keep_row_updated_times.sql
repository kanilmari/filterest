-- 20261207010410_keep_row_updated_times.sql
-- Moves a row's "updated" time whenever its content changes, on every table that has the column (#1041).
-- Bridges every writer (the update route, dedicated routes, tools) and the date cards show as updated.
-- Existing keepers stay as they are; the shared trigger is attached only where none keeps the column.
-- Tables the migrating role may not attach triggers to are left as they were and named in the record.
-- VERSION_DB: 9.13.16
-- VERSION_DB_OWNER: 20261207010419_record_database_release_row_updated_times.sql
-- COMPLETION_MARKER: row_updated_times

-- The one rule for a row's "updated" time. The writer's own value wins: settings use
-- the column as a revision and write it themselves. Otherwise any change to a column
-- other than the reserved search and AI index columns (search_vector_simple,
-- embedding_vector) moves it to the transaction's time; a save that
-- changes nothing, or a rebuilt index, leaves it. A table whose column was later
-- removed is left alone, so removing the column never breaks its updates.
-- The rows are compared as text with the ignored columns blanked: every column type
-- has a text form, while some have no equality operator and a JSON value holding an
-- escaped NUL character cannot become jsonb, so neither may make a row impossible to update.
-- NEW.updated appears only in statements after the column check: PL/pgSQL resolves a
-- field when it prepares a statement, so a removed column must never reach one.
-- Its exact body is a reviewed trigger body in the runtime permission review.
CREATE OR REPLACE FUNCTION public.app_touch_row_updated()
RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    indexes constant json := '{"updated": null, "search_vector_simple": null, "embedding_vector": null}';
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_attribute
                    WHERE attrelid = TG_RELID AND attname = 'updated' AND attnum > 0 AND NOT attisdropped) THEN
        RETURN NEW;
    END IF;
    IF NEW.updated IS DISTINCT FROM OLD.updated THEN
        RETURN NEW;
    END IF;
    IF pg_catalog.json_populate_record(NEW, indexes)::text
       IS DISTINCT FROM pg_catalog.json_populate_record(OLD, indexes)::text THEN
        NEW.updated := pg_catalog.now();
    END IF;
    RETURN NEW;
END;
$$;

-- A table is kept when any of its own triggers already assigns NEW.updated, enabled or
-- not: an operator's disabled keeper is a decision, not a gap. The trigger's name sorts
-- after the guards and article triggers that adjust a row, so it sees the final row.
-- The account tables system_users and system_user_group_memberships are left out: the
-- released login-name migration (20261005000011) refuses every trigger it does not know on
-- them when it runs again, and released migrations do not change. Older sites keep their
-- dates with their own setters; a fresh install leaves them unmaintained, as before.
DO $keep_row_updated_times$
DECLARE
    target record;
    attached text[] := ARRAY[]::text[];
    skipped text[] := ARRAY[]::text[];
BEGIN
    FOR target IN
        SELECT c.oid::regclass AS name, has_table_privilege(c.oid, 'TRIGGER') AS allowed
          FROM pg_catalog.pg_class c
          JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
          JOIN pg_catalog.pg_attribute a ON a.attrelid = c.oid AND a.attname = 'updated'
                                         AND a.attnum > 0 AND NOT a.attisdropped
         WHERE n.nspname = 'public' AND c.relkind = 'r'
           AND c.relname NOT IN ('system_users', 'system_user_group_memberships')
           AND a.atttypid IN ('timestamp with time zone'::regtype, 'timestamp without time zone'::regtype, 'date'::regtype)
           AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_trigger t
                             JOIN pg_catalog.pg_proc p ON p.oid = t.tgfoid
                            WHERE t.tgrelid = c.oid AND NOT t.tgisinternal
                              AND p.prosrc ~* 'NEW\.updated\s*:?=')
         ORDER BY 1
    LOOP
        IF target.allowed THEN
            EXECUTE format('CREATE TRIGGER touch_row_updated BEFORE UPDATE ON %s '
                           'FOR EACH ROW EXECUTE FUNCTION public.app_touch_row_updated()', target.name);
            attached := attached || target.name::text;
        ELSE
            RAISE WARNING 'row_updated_times: % keeps its updated column unmaintained: no trigger right', target.name;
            skipped := skipped || target.name::text;
        END IF;
    END LOOP;

    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'row_updated_times', 'completed',
           jsonb_build_object('file', '20261207010410_keep_row_updated_times.sql',
                              'attached', to_jsonb(attached), 'skipped', to_jsonb(skipped))
    WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
                       WHERE migration = 'row_updated_times' AND action = 'completed');
END $keep_row_updated_times$;
