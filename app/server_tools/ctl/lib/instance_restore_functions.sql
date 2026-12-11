-- instance_restore_functions.sql
-- Copies all matching routine owners and effective execution ACLs before swap.
-- Rejects unknown unmatched definers, using the runtime policy's reviewed list.
-- Catalogue verification catches grants silently refused by PostgreSQL.
SET search_path=pg_catalog;
DO $$
DECLARE p record; original jsonb; wanted jsonb; actual jsonb; reviewed jsonb;
BEGIN
    SELECT policy INTO reviewed FROM restore_reviewed_definers;
    -- The lookup path is part of a reviewed function. A backup from before the lookup
    -- path migration gets the reviewed path here, whatever its ledger says and whether
    -- or not the next start runs migrations. A function the target already has is not
    -- reviewed below, so its path is set from any other value too. Only exact reviewed
    -- bodies and identities qualify; every other difference is left to the review.
    FOR p IN SELECT f.oid::regprocedure::text AS identity,substr(entry.path,length('search_path=')+1) AS path
             FROM (SELECT 'public' AS schema_name,e->>'name' AS name,e->>'arguments' AS arguments,e->>'body_md5' AS body,
                          e->'config'->>0 AS path,e->'previous_config' AS previous
                   FROM jsonb_each(reviewed) b CROSS JOIN LATERAL jsonb_array_elements(COALESCE(b.value->'article_helpers','[]')) e
                   WHERE e ? 'previous_config'
                   UNION
                   SELECT b.value->>'schema',b.value->>'name',b.value->>'argument_types',b.key,
                          b.value->>'search_path',jsonb_build_array(b.value->'previous_search_path')
                   FROM jsonb_each(reviewed) b WHERE b.value ? 'previous_search_path') entry
             JOIN pg_namespace n ON n.nspname=entry.schema_name
             JOIN pg_proc f ON f.pronamespace=n.oid AND f.proname=entry.name
              AND oidvectortypes(f.proargtypes)=entry.arguments AND md5(f.prosrc)=entry.body
             WHERE NOT EXISTS(SELECT 1 FROM unnest(f.proconfig) s WHERE s=entry.path)
               AND (COALESCE(to_jsonb(f.proconfig),'[]')=entry.previous
                OR EXISTS(SELECT 1 FROM restore_original_functions known WHERE known.identity=f.oid::regprocedure::text))
    LOOP
        EXECUTE format('ALTER FUNCTION %s SET search_path = %s',p.identity,p.path);
    END LOOP;
    -- Portable dumps omit ACLs, so imported trigger functions acquire PUBLIC
    -- EXECUTE. Restore owner-only execution for exact reviewed article and
    -- account-name bodies before the full review below. No candidate is accepted
    -- here: a changed body, helper or attachment still refuses the transaction.
    -- The reviewed legacy trigger gets the same owner-only execution.
    FOR p IN SELECT f.oid::regprocedure::text AS identity,r.rolname AS owner_name
             FROM pg_proc f JOIN pg_namespace n ON n.oid=f.pronamespace
             JOIN pg_roles r ON r.oid=f.proowner
             WHERE f.prosecdef AND f.prorettype='trigger'::regtype
               AND NOT EXISTS(SELECT 1 FROM restore_original_functions original WHERE original.identity=f.oid::regprocedure::text)
               AND EXISTS(SELECT 1 FROM jsonb_each(reviewed) b
                 WHERE (COALESCE((b.value->>'article_function')::boolean,false)
                   OR COALESCE((b.value->>'account_trigger')::boolean,false)
                   OR COALESCE((b.value->>'legacy_trigger')::boolean,false)
                   OR COALESCE((b.value->>'row_comment_delete')::boolean,false))
                  AND b.key=md5(f.prosrc) AND b.value->>'schema'=n.nspname
                  AND b.value->>'name'=f.proname AND b.value->>'argument_types'=oidvectortypes(f.proargtypes))
    LOOP
        PERFORM pg_temp.restore_acl('FUNCTION',p.identity,jsonb_build_array(jsonb_build_object(
            'grantor',p.owner_name,'grantee',p.owner_name,'privilege','EXECUTE','grantable',false)),p.owner_name);
    END LOOP;
    FOR p IN SELECT f.*,n.nspname,l.lanname,f.oid::regprocedure::text AS identity,
                    r.rolname AS owner_name,
                    CASE f.prokind WHEN 'p' THEN 'PROCEDURE' WHEN 'a' THEN 'AGGREGATE' ELSE 'FUNCTION' END AS kind
             FROM pg_proc f JOIN pg_namespace n ON n.oid=f.pronamespace
             JOIN pg_roles r ON r.oid=f.proowner JOIN pg_language l ON l.oid=f.prolang
             WHERE f.prokind IN ('f','w','p','a')
    LOOP
        SELECT info INTO original FROM restore_original_functions WHERE identity=p.identity;
        IF original IS NULL THEN
            IF p.prosecdef AND NOT EXISTS (
                SELECT 1 FROM jsonb_each(reviewed) b
                WHERE b.key=md5(p.prosrc) AND b.value->>'schema'=p.nspname
                  AND b.value->>'name'=p.proname
                  AND b.value->>'argument_types'=oidvectortypes(p.proargtypes)
                  AND ((COALESCE((b.value->>'legacy_trigger')::boolean,false)
                    AND p.prorettype='trigger'::regtype AND p.lanname='plpgsql' AND p.provolatile='v' AND p.pronargs=0
                    AND NOT EXISTS(SELECT 1 FROM unnest(p.proconfig) s WHERE s LIKE 'search_path=%')
                    AND NOT EXISTS(SELECT 1 FROM aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) acl
                      WHERE acl.grantee<>p.proowner OR acl.privilege_type<>'EXECUTE')
                    AND EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid JOIN pg_namespace n ON n.oid=c.relnamespace
                      WHERE t.tgfoid=p.oid AND NOT t.tgisinternal AND n.nspname='public'
                      AND c.relname='systemview_role_table_privileges' AND c.relkind='v' AND c.relowner=p.proowner)
                    AND NOT EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid JOIN pg_namespace n ON n.oid=c.relnamespace
                      WHERE t.tgfoid=p.oid AND (n.nspname<>'public' OR c.relname<>'systemview_role_table_privileges' OR c.relowner<>p.proowner)))
                   OR (COALESCE((b.value->>'account_trigger')::boolean,false) AND p.prorettype='trigger'::regtype
 AND p.lanname='plpgsql' AND p.provolatile='v' AND p.pronargs=0
 AND p.proconfig=ARRAY['search_path=pg_catalog, pg_temp']::text[]
 AND NOT EXISTS(SELECT 1 FROM aclexplode(coalesce(p.proacl,acldefault('f',p.proowner))) acl
   WHERE acl.grantee<>p.proowner OR acl.privilege_type<>'EXECUTE')
 AND EXISTS(SELECT 1 FROM pg_trigger t WHERE t.tgfoid=p.oid AND NOT t.tgisinternal)
 AND NOT EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid JOIN pg_namespace ns ON ns.oid=c.relnamespace
   WHERE t.tgfoid=p.oid AND (NOT pg_has_role(p.proowner,c.relowner,'MEMBER') OR NOT (
     p.proname='app_enforce_administrator_names_differ' AND (
       ns.nspname='public' AND c.relname='system_users' AND t.tgname='app_users_names_differ' AND t.tgtype=17
       OR ns.nspname='public' AND c.relname='system_user_group_memberships' AND t.tgname='app_memberships_names_differ' AND t.tgtype=21
       OR ns.nspname='restricted' AND c.relname='users_restricted' AND t.tgname='app_credentials_names_differ' AND t.tgtype=21)
     OR p.proname='app_describe_account_name_setting' AND ns.nspname='public' AND c.relname='system_config'
       AND t.tgname='app_account_name_setting_description' AND t.tgtype=19)))
 AND EXISTS(SELECT 1 FROM pg_proc helper JOIN pg_namespace ns ON ns.oid=helper.pronamespace
   JOIN pg_language helper_language ON helper_language.oid=helper.prolang
   WHERE ns.nspname='public' AND helper.proname='app_requires_distinct_account_names'
   AND oidvectortypes(helper.proargtypes)='bigint' AND NOT helper.prosecdef
   AND helper_language.lanname='sql' AND helper.provolatile='s' AND helper.prorettype='boolean'::regtype AND NOT helper.proretset
   AND helper.proowner=p.proowner AND helper.proconfig=ARRAY['search_path=pg_catalog, public']::text[]
   AND md5(helper.prosrc)='071d19378af50082c673808a48e86525'))
                   OR (COALESCE((b.value->>'article_function')::boolean,false) AND p.lanname='plpgsql' AND p.provolatile='v'
 AND p.proconfig=ARRAY['search_path=pg_catalog, public, pg_temp']::text[]
 AND p.proowner=(SELECT relowner FROM pg_class WHERE oid=to_regclass('public.system_db_tables'))
 AND jsonb_typeof(b.value->'article_helpers')='array'
 AND jsonb_array_length(b.value->'article_helpers')=22
 AND NOT EXISTS(SELECT 1 FROM jsonb_array_elements(b.value->'article_helpers') e WHERE NOT EXISTS(
   SELECT 1 FROM pg_proc h JOIN pg_namespace ns ON ns.oid=h.pronamespace JOIN pg_language hl ON hl.oid=h.prolang
   WHERE ns.nspname='public' AND h.proname=e->>'name' AND oidvectortypes(h.proargtypes)=e->>'arguments'
    AND md5(h.prosrc)=e->>'body_md5' AND h.proowner=p.proowner AND h.prosecdef=(e->>'definer')::boolean
    AND hl.lanname=e->>'language' AND h.provolatile::text=e->>'volatility'
    AND h.prorettype::regtype::text=e->>'returns' AND h.proretset=COALESCE((e->>'set')::boolean,false)
    AND COALESCE(to_jsonb(h.proconfig),'[]')=e->'config'))
 AND ((p.proname='app_lock_article_dataset_uid' AND oidvectortypes(p.proargtypes)='integer' AND p.prorettype='boolean'::regtype AND NOT p.proretset)
  OR (p.prorettype='trigger'::regtype AND p.pronargs=0
   AND NOT EXISTS(SELECT 1 FROM aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) acl
    WHERE acl.grantee<>p.proowner OR acl.privilege_type<>'EXECUTE')
   AND (SELECT count(*) FROM pg_trigger t WHERE t.tgfoid=p.oid)=jsonb_array_length(b.value->'article_attachments')
   AND NOT EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid JOIN pg_namespace ns ON ns.oid=c.relnamespace
    WHERE t.tgfoid=p.oid AND NOT EXISTS(SELECT 1 FROM jsonb_array_elements(b.value->'article_attachments') a
     WHERE ns.nspname='public' AND c.relname=a->>'table' AND c.relowner=p.proowner
      AND t.tgname=a->>'name' AND t.tgtype=(a->>'type')::integer AND NOT t.tgisinternal AND t.tgenabled='O'
      AND t.tgnargs=0 AND t.tgqual IS NULL AND t.tgdeferrable=(a->>'deferred')::boolean AND t.tginitdeferred=(a->>'deferred')::boolean
      AND COALESCE((SELECT jsonb_agg(att.attname ORDER BY att.attname) FROM unnest(t.tgattr::smallint[]) col
       JOIN pg_attribute att ON att.attrelid=t.tgrelid AND att.attnum=col),'[]')=a->'columns')))))
                   OR (COALESCE((b.value->>'row_comment_delete')::boolean,false) AND p.prorettype='trigger'::regtype AND p.lanname='plpgsql'
 AND p.provolatile='v' AND p.pronargs=0 AND NOT p.proretset
 AND p.proconfig=ARRAY['search_path=pg_catalog, pg_temp']::text[]
 AND pg_has_role(p.proowner,(SELECT c.relowner FROM pg_class c JOIN pg_namespace ns ON ns.oid=c.relnamespace WHERE ns.nspname='public' AND c.relname='system_comments'),'MEMBER')
 AND (md5(p.prosrc)<>'a6de57326e1384c7bd6c0a7bc6efd3b3' OR (
   SELECT count(*)=2 AND COALESCE(bool_and(pg_has_role(p.proowner,c.relowner,'MEMBER')),false)
   FROM pg_class c JOIN pg_namespace ns ON ns.oid=c.relnamespace
   WHERE ns.nspname='public' AND c.relname IN ('system_row_ai_chat_anchors','system_row_ai_conversations')))
 AND NOT EXISTS(SELECT 1 FROM aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) acl
   WHERE acl.grantee<>p.proowner OR acl.privilege_type<>'EXECUTE')
 AND NOT EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid JOIN pg_namespace ns ON ns.oid=c.relnamespace
   WHERE t.tgfoid=p.oid AND NOT (ns.nspname='public' AND c.relkind='r' AND NOT c.relispartition
     AND pg_has_role(p.proowner,c.relowner,'MEMBER') AND c.relname NOT IN ('system_comments','system_users','system_user_group_memberships','system_row_ai_chat_anchors','system_row_ai_conversations')
     AND ((t.tgname='remove_deleted_row_comments' AND t.tgtype=9)
       OR (md5(p.prosrc)='a6de57326e1384c7bd6c0a7bc6efd3b3'
         AND t.tgname='remove_rekeyed_row_chat' AND t.tgtype=17
         AND t.tgattr[0]=(SELECT attnum FROM pg_attribute WHERE attrelid=c.oid AND attname='id' AND NOT attisdropped)
         AND cardinality(t.tgattr::smallint[])=1))
     AND NOT t.tgisinternal AND t.tgenabled IN ('O','A')
     AND t.tgnargs=0 AND t.tgqual IS NULL AND NOT t.tgdeferrable AND NOT t.tginitdeferred
     AND t.tgoldtable IS NULL AND t.tgnewtable IS NULL
     AND EXISTS(SELECT 1 FROM pg_constraint k JOIN pg_attribute a ON a.attrelid=c.oid AND k.conkey=ARRAY[a.attnum]
       WHERE k.conrelid=c.oid AND k.contype='p' AND a.attname='id' AND NOT a.attisdropped
         AND a.atttypid IN ('smallint'::regtype,'integer'::regtype,'bigint'::regtype)))))
                   OR (NOT COALESCE((b.value->>'row_comment_delete')::boolean,false)
                    AND NOT COALESCE((b.value->>'legacy_trigger')::boolean,false)
                    AND NOT COALESCE((b.value->>'account_trigger')::boolean,false)
                    AND NOT COALESCE((b.value->>'article_function')::boolean,false)
                    AND p.lanname='sql' AND p.provolatile IN ('s','i')
                    AND (SELECT array_agg(s) FROM unnest(p.proconfig) s WHERE s LIKE 'search_path=%')=ARRAY[b.value->>'search_path']))
            ) THEN RAISE EXCEPTION 'unmatched SECURITY DEFINER function %',p.identity;
            END IF;
            CONTINUE;
        END IF;
        wanted := original->'acl';
        SELECT COALESCE(jsonb_agg(jsonb_build_object('grantor',g.rolname,'grantee',COALESCE(r.rolname,'PUBLIC'),
                   'privilege',a.privilege_type,'grantable',a.is_grantable)
                   ORDER BY a.grantor,a.grantee,a.privilege_type,a.is_grantable),'[]'::jsonb)
          INTO actual FROM aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) a
          JOIN pg_roles g ON g.oid=a.grantor LEFT JOIN pg_roles r ON r.oid=a.grantee;
        IF p.owner_name<>original->>'owner' OR actual<>wanted THEN
            EXECUTE format('ALTER %s %s OWNER TO %I',p.kind,CASE WHEN p.prokind='a' AND p.pronargs=0 THEN left(p.identity,length(p.identity)-2)||'(*)' ELSE p.identity END,original->>'owner');
            PERFORM pg_temp.restore_acl(CASE WHEN p.prokind='p' THEN 'PROCEDURE' ELSE 'FUNCTION' END,p.identity,wanted,original->>'owner');
        END IF;
    END LOOP;
    -- Check all matching functions, including definer owners, after replay.
    FOR p IN SELECT f.*,f.oid::regprocedure::text AS identity,r.rolname AS owner_name
             FROM pg_proc f JOIN pg_roles r ON r.oid=f.proowner WHERE f.prokind IN ('f','w','p','a') LOOP
        SELECT info INTO original FROM restore_original_functions WHERE identity=p.identity;
        IF original IS NULL THEN CONTINUE; END IF;
        SELECT COALESCE(jsonb_agg(jsonb_build_object('grantor',g.rolname,'grantee',COALESCE(r.rolname,'PUBLIC'),
                   'privilege',a.privilege_type,'grantable',a.is_grantable)
                   ORDER BY a.grantor,a.grantee,a.privilege_type,a.is_grantable),'[]'::jsonb)
          INTO actual FROM aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) a
          JOIN pg_roles g ON g.oid=a.grantor LEFT JOIN pg_roles r ON r.oid=a.grantee;
        IF p.owner_name<>original->>'owner' OR actual<>original->'acl' THEN
            RAISE EXCEPTION 'function security verification differs: %',p.identity;
        END IF;
    END LOOP;
END $$;
