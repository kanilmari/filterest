-- 20261207019400_create_row_submission_receipts.sql
-- Stores one receipt per signed-in person, action and browser attempt id for new-row saves (#194).
-- Connects the add-row form's attempt id with the row its first successful save created.
-- Exists so a resend after a lost reply returns that row instead of saving it again.
-- The receipt holds identifiers and a content fingerprint only, never the saved content.
-- VERSION_DB: 9.13.18
-- VERSION_DB_OWNER: 20261207019409_record_database_release_row_submission_receipts.sql
-- COMPLETION_MARKER: row_submission_receipts_table

CREATE TABLE IF NOT EXISTS public.system_row_submission_receipts (
    user_id bigint NOT NULL REFERENCES public.system_users(id) ON DELETE CASCADE,
    action text NOT NULL,
    attempt_id uuid NOT NULL,
    table_uid integer NOT NULL REFERENCES public.system_db_tables(table_uid) ON DELETE CASCADE,
    content_digest text NOT NULL,
    row_id bigint,
    created timestamptz NOT NULL DEFAULT now(),
    completed timestamptz,
    CONSTRAINT pk_system_row_submission_receipts PRIMARY KEY (user_id, action, attempt_id),
    CONSTRAINT ck_system_row_submission_receipts_not_visitor CHECK (user_id > 1),
    CONSTRAINT ck_system_row_submission_receipts_action CHECK (action IN ('add_row')),
    CONSTRAINT ck_system_row_submission_receipts_digest CHECK (content_digest ~ '^v1:[0-9a-f]{64}$'),
    CONSTRAINT ck_system_row_submission_receipts_result CHECK ((row_id IS NULL) = (completed IS NULL))
);
CREATE INDEX IF NOT EXISTS idx_system_row_submission_receipts_table
    ON public.system_row_submission_receipts (table_uid);

COMMENT ON TABLE public.system_row_submission_receipts IS
    'Receipts of new-row saves. A resend with the same attempt id and content returns row_id; other content is refused.';
COMMENT ON COLUMN public.system_row_submission_receipts.user_id IS
    'Signed-in person from the session, never from the request; visitors get no receipts.';
COMMENT ON COLUMN public.system_row_submission_receipts.attempt_id IS
    'Random id the browser creates before the first send and keeps until a save is confirmed.';
COMMENT ON COLUMN public.system_row_submission_receipts.content_digest IS
    'Versioned SHA-256 of the form values, file names, types, sizes and bytes; the content itself is not stored.';
COMMENT ON COLUMN public.system_row_submission_receipts.row_id IS
    'The row the first save created; set in the same transaction, so a committed receipt always names it.';

-- A person's own pool sees and writes only that person's receipts. The application
-- owner, which the administrator pool uses, keeps full access as the table owner.
ALTER TABLE public.system_row_submission_receipts ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS row_submission_receipts_own ON public.system_row_submission_receipts;
CREATE POLICY row_submission_receipts_own ON public.system_row_submission_receipts
    USING (user_id::text = current_setting('app.user_id', true))
    WITH CHECK (user_id::text = current_setting('app.user_id', true));

INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'row_submission_receipts_table', 'completed',
       jsonb_build_object('file', '20261207019400_create_row_submission_receipts.sql')
WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
    WHERE migration = 'row_submission_receipts_table' AND action = 'completed');
