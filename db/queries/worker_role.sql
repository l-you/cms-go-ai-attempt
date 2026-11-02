-- name: IdentityWorkerRoleReady :one
WITH role AS MATERIALIZED (
    SELECT oid, rolcanlogin, rolsuper, rolcreatedb, rolcreaterole,
        rolinherit, rolreplication, rolbypassrls
    FROM pg_catalog.pg_roles WHERE rolname = current_user
), user_schemas AS (
    SELECT oid, nspowner FROM pg_catalog.pg_namespace
    WHERE nspname !~ '^pg_' AND nspname <> 'information_schema'
), relations AS (
    SELECT relation.oid FROM pg_catalog.pg_class AS relation
    WHERE relation.relnamespace IN (SELECT oid FROM user_schemas)
        AND relation.relkind IN ('r', 'p', 'v', 'm', 'f')
), expected AS (
    SELECT 'public.jobs'::text AS table_name, 'SELECT'::text AS access_type, NULL::text[] AS column_names
    UNION ALL SELECT 'public.job_attempts'::text, 'SELECT'::text, NULL::text[]
    UNION ALL SELECT 'public.jobs'::text, 'UPDATE'::text, ARRAY['job_state', 'attempt_count', 'lease_owner', 'lease_expires_at', 'updated_at', 'finished_at', 'error_class', 'next_run_at']
    UNION ALL SELECT 'public.job_attempts'::text, 'INSERT'::text, ARRAY['job_id', 'attempt_number', 'lease_owner', 'started_at', 'lease_expires_at']
    UNION ALL SELECT 'public.job_attempts'::text, 'UPDATE'::text, ARRAY['lease_expires_at', 'dispatched_at', 'outcome', 'finished_at', 'error_class', 'retry_at', 'retry_delay_ms', 'retry_minimum_ms']
    UNION ALL SELECT 'public.cms_users'::text, 'INSERT'::text, ARRAY['id', 'ory_identity_id', 'email', 'user_role', 'active']
    UNION ALL SELECT 'public.cms_users'::text, 'SELECT'::text, ARRAY['id']
    UNION ALL SELECT 'atlas_schema_revisions.atlas_schema_revisions'::text, 'SELECT'::text, ARRAY['version', 'applied', 'total', 'error']
), required AS (
    SELECT pg_catalog.to_regclass(expected.table_name) AS relation_id, attribute.attnum, expected.access_type
    FROM expected JOIN pg_catalog.pg_attribute AS attribute
        ON attribute.attrelid = pg_catalog.to_regclass(expected.table_name)
    WHERE attribute.attnum > 0 AND NOT attribute.attisdropped
        AND (expected.column_names IS NULL OR attribute.attname = ANY(expected.column_names))
), actual AS (
    SELECT relation.oid AS relation_id, attribute.attnum, permission.access_type
    FROM relations AS relation JOIN pg_catalog.pg_attribute AS attribute ON attribute.attrelid = relation.oid
    CROSS JOIN (SELECT unnest(ARRAY['SELECT', 'INSERT', 'UPDATE', 'REFERENCES']) AS access_type) AS permission
    WHERE attribute.attnum > 0 AND NOT attribute.attisdropped
        AND pg_catalog.has_column_privilege(relation.oid, attribute.attnum, permission.access_type)
), functions (signature) AS (
    VALUES
        ('public.apply_provision_identity_result(uuid,uuid,integer,uuid,text,smallint,uuid)'),
        ('public.fail_owned_job(uuid,uuid,smallint,integer,smallint)'),
        ('public.reschedule_owned_job(uuid,uuid,smallint,integer,integer,integer)')
)
SELECT coalesce(
    (SELECT rolcanlogin AND NOT (rolsuper OR rolcreatedb OR rolcreaterole OR rolinherit OR rolreplication OR rolbypassrls)
        FROM role)
    AND current_user = session_user
    AND EXISTS (SELECT 1 FROM pg_catalog.pg_stat_activity
        WHERE pid = pg_catalog.pg_backend_pid() AND usesysid = (SELECT oid FROM role))
    AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_auth_members WHERE member = (SELECT oid FROM role))
    AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_database
        WHERE datname = pg_catalog.current_database() AND datdba = (SELECT oid FROM role))
    AND NOT pg_catalog.has_database_privilege(pg_catalog.current_database(), 'CREATE')
    AND pg_catalog.has_schema_privilege('public', 'USAGE')
    AND pg_catalog.has_schema_privilege('atlas_schema_revisions', 'USAGE')
    AND NOT EXISTS (SELECT 1 FROM user_schemas
        WHERE nspowner = (SELECT oid FROM role) OR pg_catalog.has_schema_privilege(oid, 'CREATE')
            OR pg_catalog.has_schema_privilege(oid, 'USAGE WITH GRANT OPTION'))
    AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_class
        WHERE relnamespace IN (SELECT oid FROM user_schemas) AND relowner = (SELECT oid FROM role))
    AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_proc
        WHERE pronamespace IN (SELECT oid FROM user_schemas) AND proowner = (SELECT oid FROM role))
    AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_proc
        WHERE pronamespace IN (SELECT oid FROM user_schemas) AND prosecdef
            AND pg_catalog.has_function_privilege(oid, 'EXECUTE'))
    AND NOT EXISTS (SELECT 1 FROM expected WHERE pg_catalog.to_regclass(table_name) IS NULL)
    AND NOT EXISTS (SELECT * FROM required EXCEPT SELECT * FROM actual)
    AND NOT EXISTS (SELECT * FROM actual EXCEPT SELECT * FROM required)
    AND NOT EXISTS (SELECT 1 FROM actual
        WHERE pg_catalog.has_column_privilege(relation_id, attnum, access_type || ' WITH GRANT OPTION'))
    AND NOT EXISTS (
        SELECT 1 FROM relations CROSS JOIN (SELECT unnest(ARRAY['DELETE', 'TRUNCATE', 'TRIGGER', 'MAINTAIN']) AS access_type) AS p
        WHERE pg_catalog.has_table_privilege(relations.oid, p.access_type)
    )
    AND NOT EXISTS (
        SELECT 1 FROM functions
        WHERE pg_catalog.to_regprocedure(signature) IS NULL
            OR NOT coalesce(pg_catalog.has_function_privilege(pg_catalog.to_regprocedure(signature), 'EXECUTE'), false)
            OR coalesce(pg_catalog.has_function_privilege(pg_catalog.to_regprocedure(signature), 'EXECUTE WITH GRANT OPTION'), false)
            OR EXISTS (SELECT 1 FROM pg_catalog.pg_proc
                WHERE oid = pg_catalog.to_regprocedure(signature) AND prosecdef)
    ), false
)::boolean AS ready;
