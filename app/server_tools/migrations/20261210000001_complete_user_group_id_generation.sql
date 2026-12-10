-- 20261210000001_complete_user_group_id_generation.sql
-- Gives a missing group ID allocator to normal name-only administrator writes.
-- Connects existing group primary keys with a table-owned bigint sequence.
-- Runs after public seeds too, so preserved explicit group IDs cannot collide.
-- VERSION_DB: 9.13.19
-- VERSION_DB_OWNER: 20261210000009_record_database_release_user_group_ids.sql
-- COMPLETION_MARKER: user_group_id_generation

DO $user_group_id_generation$
DECLARE
    id_column record;
    table_owner name;
    owned_sequence text;
    next_id bigint;
    constant_expression text;
BEGIN
    -- One writer/schema barrier covers inspection, the initial floor and DDL.
    -- Do not consume or reset an existing allocator to test its behaviour.
    LOCK TABLE public.system_user_groups IN ACCESS EXCLUSIVE MODE;
    SELECT a.attnum, a.atttypid, a.attnotnull, a.attidentity, a.attgenerated,
           d.oid AS default_oid, pg_get_expr(d.adbin, d.adrelid) AS default_expression,
           pg_get_userbyid(c.relowner) AS owner_name
      INTO id_column
      FROM pg_catalog.pg_attribute a
      JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
      LEFT JOIN pg_catalog.pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
     WHERE a.attrelid = 'public.system_user_groups'::regclass
       AND a.attname = 'id' AND NOT a.attisdropped AND c.relkind = 'r';
    IF NOT FOUND OR id_column.atttypid <> 'bigint'::regtype
       OR NOT id_column.attnotnull OR id_column.attgenerated <> '' THEN
        RAISE EXCEPTION 'user group ID generation: unsupported id column';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_constraint
        WHERE conrelid = 'public.system_user_groups'::regclass AND contype = 'p'
          AND conkey = ARRAY[id_column.attnum]::smallint[]) THEN
        RAISE EXCEPTION 'user group ID generation: id must be the primary key';
    END IF;
    table_owner := id_column.owner_name;
    owned_sequence := pg_get_serial_sequence('public.system_user_groups', 'id');

    IF id_column.attidentity <> '' THEN
        IF id_column.default_oid IS NOT NULL OR owned_sequence IS NULL
           OR NOT EXISTS (SELECT 1 FROM pg_catalog.pg_depend
             WHERE classid = 'pg_catalog.pg_class'::regclass
               AND objid = owned_sequence::regclass AND deptype = 'i'
               AND refclassid = 'pg_catalog.pg_class'::regclass
               AND refobjid = 'public.system_user_groups'::regclass
               AND refobjsubid = id_column.attnum) THEN
            RAISE EXCEPTION 'user group ID generation: ambiguous identity allocator';
        END IF;
        -- PostgreSQL already owns this identity. Preserve its definition and state.
    ELSIF id_column.default_oid IS NOT NULL THEN
        -- Refuse only recognized constants, never run or classify an authored
        -- function by its volatility label. Unknown site expressions stay opaque;
        -- preserving them is not a new claim that they always allocate safe IDs.
        constant_expression := regexp_replace(id_column.default_expression, '[[:space:]()]', '', 'g');
        IF constant_expression ~* '^(NULL|[+-]?[0-9]+([.][0-9]+)?|''[+-]?[0-9]+([.][0-9]+)?'')(::(pg_catalog[.])?(smallint|integer|bigint|numeric|int2|int4|int8))*$'
           OR constant_expression ~ '^[0-9]+([+*/%^-][0-9]+)+$' THEN
            RAISE EXCEPTION 'user group ID generation: default is not an allocator';
        END IF;
        -- Site defaults may be shared sequences or authored allocator functions.
        -- Preserve their expressions, dependencies, ownership, ACLs and issued IDs.
    ELSE
        IF owned_sequence IS NOT NULL
           OR to_regclass('public.system_user_groups_id_seq') IS NOT NULL THEN
            RAISE EXCEPTION 'user group ID generation: conflicting sequence; no adoption';
        END IF;
        IF EXISTS (SELECT 1 FROM pg_catalog.pg_trigger
            WHERE tgrelid = 'public.system_user_groups'::regclass
              AND NOT tgisinternal AND tgenabled <> 'D'
              AND (tgtype & 7) = 7) THEN
            RAISE EXCEPTION 'user group ID generation: unreviewed before-insert allocator';
        END IF;
        SELECT GREATEST(COALESCE(max(id), 0), 0) INTO next_id
          FROM public.system_user_groups;
        IF next_id = 9223372036854775807 THEN
            RAISE EXCEPTION 'user group ID generation: bigint ID space exhausted';
        END IF;
        next_id := next_id + 1;
        -- START WITH is transactional for this newly created sequence. Never
        -- setval an existing sequence: its issued/ahead state belongs to the site.
        EXECUTE format('CREATE SEQUENCE public.system_user_groups_id_seq AS bigint START WITH %s', next_id);
        EXECUTE format('ALTER SEQUENCE public.system_user_groups_id_seq OWNER TO %I', table_owner);
        ALTER SEQUENCE public.system_user_groups_id_seq OWNED BY public.system_user_groups.id;
        ALTER TABLE public.system_user_groups ALTER COLUMN id
            SET DEFAULT nextval('public.system_user_groups_id_seq'::regclass);
    END IF;

    INSERT INTO public.system_data_repair_records (migration, action, detail)
    SELECT 'user_group_id_generation', 'completed',
           jsonb_build_object('file', '20261210000001_complete_user_group_id_generation.sql')
     WHERE NOT EXISTS (SELECT 1 FROM public.system_data_repair_records
        WHERE migration = 'user_group_id_generation' AND action = 'completed');
END
$user_group_id_generation$;
