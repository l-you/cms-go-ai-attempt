-- Apply only to a fresh dedicated LOGIN role without administrative attributes or memberships.
-- Credentials/database CONNECT policy belong to separately authorized operator provisioning.
-- psql: --single-transaction --set=ON_ERROR_STOP=1 --set=api_role=ROLE --file=...
GRANT USAGE ON SCHEMA public, atlas_schema_revisions TO :"api_role";

GRANT SELECT (code, enabled, is_default, display_name, display_order, search_config)
    ON public.locales TO :"api_role";
GRANT SELECT (id, ory_identity_id, email, user_role, active)
    ON public.cms_users TO :"api_role";
-- The API changes local authority through guarded owner-command transactions.
GRANT UPDATE (active, user_role, updated_at) ON public.cms_users TO :"api_role";

-- Invoker-security deferred integrity checks read the complete linked records.
GRANT SELECT ON public.jobs, public.idempotency_keys, public.audit_events TO :"api_role";
-- Deferred head/retention checks read count and terminal status, never private lease/provider data.
GRANT SELECT (job_id, attempt_number, finished_at, outcome) ON public.job_attempts TO :"api_role";
GRANT INSERT (id, job_kind, semantic_key, payload, created_by)
    ON public.jobs TO :"api_role";
GRANT INSERT (actor_id, operation_code, command_id, request_hash)
    ON public.idempotency_keys TO :"api_role";
GRANT UPDATE (command_state, result_job_id, result_user_id, completed_at,
    result_author_id, result_author_global_revision_id, result_author_locale_revision_id, author_translation_unchanged, author_shared_unchanged,
    result_tag_id, result_tag_global_revision_id, result_tag_locale_revision_id, tag_write_unchanged,
    result_external_link_id, result_external_link_global_revision_id, result_external_link_locale_revision_id)
    ON public.idempotency_keys TO :"api_role";
GRANT INSERT (
    id, actor_id, operation_code, action_code, target_type, target_id, target_user_id, target_author_id, target_tag_id,
    target_external_link_id, command_id, request_id, metadata
) ON public.audit_events TO :"api_role";
GRANT SELECT (version, applied, total, error)
    ON atlas_schema_revisions.atlas_schema_revisions TO :"api_role";

-- Author creation inserts new heads, immutable snapshots and the initial search document.
GRANT SELECT (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id, command_scope)
    ON public.metadata_changes TO :"api_role";
GRANT INSERT (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id, command_scope)
    ON public.metadata_changes TO :"api_role";
GRANT SELECT (id, slug, user_id, avatar_id, row_version, current_revision_id, deleted_at, updated_at)
    ON public.authors TO :"api_role";
GRANT INSERT (id, slug, user_id, avatar_id, row_version, current_revision_id)
    ON public.authors TO :"api_role";
-- Shared editorial writes also supply the UPDATE privilege required for author row locks.
REVOKE UPDATE (id) ON public.authors FROM :"api_role";
GRANT UPDATE (slug, user_id, avatar_id, row_version, current_revision_id, deleted_at, updated_at)
    ON public.authors TO :"api_role";
GRANT SELECT (id, author_id, row_version, change_id, slug, user_id, avatar_id, deleted_at, created_at)
    ON public.author_revisions TO :"api_role";
GRANT INSERT (id, author_id, row_version, change_id, slug, user_id, avatar_id, deleted_at)
    ON public.author_revisions TO :"api_role";
GRANT SELECT (author_id, locale, name, bio, row_version, current_revision_id)
    ON public.author_translations TO :"api_role";
GRANT INSERT (author_id, locale, name, bio, origin, row_version, current_revision_id)
    ON public.author_translations TO :"api_role";
GRANT UPDATE (name, bio, origin, row_version, current_revision_id)
    ON public.author_translations TO :"api_role";
GRANT SELECT (id, author_id, locale, row_version, change_id, name, bio, created_at)
    ON public.author_translation_revisions TO :"api_role";
