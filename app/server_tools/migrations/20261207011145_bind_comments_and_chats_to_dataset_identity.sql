-- 20261207011145_bind_comments_and_chats_to_dataset_identity.sql
-- Gives comments and AI chats the permanent number of the dataset they were written in.
-- Both named their dataset only as text, so a new dataset given a deleted dataset's name showed the
-- old comments on its rows, to everyone who may read those rows, and the old chat to its owner.
-- Readers now match the number (dbutils.DatasetRecordMatchSQL); a dataset's number is never reused
-- and survives a rename. Existing records take the number of the dataset that has their name today,
-- as they are shown today. Nothing is deleted here: how long records of deleted rows and datasets
-- are kept is a separate decision.
-- VERSION_DB: 9.13.17
-- VERSION_DB_OWNER: 20261207011199_record_database_release_privacy_retention.sql
-- COMPLETION_MARKER: comments_and_chats_bound_to_dataset_identity

ALTER TABLE public.system_comments ADD COLUMN IF NOT EXISTS table_uid integer;
ALTER TABLE public.ai_chat_conversations ADD COLUMN IF NOT EXISTS table_uid integer;
COMMENT ON COLUMN public.system_comments.table_uid IS
    'Permanent number (system_db_tables.table_uid) of the dataset the comment was written in; readers match it, not table_name.';
COMMENT ON COLUMN public.ai_chat_conversations.table_uid IS
    'Permanent number (system_db_tables.table_uid) of the dataset the chat belongs to; readers match it, not dataset.';
CREATE INDEX IF NOT EXISTS idx_system_comments_dataset_row
    ON public.system_comments (table_uid, row_id, created DESC);

-- BOOTSTRAP_AFTER_DATA_SEED
UPDATE public.system_comments AS comment
SET table_uid = registry.table_uid
FROM public.system_db_tables AS registry
WHERE comment.table_uid IS NULL AND registry.table_name = comment.table_name
  AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public';

UPDATE public.ai_chat_conversations AS chat
SET table_uid = registry.table_uid
FROM public.system_db_tables AS registry
WHERE chat.table_uid IS NULL AND registry.table_name = chat.dataset
  AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public';

INSERT INTO public.system_column_details
    (table_uid, column_name, data_type, co_number, lang_key, insertable, editable_in_ui)
SELECT registry.table_uid, col.column_name, col.data_type, col.ordinal_position, col.column_name, false, false
FROM information_schema.columns col JOIN public.system_db_tables registry
    ON registry.table_name = col.table_name AND COALESCE(NULLIF(registry.schema_name, ''), 'public') = 'public'
WHERE col.table_schema = 'public' AND col.table_name IN ('system_comments', 'ai_chat_conversations')
    AND col.column_name = 'table_uid'
    AND NOT EXISTS (SELECT 1 FROM public.system_column_details existing
        WHERE existing.table_uid = registry.table_uid AND existing.column_name = col.column_name);

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'comments_and_chats_bound_to_dataset_identity', 'completed',
       jsonb_build_object('file', '20261207011145_bind_comments_and_chats_to_dataset_identity.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'comments_and_chats_bound_to_dataset_identity' AND action = 'completed'
);
