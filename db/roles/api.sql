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
    target_external_link_id, target_post_id, command_id, request_id, metadata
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
    tag_global_version, tag_locale_version, tag_global_revision_id, tag_locale_revision_id,
    post_global_revision_id, post_locale_revision_id, seo_text)
    ON public.search_documents TO :"api_role";
GRANT INSERT (subject_kind, subject_id, locale, author_id, author_global_version, author_locale_version, author_global_revision_id, author_locale_revision_id, display_title, body_text, search_config, subject_priority, source_updated_at,
    tag_id, tag_global_version, tag_locale_version, tag_global_revision_id, tag_locale_revision_id,
    post_id, post_global_revision_id, post_locale_revision_id, seo_text)
    ON public.search_documents TO :"api_role";

GRANT UPDATE (author_global_version, author_locale_version, author_global_revision_id, author_locale_revision_id,
    display_title, body_text, search_config, source_updated_at,
    tag_global_version, tag_locale_version, tag_global_revision_id, tag_locale_revision_id,
    post_global_revision_id, post_locale_revision_id, seo_text) ON public.search_documents TO :"api_role";
-- Disabled locales remove only their derived search document. Canonical tables still deny DELETE.
GRANT DELETE ON public.search_documents TO :"api_role";

-- Link creation uses invoker-security history checks and no-op URL bucket updates.
GRANT SELECT (id, target_url, row_version, current_revision_id, deleted_at)
    ON public.external_links TO :"api_role";
GRANT INSERT (id, target_url, row_version, current_revision_id)
    ON public.external_links TO :"api_role";
GRANT UPDATE (target_url, row_version, current_revision_id, updated_at, deleted_at)
    ON public.external_links TO :"api_role";
GRANT SELECT (id, external_link_id, row_version, change_id, target_url, deleted_at, created_at)
    ON public.external_link_revisions TO :"api_role";
GRANT INSERT (id, external_link_id, row_version, change_id, target_url, deleted_at)
    ON public.external_link_revisions TO :"api_role";
GRANT SELECT (external_link_id, locale, title, origin, row_version, current_revision_id)
    ON public.external_link_translations TO :"api_role";
GRANT INSERT (external_link_id, locale, title, origin, row_version, current_revision_id)
    ON public.external_link_translations TO :"api_role";
GRANT UPDATE (title, origin, row_version, current_revision_id)
    ON public.external_link_translations TO :"api_role";
GRANT SELECT (id, external_link_id, locale, row_version, change_id, title, created_at)
    ON public.external_link_translation_revisions TO :"api_role";
GRANT INSERT (id, external_link_id, locale, row_version, change_id, title)
    ON public.external_link_translation_revisions TO :"api_role";
GRANT SELECT (bucket_id)
    ON public.external_link_url_locks TO :"api_role";
GRANT UPDATE (bucket_id)
    ON public.external_link_url_locks TO :"api_role";

GRANT SELECT (locale, normalized_slug, post_id, is_published, redirect_slug)
    ON public.post_slugs TO :"api_role";

GRANT SELECT (id, deleted_at, updated_at, first_published_at)
    ON public.posts TO :"api_role";
GRANT UPDATE (updated_at, draft_global_revision_id, draft_global_sequence)
    ON public.posts TO :"api_role";
GRANT SELECT (post_id, locale, draft_revision_id, draft_sequence, published_revision_id)
    ON public.post_translations TO :"api_role";
GRANT UPDATE (draft_revision_id, draft_sequence)
    ON public.post_translations TO :"api_role";
GRANT SELECT (id, post_id, actor_id, command_id, origin, save_kind)
    ON public.post_changes TO :"api_role";
GRANT INSERT (id, post_id, actor_id, command_id, origin, save_kind)
    ON public.post_changes TO :"api_role";
GRANT SELECT (id, post_id, locale, change_id, sequence, reference_count,
    title, content, slug, seo_title, seo_description, seo_media_id, post_kind, created_at)
    ON public.post_translation_revisions TO :"api_role";
GRANT INSERT (id, post_id, locale, change_id, sequence, title, content, slug, seo_title, seo_description, seo_media_id, reference_count)
    ON public.post_translation_revisions TO :"api_role";
GRANT SELECT (revision_id)
    ON public.translation_revision_links TO :"api_role";