GRANT INSERT (id, author_id, locale, row_version, change_id, name, bio)
    ON public.author_translation_revisions TO :"api_role";
GRANT SELECT (id, identifier, row_version, current_revision_id, updated_at, deleted_at) ON public.tags TO :"api_role";
GRANT INSERT (id, identifier, row_version, current_revision_id) ON public.tags TO :"api_role";
GRANT UPDATE (identifier, row_version, current_revision_id, updated_at, deleted_at) ON public.tags TO :"api_role";
GRANT SELECT (id, tag_id, row_version, change_id, identifier, deleted_at, created_at) ON public.tag_revisions TO :"api_role";
GRANT INSERT (id, tag_id, row_version, change_id, identifier, deleted_at) ON public.tag_revisions TO :"api_role";
GRANT SELECT (tag_id, locale, title, row_version, current_revision_id) ON public.tag_translations TO :"api_role";
GRANT INSERT (tag_id, locale, title, origin, row_version, current_revision_id) ON public.tag_translations TO :"api_role";
GRANT UPDATE (title, origin, row_version, current_revision_id) ON public.tag_translations TO :"api_role";
GRANT SELECT (id, tag_id, locale, row_version, change_id, title, created_at)
    ON public.tag_translation_revisions TO :"api_role";
GRANT INSERT (id, tag_id, locale, row_version, change_id, title) ON public.tag_translation_revisions TO :"api_role";

GRANT SELECT (subject_kind, subject_id, locale, author_global_revision_id, author_locale_revision_id, display_title, body_text,
    author_global_version, author_locale_version, search_config, source_updated_at,
    tag_global_version, tag_locale_version, tag_global_revision_id, tag_locale_revision_id)
    ON public.search_documents TO :"api_role";
GRANT INSERT (subject_kind, subject_id, locale, author_id, author_global_version, author_locale_version, author_global_revision_id, author_locale_revision_id, display_title, body_text, search_config, subject_priority, source_updated_at,
    tag_id, tag_global_version, tag_locale_version, tag_global_revision_id, tag_locale_revision_id)
    ON public.search_documents TO :"api_role";

GRANT UPDATE (author_global_version, author_locale_version, author_global_revision_id, author_locale_revision_id,
    display_title, body_text, search_config, source_updated_at,
    tag_global_version, tag_locale_version, tag_global_revision_id, tag_locale_revision_id) ON public.search_documents TO :"api_role";
-- Disabled locales remove only their derived search document. Canonical tables still deny DELETE.
GRANT DELETE ON public.search_documents TO :"api_role";

-- Link creation uses invoker-security history checks and no-op URL bucket updates.
GRANT SELECT (id, target_url, row_version, current_revision_id, deleted_at)
    ON public.external_links TO :"api_role";
GRANT INSERT (id, target_url, row_version, current_revision_id)
    ON public.external_links TO :"api_role";
GRANT SELECT (id, external_link_id, row_version, change_id, target_url, deleted_at)
    ON public.external_link_revisions TO :"api_role";
GRANT INSERT (id, external_link_id, row_version, change_id, target_url)
    ON public.external_link_revisions TO :"api_role";
GRANT SELECT (external_link_id, locale, title, row_version, current_revision_id)
    ON public.external_link_translations TO :"api_role";
GRANT INSERT (external_link_id, locale, title, origin, row_version, current_revision_id)
    ON public.external_link_translations TO :"api_role";
GRANT SELECT (id, external_link_id, locale, row_version, change_id, title)
    ON public.external_link_translation_revisions TO :"api_role";
GRANT INSERT (id, external_link_id, locale, row_version, change_id, title)
    ON public.external_link_translation_revisions TO :"api_role";
GRANT SELECT (bucket_id)
    ON public.external_link_url_locks TO :"api_role";
GRANT UPDATE (bucket_id)
    ON public.external_link_url_locks TO :"api_role";
