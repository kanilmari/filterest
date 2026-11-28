-- 20261129001005_add_payment_receipt_access.sql
-- Bind new account payments to their Filterest user and give guest receipts an expiry.
-- Historical payments have neither value. Billing and provider metadata are left intact.
-- The gateway creates this optional table with the same columns when it is first enabled.
-- VERSION_DB: 9.13.10
-- VERSION_DB_OWNER: 20261129001006_record_database_release_payment_receipt_access.sql
-- COMPLETION_MARKER: payment_receipt_access

ALTER TABLE IF EXISTS public.payments
    ADD COLUMN IF NOT EXISTS owner_user_id bigint
        REFERENCES public.system_users(id) ON DELETE SET NULL CHECK (owner_user_id > 1),
    ADD COLUMN IF NOT EXISTS guest_receipt_expires_at timestamptz
        CHECK (owner_user_id IS NULL OR guest_receipt_expires_at IS NULL);

-- BOOTSTRAP_AFTER_DATA_SEED
INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'payment_receipt_access', 'completed', jsonb_build_object('file','20261129001005_add_payment_receipt_access.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records WHERE migration='payment_receipt_access' AND action='completed'
);