GRANT INSERT (revision_id, position, reference_count, target_post_id, external_link_id)
    ON public.translation_revision_links TO :"api_role";
GRANT SELECT (actor_id, command_id, request_hash, post_id, locale, revision_id, sequence, request_id)
    ON public.post_draft_receipts TO :"api_role";
GRANT INSERT (actor_id, command_id, request_hash, post_id, locale, change_id, revision_id, sequence, request_id)
    ON public.post_draft_receipts TO :"api_role";

GRANT SELECT (draft_global_revision_id, draft_global_sequence, published_global_revision_id)
    ON public.posts TO :"api_role";
GRANT INSERT (id, draft_global_revision_id, draft_global_sequence)
    ON public.posts TO :"api_role";
GRANT INSERT (post_id, locale, draft_sequence, draft_revision_id)
    ON public.post_translations TO :"api_role";
GRANT SELECT (id, change_id, sequence, author_count, tag_count, attachment_id, created_at)
    ON public.post_global_revisions TO :"api_role";
GRANT INSERT (id, post_id, change_id, sequence, attachment_id, author_count, tag_count)
    ON public.post_global_revisions TO :"api_role";
GRANT SELECT (revision_id, author_id, position)
    ON public.post_global_revision_authors TO :"api_role";
GRANT INSERT (revision_id, author_id, position, relation_count)
    ON public.post_global_revision_authors TO :"api_role";
GRANT SELECT (revision_id, tag_id, position)
    ON public.post_global_revision_tags TO :"api_role";
GRANT INSERT (revision_id, tag_id, position, relation_count)
    ON public.post_global_revision_tags TO :"api_role";
GRANT SELECT (actor_id, command_id, request_hash, post_id, locale, global_revision_id, revision_id, request_id)
    ON public.post_creation_receipts TO :"api_role";
GRANT INSERT (actor_id, command_id, request_hash, post_id, locale, change_id, global_revision_id, revision_id, request_id)
    ON public.post_creation_receipts TO :"api_role";

GRANT SELECT (actor_id, command_id, request_hash, post_id, revision_id, sequence, request_id)
    ON public.post_shared_draft_receipts TO :"api_role";
GRANT INSERT (actor_id, command_id, request_hash, post_id, revision_id, sequence, request_id, change_id)
    ON public.post_shared_draft_receipts TO :"api_role";

-- Publish existing post heads and routes; the receipt trigger emits the audit.
GRANT SELECT (created_at) ON public.posts TO :"api_role";
GRANT UPDATE (published_global_revision_id, first_published_at) ON public.posts TO :"api_role";
GRANT UPDATE (published_revision_id) ON public.post_translations TO :"api_role";
GRANT SELECT (is_draft, is_retained) ON public.post_slugs TO :"api_role";
GRANT UPDATE (is_published, is_retained, redirect_slug) ON public.post_slugs TO :"api_role";
GRANT SELECT (actor_id, command_id, request_hash, post_id, locale, shared_revision_id,
    locale_revision_id, first_published_at, request_id) ON public.post_publish_receipts TO :"api_role";
GRANT INSERT (actor_id, command_id, request_hash, post_id, locale, publish_mode, expected_shared_revision_id,
    shared_revision_id, locale_revision_id, first_published_at, request_id) ON public.post_publish_receipts TO :"api_role";

-- Read exact immutable post history. Canonical revision rows remain immutable.
GRANT SELECT (source_change_id) ON public.post_changes TO :"api_role";
GRANT SELECT (post_id) ON public.post_global_revisions TO :"api_role";
GRANT SELECT (source_revision_id) ON public.post_translation_revisions TO :"api_role";

-- Restore reads retained relations and writes an immutable draft plus receipt.
GRANT INSERT (source_change_id) ON public.post_changes TO :"api_role";
GRANT INSERT (source_revision_id, source_sequence) ON public.post_translation_revisions TO :"api_role";
GRANT SELECT (position, reference_count, target_post_id, external_link_id)
    ON public.translation_revision_links TO :"api_role";
GRANT SELECT (relation_count) ON public.post_global_revision_authors, public.post_global_revision_tags TO :"api_role";
GRANT SELECT (actor_id, command_id, request_hash, post_id, locale, shared_source_revision_id, shared_revision_id,
    locale_source_revision_id, locale_revision_id, sequence, request_id) ON public.post_restore_receipts TO :"api_role";
