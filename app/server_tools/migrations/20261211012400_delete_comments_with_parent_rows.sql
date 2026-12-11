-- Removes only definitely linked comments in the transaction deleting their row (K124).
-- A conversation is still dataset-level state; it has no row key and is not affected.
-- VERSION_DB: 9.13.20
-- VERSION_DB_OWNER: 20261211012409_record_database_release_row_comment_cleanup.sql
-- COMPLETION_MARKER: row_comment_cleanup

CREATE OR REPLACE FUNCTION public.app_remove_deleted_row_comments()
RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $row_comments$
BEGIN
    IF TG_OP = 'DELETE' AND TG_LEVEL = 'ROW' AND TG_WHEN = 'AFTER' AND TG_TABLE_SCHEMA = 'public' THEN
        DELETE FROM public.system_comments AS comment
        USING public.system_db_tables AS dataset
        WHERE comment.table_uid = dataset.table_uid AND comment.row_id = OLD.id
          AND dataset.table_uid > 0 AND dataset.table_name = TG_TABLE_NAME
          AND COALESCE(NULLIF(dataset.schema_name, ''), 'public') = 'public';
    END IF;
    RETURN NULL;
END
$row_comments$;
REVOKE ALL ON FUNCTION public.app_remove_deleted_row_comments() FROM PUBLIC;

-- Being attached to a physical relation is the proof of a delete. This helper
-- runs only with its owner's privileges and cannot delete comments or rows.
-- Single-column numeric primary keys are the only identities the comments API
-- understands. The comment store and account tables with their own reviewed
-- trigger contract are not targets. Tables owned by another role are preserved.
CREATE OR REPLACE FUNCTION public.app_attach_row_comment_cleanup(target regclass)
RETURNS boolean LANGUAGE plpgsql AS $attach$
DECLARE
    name text;
BEGIN
    SELECT c.relname INTO name
    FROM pg_catalog.pg_class AS c
    JOIN pg_catalog.pg_namespace AS n ON n.oid = c.relnamespace AND n.nspname = 'public'
    JOIN pg_catalog.pg_constraint AS pk ON pk.conrelid = c.oid AND pk.contype = 'p'
    JOIN pg_catalog.pg_attribute AS a ON a.attrelid = c.oid AND pk.conkey = ARRAY[a.attnum]
    WHERE c.oid = target AND c.relkind = 'r' AND NOT c.relispartition
      AND a.attname = 'id' AND NOT a.attisdropped
      AND a.atttypid IN ('pg_catalog.int2'::pg_catalog.regtype, 'pg_catalog.int4'::pg_catalog.regtype, 'pg_catalog.int8'::pg_catalog.regtype)
      AND c.relname NOT IN ('system_comments', 'system_users', 'system_user_group_memberships')
      AND pg_catalog.pg_has_role(c.relowner, 'MEMBER')
      AND EXISTS (SELECT 1 FROM public.system_db_tables AS dataset
          WHERE dataset.table_uid > 0 AND dataset.table_name = c.relname
            AND COALESCE(NULLIF(dataset.schema_name, ''), 'public') = 'public');
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    -- A site-defined trigger may use the same name. Do not silently overwrite it.
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_trigger t WHERE t.tgrelid = target AND t.tgname = 'remove_deleted_row_comments') THEN
        IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_trigger t
            WHERE t.tgrelid = target AND t.tgname = 'remove_deleted_row_comments'
              AND t.tgfoid = 'public.app_remove_deleted_row_comments()'::pg_catalog.regprocedure
              AND t.tgtype = 9 AND t.tgenabled IN ('O', 'A') AND NOT t.tgisinternal
              AND t.tgnargs = 0 AND t.tgqual IS NULL AND NOT t.tgdeferrable) THEN
            RAISE EXCEPTION 'cannot attach exact row comment cleanup to %', target;
        END IF;
        RETURN true;
    END IF;
    EXECUTE pg_catalog.format('CREATE TRIGGER remove_deleted_row_comments AFTER DELETE ON public.%I FOR EACH ROW EXECUTE FUNCTION public.app_remove_deleted_row_comments()', name);
    RETURN true;
