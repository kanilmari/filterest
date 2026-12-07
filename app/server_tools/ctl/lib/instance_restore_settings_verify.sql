-- instance_restore_settings_verify.sql
-- Verify the fresh snapshot from the shared read-only query before name swap.
-- Source, apply and this comparison stay in the caller's single transaction.
DO $$
DECLARE wanted jsonb; actual jsonb;
BEGIN
 SELECT info INTO STRICT wanted FROM restore_database_source;
 SELECT info INTO STRICT actual FROM restore_database_actual;
 -- The swap opens ordinary connections with the saved limit, atomically with renaming.
 IF actual IS DISTINCT FROM jsonb_set(wanted,'{properties,datconnlimit}','0'::jsonb)
 THEN RAISE EXCEPTION 'database settings verification differs'; END IF;
END $$;
