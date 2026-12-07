-- 20261207009400_strict_administrator_rule.sql
-- Makes public.app_is_administrator_account the one administrator rule (owner decision K94): a
-- member of the administrators group whose account is open and whose administrator access is on.
-- It runs with its owner's rights and answers only true or false, so every request pool can ask it
-- without reading account rows itself; the administrators group's row-access rules count only for
-- an account that meets it. The account-name protection keeps its broader rule, byte for byte, in
-- its own helper: closing an account or turning administrator access off never lets its display
-- and sign-in names become equal, and reopening one is still checked.
-- VERSION_DB: 9.13.15
-- VERSION_DB_OWNER: 20261207009401_record_database_release_strict_administrator_rule.sql
-- COMPLETION_MARKER: k94_strict_administrator_rule
-- FINAL_CHECK: public.app_check_login_name_protections()

    CREATE OR REPLACE FUNCTION public.app_requires_distinct_account_names(account_id bigint)
    RETURNS boolean LANGUAGE sql STABLE SECURITY INVOKER SET search_path = pg_catalog, public AS $fn$
        SELECT EXISTS (SELECT 1 FROM public.system_users account WHERE account.id = account_id
            AND (account.admin_access_allowed IS TRUE OR EXISTS (
                SELECT 1 FROM public.system_user_group_memberships membership
                WHERE membership.user_id = account.id AND membership.group_id = 1)))
    $fn$;
    GRANT EXECUTE ON FUNCTION public.app_requires_distinct_account_names(bigint) TO PUBLIC;

    CREATE OR REPLACE FUNCTION public.app_enforce_administrator_names_differ()
    RETURNS trigger LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $fn$
    DECLARE account_id bigint; display text; login text; name_write boolean := false;
    BEGIN
        IF TG_TABLE_NAME = 'system_user_group_memberships' THEN
            account_id := NEW.user_id;
        ELSE
            account_id := NEW.id;
            IF TG_TABLE_NAME = 'system_users' THEN
                name_write := NEW.username IS DISTINCT FROM OLD.username;
            ELSIF TG_OP = 'INSERT' THEN
                name_write := true;
            ELSE
                name_write := NEW.login_name IS DISTINCT FROM OLD.login_name;
            END IF;
        END IF;
        -- Lock and read are separate statements: a waiter gets a fresh RC snapshot.
        -- NO KEY UPDATE is compatible with membership foreign-key KEY SHARE locks.
        PERFORM 1 FROM public.system_users WHERE id = account_id FOR NO KEY UPDATE;
        -- Publish a tuple version for cross-table writes too. A lock alone leaves
        -- an older RR snapshot able to miss a committed credential/membership write.
        -- Touching a non-key column avoids both a key-lock upgrade and recursive name/flag triggers.
        IF TG_TABLE_NAME <> 'system_users' THEN
            UPDATE public.system_users SET updated = updated WHERE id = account_id;
        END IF;
        SELECT account.username, credentials.login_name INTO display, login
        FROM public.system_users account JOIN restricted.users_restricted credentials USING (id)
        WHERE account.id = account_id;
        IF lower(btrim(display)) = lower(btrim(login)) THEN
            IF public.app_requires_distinct_account_names(account_id) THEN
                RAISE EXCEPTION 'administrator_names_differ' USING ERRCODE = '23514', CONSTRAINT = 'administrator_names_differ';
            ELSIF name_write AND coalesce((SELECT boolean_value FROM public.system_config
                WHERE key = 'display_name_may_equal_login_name'), true) IS FALSE THEN
                RAISE EXCEPTION 'user_names_differ' USING ERRCODE = '23514', CONSTRAINT = 'user_names_differ';
            END IF;
        END IF;
        RETURN NEW;
    END $fn$;
    REVOKE ALL ON FUNCTION public.app_enforce_administrator_names_differ() FROM PUBLIC;

    CREATE OR REPLACE FUNCTION public.app_describe_account_name_setting()
    RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $fn$
    DECLARE equal_count bigint;
    BEGIN
        SELECT count(*) INTO equal_count FROM public.system_users account
        JOIN restricted.users_restricted credentials USING (id)
        WHERE NOT public.app_requires_distinct_account_names(account.id)
            AND lower(btrim(account.username)) = lower(btrim(credentials.login_name));
        NEW.creation_spec := format('%s: ordinary credentialed accounts with equal display and login names: %s. '
            'Existing equal names remain until a name is changed; administrators always use different names.',
            current_date, equal_count);
        RETURN NEW;
    END $fn$;
    REVOKE ALL ON FUNCTION public.app_describe_account_name_setting() FROM PUBLIC;

    CREATE OR REPLACE FUNCTION public.app_check_login_name_protections()
    RETURNS SETOF text LANGUAGE plpgsql SECURITY INVOKER SET search_path = pg_catalog, pg_temp AS $fn$
    DECLARE item record; fn_oid oid; column_ok boolean;
    BEGIN
        SELECT EXISTS (SELECT 1 FROM pg_catalog.pg_attribute
            WHERE attrelid = 'restricted.users_restricted'::regclass AND attname = 'login_name'
                AND NOT attisdropped AND atttypid = 'text'::regtype AND attnotnull) INTO column_ok;
        IF NOT column_ok THEN RETURN NEXT 'login_name: missing text NOT NULL column'; END IF;
        FOR item IN SELECT * FROM (VALUES
            ('restricted.uq_users_restricted_login_name_lower', 'restricted.users_restricted', 'lower(login_name)'),
            ('public.uq_system_users_username_lower', 'public.system_users', 'lower((username)::text)')
        ) AS expected(index_name, table_name, expression)
        LOOP
            IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_index idx
                JOIN pg_catalog.pg_class relation ON relation.oid = idx.indexrelid
                JOIN pg_catalog.pg_am method ON method.oid = relation.relam
                WHERE idx.indexrelid = to_regclass(item.index_name) AND idx.indrelid = to_regclass(item.table_name)
                    AND idx.indisunique AND idx.indisvalid AND idx.indisready AND idx.indpred IS NULL
                    AND idx.indnatts = 1 AND idx.indnkeyatts = 1 AND method.amname = 'btree'
                    AND pg_get_indexdef(idx.indexrelid, 1, false) = CASE
                        WHEN item.table_name = 'public.system_users' AND EXISTS (
                            SELECT 1 FROM pg_catalog.pg_attribute WHERE attrelid = idx.indrelid
                                AND attname = 'username' AND atttypid = 'text'::regtype)
                        THEN 'lower(username)' ELSE item.expression END) THEN
                RETURN NEXT item.index_name || ': invalid unique lower-name index';
            END IF;
        END LOOP;
        FOR item IN SELECT * FROM (VALUES
            ('public.system_users', 'app_users_names_differ', 17, ARRAY['admin_access_allowed','username']::text[],
                'app_enforce_administrator_names_differ', false),
            ('public.system_user_group_memberships', 'app_memberships_names_differ', 21, '{}'::text[],
                'app_enforce_administrator_names_differ', false),
            ('restricted.users_restricted', 'app_credentials_names_differ', 21, ARRAY['id','login_name']::text[],
                'app_enforce_administrator_names_differ', false),
            ('public.system_config', 'app_account_name_setting_description', 19, '{}'::text[],
                'app_describe_account_name_setting', true)
        ) AS expected(table_name, trigger_name, kind, columns, function_name, conditional)
        LOOP
            IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_trigger trigger
                WHERE trigger.tgrelid = to_regclass(item.table_name) AND trigger.tgname = item.trigger_name
                    AND NOT trigger.tgisinternal AND trigger.tgenabled = 'O' AND trigger.tgtype = item.kind
                    AND trigger.tgfoid = to_regprocedure('public.' || item.function_name || '()')
                    AND trigger.tgnargs = 0 AND NOT trigger.tgdeferrable AND NOT trigger.tginitdeferred
                    AND (SELECT coalesce(array_agg(att.attname::text ORDER BY att.attname), '{}'::text[])
                        FROM pg_catalog.pg_attribute att WHERE att.attrelid = trigger.tgrelid
                            AND att.attnum = ANY(trigger.tgattr::smallint[])) = item.columns
                    AND CASE WHEN item.conditional THEN
                        regexp_replace(lower(substring(pg_get_triggerdef(trigger.oid, true)
                            FROM ' WHEN (.*) EXECUTE FUNCTION ')), '[[:space:]()]|::text', '', 'g') =
                        'new.key=''display_name_may_equal_login_name''andold.boolean_valueisdistinctfromnew.boolean_value'
                        ELSE trigger.tgqual IS NULL END) THEN
                RETURN NEXT item.trigger_name || ': invalid enabled row trigger';
            END IF;
        END LOOP;
        FOR item IN SELECT * FROM (VALUES
            ('app_requires_distinct_account_names(bigint)', false, 'search_path=pg_catalog, public', true),
            ('app_next_admin_display_name(text,text[])', false, 'search_path=pg_catalog, public', true),
            ('app_enforce_administrator_names_differ()', true, 'search_path=pg_catalog, pg_temp', false),
            ('app_describe_account_name_setting()', true, 'search_path=pg_catalog, pg_temp', false),
            ('app_check_login_name_protections()', false, 'search_path=pg_catalog, pg_temp', false)
        ) AS expected(signature, definer, config, public_execute)
        LOOP
            fn_oid := to_regprocedure('public.' || item.signature);
            IF fn_oid IS NULL THEN
                RETURN NEXT item.signature || ': missing function';
            ELSE
                IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_proc WHERE oid = fn_oid
                    AND prosecdef = item.definer AND proconfig = ARRAY[item.config]) THEN
                    RETURN NEXT item.signature || ': invalid security or search_path';
                END IF;
                IF EXISTS (SELECT 1 FROM pg_catalog.pg_proc fn
                    CROSS JOIN LATERAL aclexplode(coalesce(fn.proacl, acldefault('f', fn.proowner))) acl
                    WHERE fn.oid = fn_oid AND (acl.privilege_type <> 'EXECUTE'
                        OR (acl.grantee <> fn.proowner AND (NOT item.public_execute OR acl.grantee <> 0))
                        OR (acl.grantee = 0 AND acl.is_grantable)))
                    OR NOT EXISTS (SELECT 1 FROM pg_catalog.pg_proc fn
                        CROSS JOIN LATERAL aclexplode(coalesce(fn.proacl, acldefault('f', fn.proowner))) acl
                        WHERE fn.oid = fn_oid AND acl.grantee = fn.proowner AND acl.privilege_type = 'EXECUTE')
                    OR item.public_execute <> EXISTS (SELECT 1 FROM pg_catalog.pg_proc fn
                        CROSS JOIN LATERAL aclexplode(coalesce(fn.proacl, acldefault('f', fn.proowner))) acl
                        WHERE fn.oid = fn_oid AND acl.grantee = 0 AND acl.privilege_type = 'EXECUTE') THEN
                    RETURN NEXT item.signature || ': invalid full execute ACL';
                END IF;
            END IF;
        END LOOP;
        IF NOT EXISTS (SELECT 1 FROM public.system_config WHERE key = 'display_name_may_equal_login_name'
            AND value_type = 2 AND boolean_value IS NOT NULL) THEN
            RETURN NEXT 'display_name_may_equal_login_name: missing non-NULL boolean setting';
        END IF;
        IF column_ok THEN
            RETURN QUERY SELECT 'administrator_names_differ: account id ' || account.id
            FROM public.system_users account JOIN restricted.users_restricted credentials USING (id)
            WHERE (account.admin_access_allowed IS TRUE OR EXISTS (
                SELECT 1 FROM public.system_user_group_memberships membership
                WHERE membership.user_id = account.id AND membership.group_id = 1))
                AND lower(btrim(account.username)) = lower(btrim(credentials.login_name));
        END IF;
    END $fn$;
    REVOKE ALL ON FUNCTION public.app_check_login_name_protections() FROM PUBLIC;