END
$attach$;
REVOKE ALL ON FUNCTION public.app_attach_row_comment_cleanup(regclass) FROM PUBLIC;

CREATE OR REPLACE FUNCTION public.app_attach_new_dataset_comment_cleanup()
RETURNS trigger LANGUAGE plpgsql AS $registry$
BEGIN
    IF NEW.table_uid > 0 AND COALESCE(NULLIF(NEW.schema_name, ''), 'public') = 'public' THEN
        PERFORM public.app_attach_row_comment_cleanup(pg_catalog.to_regclass('public.' || pg_catalog.quote_ident(NEW.table_name)));
    END IF;
    RETURN NEW;
END
$registry$;
REVOKE ALL ON FUNCTION public.app_attach_new_dataset_comment_cleanup() FROM PUBLIC;

-- Serializes comment creation with deletion, even when an older application
-- binary is still serving requests during an upgrade. Existing NULL-identity
-- comments are not reclassified or swept. Relation names are always quoted.
CREATE OR REPLACE FUNCTION public.app_lock_row_for_comment()
RETURNS trigger LANGUAGE plpgsql AS $lock$
DECLARE
    target text;
    present boolean;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF NEW.table_uid IS NOT DISTINCT FROM OLD.table_uid AND NEW.row_id IS NOT DISTINCT FROM OLD.row_id THEN
            RETURN NEW;
        END IF;
    END IF;
    IF NEW.table_uid IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT dataset.table_name INTO target
    FROM public.system_db_tables AS dataset
    JOIN pg_catalog.pg_class AS c ON c.oid = pg_catalog.to_regclass('public.' || pg_catalog.quote_ident(dataset.table_name))
    JOIN pg_catalog.pg_trigger AS t ON t.tgrelid = c.oid
    WHERE dataset.table_uid = NEW.table_uid AND COALESCE(NULLIF(dataset.schema_name, ''), 'public') = 'public'
      AND t.tgname = 'remove_deleted_row_comments' AND t.tgenabled IN ('O', 'A')
      AND t.tgfoid = 'public.app_remove_deleted_row_comments()'::pg_catalog.regprocedure;
    IF FOUND THEN
        EXECUTE pg_catalog.format('SELECT true FROM public.%I WHERE id = $1 FOR KEY SHARE', target)
        INTO present USING NEW.row_id;
        IF present IS NOT TRUE THEN
            RAISE EXCEPTION USING ERRCODE = 'foreign_key_violation', CONSTRAINT = 'comment_row_still_exists',
                MESSAGE = 'parent row no longer exists';
        END IF;
    END IF;
    RETURN NEW;
END
$lock$;
REVOKE ALL ON FUNCTION public.app_lock_row_for_comment() FROM PUBLIC;

-- BOOTSTRAP_AFTER_DATA_SEED
DO $existing_datasets$
DECLARE
    target regclass;
BEGIN
    FOR target IN
        SELECT DISTINCT c.oid::regclass FROM public.system_db_tables AS dataset
        JOIN pg_catalog.pg_class AS c ON c.oid = to_regclass('public.' || quote_ident(dataset.table_name))
        WHERE COALESCE(NULLIF(dataset.schema_name, ''), 'public') = 'public'
        ORDER BY 1
    LOOP
        PERFORM public.app_attach_row_comment_cleanup(target);
    END LOOP;
END
$existing_datasets$;

CREATE OR REPLACE TRIGGER attach_new_dataset_comment_cleanup AFTER INSERT ON public.system_db_tables
    FOR EACH ROW EXECUTE FUNCTION public.app_attach_new_dataset_comment_cleanup();
CREATE OR REPLACE TRIGGER lock_row_for_comment BEFORE INSERT OR UPDATE OF table_uid, row_id ON public.system_comments
    FOR EACH ROW EXECUTE FUNCTION public.app_lock_row_for_comment();

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_comment_cleanup', 'completed', jsonb_build_object('file', '20261211012400_delete_comments_with_parent_rows.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration = 'row_comment_cleanup' AND action = 'completed');
