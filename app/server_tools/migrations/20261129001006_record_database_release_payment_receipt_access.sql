-- 20261129001006_record_database_release_payment_receipt_access.sql
-- Record the payment receipt access migration for existing Filterest installations.
-- The public bootstrap writes the same database version after its own validation.
-- VERSION_DB: 9.13.10

INSERT INTO public.system_db_version (version, description)
SELECT '9.13.10', 'Payment account ownership and expiring guest receipts (#1005)'
WHERE NOT EXISTS (SELECT 1 FROM public.system_db_version WHERE version = '9.13.10');