CREATE OR REPLACE FUNCTION public.app_is_administrator_account(account_id bigint)
RETURNS boolean LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp AS $fn$
    SELECT EXISTS (SELECT 1 FROM public.system_users account
        WHERE account.id = account_id AND account.id > 1
            AND account.enabled IS TRUE AND account.admin_access_allowed IS TRUE
            AND EXISTS (SELECT 1 FROM public.system_user_group_memberships membership
                WHERE membership.user_id = account.id AND membership.group_id = 1))
$fn$;
GRANT EXECUTE ON FUNCTION public.app_is_administrator_account(bigint) TO PUBLIC;
COMMENT ON FUNCTION public.app_is_administrator_account(bigint) IS
    'The one administrator rule (K94): administrators group, open account and administrator access. Owner rights, true or false only.';

CREATE OR REPLACE FUNCTION public.resolve_effective_row_access(
    target_table_name TEXT,
    target_row_id BIGINT,
    actor_user_id BIGINT,
    requested_action TEXT,
    broader_policy_allows BOOLEAN,
    actor_is_admin BOOLEAN DEFAULT FALSE
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $fn$
    SELECT CASE
        WHEN actor_is_admin THEN TRUE
        ELSE COALESCE((
            SELECT CASE
                WHEN bool_or(rules.effect = 'deny') THEN FALSE
                WHEN bool_or(rules.effect = 'allow') THEN TRUE
                ELSE NULL
            END
            FROM public.system_row_access_rules AS rules
            JOIN public.system_permission_actions AS actions
              ON actions.id = rules.action_id
             AND actions.enabled IS TRUE
             AND actions.scope_type = 'row'
            JOIN public.system_db_tables AS tables
              ON tables.table_uid = rules.table_uid
            WHERE tables.table_name = target_table_name
              AND COALESCE(NULLIF(tables.schema_name, ''), 'public') = 'public'
              AND rules.row_id = target_row_id
              AND actions.action_key = requested_action
              AND rules.valid_from <= now()
              AND (rules.valid_until IS NULL OR rules.valid_until > now())
              AND (
                  rules.user_id = actor_user_id
                  OR rules.group_id IN (
                      SELECT memberships.group_id
                      FROM public.system_user_group_memberships AS memberships
                      WHERE memberships.user_id = actor_user_id
                        AND (memberships.group_id <> 1
                             OR public.app_is_administrator_account(actor_user_id))
                  )
              )
        ), COALESCE(broader_policy_allows, FALSE))
    END;
$fn$;

DO $k94_strict_administrator_rule$
DECLARE findings text;
BEGIN
    SELECT string_agg(finding, '; ') INTO findings FROM public.app_check_login_name_protections() AS finding;
    IF findings IS NOT NULL THEN RAISE EXCEPTION 'login-name protections failed: %', findings; END IF;
END
$k94_strict_administrator_rule$;

-- BOOTSTRAP_AFTER_DATA_SEED
INSERT INTO public.system_data_repair_records (migration, action, detail)
SELECT 'k94_strict_administrator_rule', 'completed', jsonb_build_object('file','20261207009400_strict_administrator_rule.sql')
WHERE NOT EXISTS (
    SELECT 1 FROM public.system_data_repair_records WHERE migration='k94_strict_administrator_rule' AND action='completed'
);
