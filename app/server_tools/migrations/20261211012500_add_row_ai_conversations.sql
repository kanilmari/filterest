-- Private signed-in AI conversations, bound to one lifetime of a particular dataset row.
-- VERSION_DB: 9.13.21
-- VERSION_DB_OWNER: 20261211012509_record_database_release_row_ai_conversations.sql
-- COMPLETION_MARKER: row_ai_conversations

CREATE TABLE IF NOT EXISTS public.system_row_ai_chat_anchors (
    table_uid integer NOT NULL REFERENCES public.system_db_tables(table_uid) ON DELETE CASCADE,
    row_id bigint NOT NULL,
    row_token uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    PRIMARY KEY (table_uid, row_id)
);

CREATE TABLE IF NOT EXISTS public.system_row_ai_conversations (
    row_token uuid NOT NULL REFERENCES public.system_row_ai_chat_anchors(row_token) ON DELETE CASCADE,
    user_id integer NOT NULL REFERENCES public.system_users(id) ON DELETE CASCADE CHECK (user_id > 1),
    messages jsonb NOT NULL CHECK (jsonb_typeof(messages) = 'array'),
    revision uuid NOT NULL DEFAULT gen_random_uuid(),
    PRIMARY KEY (row_token, user_id)
);
CREATE INDEX IF NOT EXISTS idx_system_row_ai_conversations_user
    ON public.system_row_ai_conversations (user_id);

REVOKE ALL ON public.system_row_ai_chat_anchors, public.system_row_ai_conversations FROM PUBLIC;

-- Augment the already attached exact row-delete trigger, keeping its old contract.
-- PostgreSQL cascades the anchor delete to every viewer's conversation on this row.
CREATE OR REPLACE FUNCTION public.app_remove_deleted_row_comments()
RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $row_comments$
BEGIN
    IF TG_LEVEL = 'ROW' AND TG_WHEN = 'AFTER' AND TG_TABLE_SCHEMA = 'public' THEN
        IF TG_OP = 'UPDATE' THEN
            IF OLD.id IS NOT DISTINCT FROM NEW.id THEN RETURN NULL; END IF;
        ELSIF TG_OP <> 'DELETE' THEN
            RETURN NULL;
        END IF;
        DELETE FROM public.system_row_ai_chat_anchors AS anchor
        USING public.system_db_tables AS dataset
        WHERE anchor.table_uid = dataset.table_uid AND anchor.row_id = OLD.id
          AND dataset.table_uid > 0 AND dataset.table_name = TG_TABLE_NAME
          AND COALESCE(NULLIF(dataset.schema_name, ''), 'public') = 'public';
        IF TG_OP = 'DELETE' THEN
            DELETE FROM public.system_comments AS comment
            USING public.system_db_tables AS dataset
            WHERE comment.table_uid = dataset.table_uid AND comment.row_id = OLD.id
              AND dataset.table_uid > 0 AND dataset.table_name = TG_TABLE_NAME
              AND COALESCE(NULLIF(dataset.schema_name, ''), 'public') = 'public';
        END IF;
    END IF;
    RETURN NULL;
END
$row_comments$;
REVOKE ALL ON FUNCTION public.app_remove_deleted_row_comments() FROM PUBLIC;

-- The owner may attach the same reviewed cleanup to id changes on eligible relations.
-- Old installations and the new-registry trigger already call this attachment helper.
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
      AND c.relname NOT IN ('system_comments', 'system_users', 'system_user_group_memberships',
                            'system_row_ai_chat_anchors', 'system_row_ai_conversations')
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
    ELSE
        EXECUTE pg_catalog.format('CREATE TRIGGER remove_deleted_row_comments AFTER DELETE ON public.%I FOR EACH ROW EXECUTE FUNCTION public.app_remove_deleted_row_comments()', name);
    END IF;
    IF EXISTS (SELECT 1 FROM pg_catalog.pg_trigger t WHERE t.tgrelid = target AND t.tgname = 'remove_rekeyed_row_chat') THEN
        IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_trigger t
            JOIN pg_catalog.pg_attribute a ON a.attrelid = target AND a.attname = 'id' AND NOT a.attisdropped
            WHERE t.tgrelid = target AND t.tgname = 'remove_rekeyed_row_chat'
              AND t.tgfoid = 'public.app_remove_deleted_row_comments()'::pg_catalog.regprocedure
              AND t.tgtype = 17 AND t.tgenabled IN ('O', 'A') AND NOT t.tgisinternal
              AND t.tgattr[0] = a.attnum AND cardinality(t.tgattr::smallint[]) = 1 AND t.tgnargs = 0 AND t.tgqual IS NULL
              AND NOT t.tgdeferrable) THEN
            RAISE EXCEPTION 'cannot attach exact row chat cleanup to %', target;
        END IF;
    ELSE
        EXECUTE pg_catalog.format('CREATE TRIGGER remove_rekeyed_row_chat AFTER UPDATE OF id ON public.%I FOR EACH ROW EXECUTE FUNCTION public.app_remove_deleted_row_comments()', name);
    END IF;
    RETURN true;
END
$attach$;
REVOKE ALL ON FUNCTION public.app_attach_row_comment_cleanup(regclass) FROM PUBLIC;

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

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_ai_conversations', 'completed', jsonb_build_object('file', '20261211012500_add_row_ai_conversations.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records WHERE migration = 'row_ai_conversations' AND action = 'completed');
