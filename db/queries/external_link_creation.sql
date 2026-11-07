-- name: ClaimExternalLinkCreation :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, 9, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea);

-- name: ReadExternalLinkCreationReceipt :one
SELECT request_hash, result_external_link_id, result_external_link_global_revision_id, result_external_link_locale_revision_id
FROM public.idempotency_keys
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 9
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 2;

-- name: CreateExternalLinkWithInitialTranslation :one
WITH accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
    VALUES (sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 3, 1, 1, sqlc.arg(command_id)::uuid)
    RETURNING id, origin
), shared_head AS (
    INSERT INTO public.external_links (id, target_url, row_version, current_revision_id)
    VALUES (sqlc.arg(external_link_id)::uuid, sqlc.arg(target_url)::text, 1, sqlc.arg(global_revision_id)::uuid)
    RETURNING id, target_url, row_version, current_revision_id
), shared_revision AS (
    INSERT INTO public.external_link_revisions (id, external_link_id, row_version, change_id, target_url)
    SELECT head.current_revision_id, head.id, head.row_version, change.id, head.target_url
    FROM shared_head AS head CROSS JOIN accepted_change AS change
    RETURNING id
), locale_head AS (
    INSERT INTO public.external_link_translations (external_link_id, locale, title, origin, row_version, current_revision_id)
    SELECT head.id, sqlc.arg(locale)::text, sqlc.arg(title)::text, change.origin, 1, sqlc.arg(locale_revision_id)::uuid
    FROM shared_head AS head CROSS JOIN accepted_change AS change
    RETURNING external_link_id, locale, title, row_version, current_revision_id
), locale_revision AS (
    INSERT INTO public.external_link_translation_revisions (id, external_link_id, locale, row_version, change_id, title)
    SELECT head.current_revision_id, head.external_link_id, head.locale, head.row_version, change.id, head.title
    FROM locale_head AS head CROSS JOIN accepted_change AS change
    RETURNING id
)
SELECT head.id AS external_link_id, shared.id AS global_revision_id, localized.id AS locale_revision_id
FROM shared_head AS head CROSS JOIN shared_revision AS shared CROSS JOIN locale_revision AS localized;

-- name: InsertExternalLinkCreationAudit :exec
INSERT INTO public.audit_events
    (id, actor_id, operation_code, action_code, target_type, target_external_link_id, command_id, request_id, metadata)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, 9, 18, 5, sqlc.arg(external_link_id)::uuid,
    sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text, '{}'::jsonb);

-- name: CompleteExternalLinkCreation :execrows
UPDATE public.idempotency_keys
SET command_state = 2, completed_at = clock_timestamp(), result_external_link_id = sqlc.arg(external_link_id)::uuid,
    result_external_link_global_revision_id = sqlc.arg(global_revision_id)::uuid,
    result_external_link_locale_revision_id = sqlc.arg(locale_revision_id)::uuid
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 9
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;
