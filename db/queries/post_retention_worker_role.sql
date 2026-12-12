-- name: LocalWorkerRoleReady :one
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
    SELECT 'atlas_schema_revisions.atlas_schema_revisions'::text AS table_name, 'SELECT'::text AS access_type,
        ARRAY['version', 'applied', 'total', 'error'] AS column_names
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
    SELECT 'public.claim_post_retention_job(integer)' WHERE sqlc.arg(worker_kind)::smallint = 12
    UNION ALL SELECT 'public.renew_post_retention_job(uuid,uuid,integer,integer)' WHERE sqlc.arg(worker_kind)::smallint = 12
    UNION ALL SELECT 'public.prune_claimed_post_autosaves(uuid,uuid,integer)' WHERE sqlc.arg(worker_kind)::smallint = 12
    UNION ALL SELECT 'public.claim_media_verification_job(integer)' WHERE sqlc.arg(worker_kind)::smallint = 11
    UNION ALL SELECT 'public.renew_media_verification_job(uuid,uuid,integer,integer)' WHERE sqlc.arg(worker_kind)::smallint = 11
    UNION ALL SELECT 'public.read_media_verification_work(uuid,uuid,integer)' WHERE sqlc.arg(worker_kind)::smallint = 11
    UNION ALL SELECT 'public.complete_media_verification(uuid,uuid,integer,bytea,integer,integer)'
        WHERE sqlc.arg(worker_kind)::smallint = 11
    UNION ALL SELECT 'public.fail_media_verification(uuid,uuid,integer)' WHERE sqlc.arg(worker_kind)::smallint = 11
)
SELECT coalesce(
    sqlc.arg(worker_kind)::smallint IN (11, 12)
    AND (SELECT rolcanlogin AND NOT (rolsuper OR rolcreatedb OR rolcreaterole OR rolinherit OR rolreplication OR rolbypassrls)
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
        WHERE pronamespace IN (SELECT oid FROM user_schemas)
            AND (prosecdef OR EXISTS (SELECT 1 FROM pg_catalog.aclexplode(proacl) AS acl
                WHERE acl.grantee = (SELECT oid FROM role) AND acl.privilege_type = 'EXECUTE'))
            AND oid NOT IN (SELECT pg_catalog.to_regprocedure(signature) FROM functions
                WHERE pg_catalog.to_regprocedure(signature) IS NOT NULL)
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
                WHERE oid = pg_catalog.to_regprocedure(signature) AND NOT prosecdef)
    ), false
)::boolean AS ready;