GRANT INSERT (actor_id, command_id, request_hash, post_id, change_id, locale, shared_source_revision_id,
    shared_revision_id, locale_source_revision_id, locale_revision_id, sequence, request_id)
    ON public.post_restore_receipts TO :"api_role";

-- Locale withdrawal binds the accepted transition to an immutable receipt.
GRANT SELECT (withdrawn_revision_id, withdrawal_id), UPDATE (withdrawn_revision_id, withdrawal_id) ON public.post_translations TO :"api_role";
GRANT SELECT (actor_id, command_id, request_hash, post_id, locale, shared_revision_id,
    locale_revision_id, first_published_at, request_id) ON public.post_unpublish_receipts TO :"api_role";
GRANT INSERT (actor_id, command_id, request_hash, post_id, locale, shared_revision_id,
    locale_revision_id, first_published_at, withdrawal_id, request_id) ON public.post_unpublish_receipts TO :"api_role";

-- Whole-post withdrawal stores one batch and its exact locale revisions.
GRANT SELECT (wide_withdrawal_id), UPDATE (wide_withdrawal_id) ON public.post_translations TO :"api_role";
GRANT SELECT (post_id, withdrawal_id, actor_id, command_id, request_hash, shared_revision_id,
    first_published_at, locale_count, request_id), INSERT (post_id, withdrawal_id, actor_id, command_id,
    request_hash, shared_revision_id, first_published_at, locale_count, request_id)
    ON public.post_wide_unpublish_receipts TO :"api_role";
GRANT SELECT (post_id, withdrawal_id, locale, locale_revision_id),
    INSERT (post_id, withdrawal_id, locale, locale_revision_id)
    ON public.post_wide_unpublish_receipt_locales TO :"api_role";

-- Deletion is activated only by insertion of one scoped command receipt.
GRANT SELECT (actor_id, command_id, post_id, request_hash, deleted_at, request_id),
    INSERT (actor_id, command_id, post_id, request_hash, deleted_at, request_id)
    ON public.post_delete_receipts TO :"api_role";

-- Upload declarations allocate a temporary object and are immutable to the API.
GRANT SELECT (id, actor_id, command_id, request_hash, temporary_key, created_at, expires_at, verification_job_id, upload_state,
        byte_length, declared_mime, checksum_sha256),
    INSERT (id, actor_id, command_id, request_hash, original_filename, declared_mime, byte_length,
        checksum_sha256, created_at, expires_at, initial_locale, initial_alt_text, initial_description, initial_caption)
    ON public.media_uploads TO :"api_role";

-- Finalization inserts an immutable observation; the database owns the state transition.
GRANT SELECT (upload_id, actor_id, command_id, job_id),
    INSERT (upload_id, actor_id, command_id, job_id, observed_length, observed_mime, observed_checksum,
        object_etag, object_version)
    ON public.media_upload_finalizations TO :"api_role";

-- Public media reads expose only finalized blob metadata and exact-locale text.
GRANT SELECT (id, blob_id, deleted_at, original_filename) ON public.media TO :"api_role";
GRANT SELECT (id, sha256_digest, mime_type, byte_length, width, height) ON public.media_blobs TO :"api_role";
GRANT SELECT (media_id, locale, alt_text, description, caption, current_revision_id, row_version)
    ON public.media_translations TO :"api_role";
GRANT SELECT (id, media_id, locale, row_version, change_id, created_at, alt_text, description, caption)
    ON public.media_translation_revisions TO :"api_role";

-- Editorial media commands can only insert a request and read the exact accepted result.
GRANT SELECT (actor_id, command_id, media_id, locale, expected_version, action, alt_text, description,
        caption, source_revision_id, result_version, result_revision_id, unchanged, request_id, expected_revision_id),
    INSERT (actor_id, command_id, media_id, locale, expected_version, action, alt_text, description,
        caption, source_revision_id, request_id, expected_revision_id)
    ON public.media_translation_command_receipts TO :"api_role";

-- Deletion submission is insert-only; canonical state and audit are trigger-owned.
GRANT SELECT (actor_id, command_id, media_id, request_id, deleted_at),
    INSERT (actor_id, command_id, media_id, request_id)
    ON public.media_delete_receipts TO :"api_role";

-- Upload status exposes only completion identifiers to its actor-scoped projection.
GRANT SELECT (upload_id, media_id) ON public.media_upload_completions TO :"api_role";
