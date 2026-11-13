-- name: APIRoleReady :one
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
    SELECT 'public.locales'::text AS table_name, 'SELECT'::text AS access_type,
        ARRAY['code', 'enabled', 'is_default', 'display_name', 'display_order', 'search_config'] AS column_names
    UNION ALL SELECT 'public.cms_users'::text, 'SELECT'::text, ARRAY['id', 'ory_identity_id', 'email', 'user_role', 'active']
    UNION ALL SELECT 'public.cms_users'::text, 'UPDATE'::text, ARRAY['active', 'user_role', 'updated_at']
    UNION ALL SELECT 'public.job_attempts'::text, 'SELECT'::text, ARRAY['job_id', 'attempt_number', 'finished_at', 'outcome']
    UNION ALL SELECT 'public.jobs'::text, 'SELECT'::text, NULL::text[]
    UNION ALL SELECT 'public.jobs'::text, 'INSERT'::text, ARRAY['id', 'job_kind', 'semantic_key', 'payload', 'created_by']
    UNION ALL SELECT 'public.idempotency_keys'::text, 'SELECT'::text, NULL::text[]
    UNION ALL SELECT 'public.idempotency_keys'::text, 'INSERT'::text, ARRAY['actor_id', 'operation_code', 'command_id', 'request_hash']
    UNION ALL SELECT 'public.idempotency_keys'::text, 'UPDATE'::text, ARRAY['command_state', 'result_job_id', 'result_user_id', 'completed_at', 'result_author_id', 'result_author_global_revision_id', 'result_author_locale_revision_id', 'author_translation_unchanged', 'author_shared_unchanged', 'result_tag_id', 'result_tag_global_revision_id', 'result_tag_locale_revision_id', 'tag_write_unchanged', 'result_external_link_id', 'result_external_link_global_revision_id', 'result_external_link_locale_revision_id']
    UNION ALL SELECT 'public.audit_events'::text, 'SELECT'::text, NULL::text[]
    UNION ALL SELECT 'public.audit_events'::text, 'INSERT'::text, ARRAY['id', 'actor_id', 'operation_code', 'action_code', 'target_type', 'target_id', 'target_user_id', 'target_author_id', 'target_tag_id', 'target_external_link_id', 'command_id', 'request_id', 'metadata']
    UNION ALL SELECT 'public.metadata_changes'::text, 'SELECT'::text, ARRAY['id', 'actor_id', 'subject_kind', 'action', 'origin', 'command_id', 'restored_from_change_id', 'command_scope']
    UNION ALL SELECT 'public.metadata_changes'::text, 'INSERT'::text, ARRAY['id', 'actor_id', 'subject_kind', 'action', 'origin', 'command_id', 'restored_from_change_id', 'command_scope']
    UNION ALL SELECT 'public.authors'::text, 'SELECT'::text, ARRAY['id', 'slug', 'user_id', 'avatar_id', 'row_version', 'current_revision_id', 'deleted_at', 'updated_at']
    UNION ALL SELECT 'public.authors'::text, 'INSERT'::text, ARRAY['id', 'slug', 'user_id', 'avatar_id', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.authors'::text, 'UPDATE'::text, ARRAY['slug', 'user_id', 'avatar_id', 'row_version', 'current_revision_id', 'deleted_at', 'updated_at']
    UNION ALL SELECT 'public.author_revisions'::text, 'SELECT'::text, ARRAY['id', 'author_id', 'row_version', 'change_id', 'slug', 'user_id', 'avatar_id', 'deleted_at', 'created_at']
    UNION ALL SELECT 'public.author_revisions'::text, 'INSERT'::text, ARRAY['id', 'author_id', 'row_version', 'change_id', 'slug', 'user_id', 'avatar_id', 'deleted_at']
    UNION ALL SELECT 'public.author_translations'::text, 'SELECT'::text, ARRAY['author_id', 'locale', 'name', 'bio', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.author_translations'::text, 'INSERT'::text, ARRAY['author_id', 'locale', 'name', 'bio', 'origin', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.author_translations'::text, 'UPDATE'::text, ARRAY['name', 'bio', 'origin', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.author_translation_revisions'::text, 'SELECT'::text, ARRAY['id', 'author_id', 'locale', 'row_version', 'change_id', 'name', 'bio', 'created_at']
    UNION ALL SELECT 'public.author_translation_revisions'::text, 'INSERT'::text, ARRAY['id', 'author_id', 'locale', 'row_version', 'change_id', 'name', 'bio']
    UNION ALL SELECT 'public.tags'::text, 'SELECT'::text, ARRAY['id', 'identifier', 'row_version', 'current_revision_id', 'updated_at', 'deleted_at']
    UNION ALL SELECT 'public.tags'::text, 'INSERT'::text, ARRAY['id', 'identifier', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.tags'::text, 'UPDATE'::text, ARRAY['identifier', 'row_version', 'current_revision_id', 'updated_at', 'deleted_at']
    UNION ALL SELECT 'public.tag_revisions'::text, 'SELECT'::text, ARRAY['id', 'tag_id', 'row_version', 'change_id', 'identifier', 'deleted_at', 'created_at']
    UNION ALL SELECT 'public.tag_revisions'::text, 'INSERT'::text, ARRAY['id', 'tag_id', 'row_version', 'change_id', 'identifier', 'deleted_at']
    UNION ALL SELECT 'public.tag_translations'::text, 'SELECT'::text, ARRAY['tag_id', 'locale', 'title', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.tag_translations'::text, 'INSERT'::text, ARRAY['tag_id', 'locale', 'title', 'origin', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.tag_translations'::text, 'UPDATE'::text, ARRAY['title', 'origin', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.tag_translation_revisions'::text, 'SELECT'::text, ARRAY['id', 'tag_id', 'locale', 'row_version', 'change_id', 'title', 'created_at']
    UNION ALL SELECT 'public.tag_translation_revisions'::text, 'INSERT'::text, ARRAY['id', 'tag_id', 'locale', 'row_version', 'change_id', 'title']
    UNION ALL SELECT 'public.external_links'::text, 'SELECT'::text, ARRAY['id', 'target_url', 'row_version', 'current_revision_id', 'deleted_at']
    UNION ALL SELECT 'public.external_links'::text, 'INSERT'::text, ARRAY['id', 'target_url', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.external_link_revisions'::text, 'SELECT'::text, ARRAY['id', 'external_link_id', 'row_version', 'change_id', 'target_url', 'deleted_at']
    UNION ALL SELECT 'public.external_link_revisions'::text, 'INSERT'::text, ARRAY['id', 'external_link_id', 'row_version', 'change_id', 'target_url']
    UNION ALL SELECT 'public.external_link_translations'::text, 'SELECT'::text, ARRAY['external_link_id', 'locale', 'title', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.external_link_translations'::text, 'INSERT'::text, ARRAY['external_link_id', 'locale', 'title', 'origin', 'row_version', 'current_revision_id']
    UNION ALL SELECT 'public.external_link_translation_revisions'::text, 'SELECT'::text, ARRAY['id', 'external_link_id', 'locale', 'row_version', 'change_id', 'title']
    UNION ALL SELECT 'public.external_link_translation_revisions'::text, 'INSERT'::text, ARRAY['id', 'external_link_id', 'locale', 'row_version', 'change_id', 'title']
    UNION ALL SELECT 'public.external_link_url_locks'::text, 'SELECT'::text, ARRAY['bucket_id']
    UNION ALL SELECT 'public.external_link_url_locks'::text, 'UPDATE'::text, ARRAY['bucket_id']
    UNION ALL SELECT 'public.search_documents'::text, 'SELECT'::text, ARRAY['subject_kind', 'subject_id', 'locale', 'author_global_revision_id', 'author_locale_revision_id', 'display_title', 'body_text', 'author_global_version', 'author_locale_version', 'search_config', 'source_updated_at', 'tag_global_version', 'tag_locale_version', 'tag_global_revision_id', 'tag_locale_revision_id']
    UNION ALL SELECT 'public.search_documents'::text, 'UPDATE'::text, ARRAY['author_global_version', 'author_locale_version', 'author_global_revision_id', 'author_locale_revision_id', 'display_title', 'body_text', 'search_config', 'source_updated_at', 'tag_global_version', 'tag_locale_version', 'tag_global_revision_id', 'tag_locale_revision_id']
    UNION ALL SELECT 'public.search_documents'::text, 'INSERT'::text, ARRAY['subject_kind', 'subject_id', 'locale', 'author_id', 'author_global_version', 'author_locale_version', 'author_global_revision_id', 'author_locale_revision_id', 'display_title', 'body_text', 'search_config', 'subject_priority', 'source_updated_at', 'tag_id', 'tag_global_version', 'tag_locale_version', 'tag_global_revision_id', 'tag_locale_revision_id']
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
), private_functions (signature) AS (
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
    AND NOT EXISTS (
        SELECT 1 FROM expected
        CROSS JOIN LATERAL unnest(expected.column_names) AS expected_column(name)
        WHERE NOT EXISTS (
            SELECT 1 FROM pg_catalog.pg_attribute
            WHERE attrelid = pg_catalog.to_regclass(expected.table_name)
                AND attnum > 0 AND NOT attisdropped AND attname = expected_column.name
        )
    )
    AND NOT EXISTS (SELECT * FROM required EXCEPT SELECT * FROM actual)
    AND NOT EXISTS (SELECT * FROM actual EXCEPT SELECT * FROM required)
    AND NOT EXISTS (SELECT 1 FROM actual
        WHERE pg_catalog.has_column_privilege(relation_id, attnum, access_type || ' WITH GRANT OPTION'))
    AND pg_catalog.has_table_privilege('public.search_documents', 'DELETE')
    AND NOT pg_catalog.has_table_privilege('public.search_documents', 'DELETE WITH GRANT OPTION')
    AND NOT EXISTS (
        SELECT 1 FROM relations CROSS JOIN (SELECT unnest(ARRAY['DELETE', 'TRUNCATE', 'TRIGGER', 'MAINTAIN']) AS access_type) AS p
        WHERE pg_catalog.has_table_privilege(relations.oid, p.access_type)
            AND (p.access_type <> 'DELETE' OR relations.oid <> pg_catalog.to_regclass('public.search_documents'))
    )
    AND NOT EXISTS (
        SELECT 1 FROM pg_catalog.pg_class AS sequence
        CROSS JOIN (SELECT unnest(ARRAY['USAGE', 'SELECT', 'UPDATE']) AS access_type) AS permission
        WHERE sequence.relnamespace IN (SELECT oid FROM user_schemas) AND sequence.relkind = 'S'
            AND pg_catalog.has_sequence_privilege(sequence.oid, permission.access_type)
    )
    AND NOT EXISTS (
        SELECT 1 FROM private_functions
        WHERE pg_catalog.to_regprocedure(signature) IS NULL
            OR coalesce(pg_catalog.has_function_privilege(pg_catalog.to_regprocedure(signature), 'EXECUTE'), false)
    ), false
)::boolean AS ready;
