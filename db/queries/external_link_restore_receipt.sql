-- name: LockExternalLinkForRestore :one
SELECT current_revision_id, row_version, (deleted_at IS NOT NULL)::boolean AS retired
FROM public.external_links WHERE id = sqlc.arg(link_id)::uuid FOR NO KEY UPDATE;

-- name: ReadExternalLinkRestoreLocaleHead :one
SELECT current_revision_id, row_version
FROM public.external_link_translations
WHERE external_link_id = sqlc.arg(link_id)::uuid AND locale = sqlc.arg(locale)::text;

-- name: ClaimExternalLinkRestore :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, 10, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea);

-- name: ReadExternalLinkRestoreReceipt :one
SELECT command.request_hash, revision.external_link_id, revision.id AS revision_id, revision.row_version,
    ''::text AS locale, (revision.deleted_at IS NOT NULL)::boolean AS retired
FROM public.idempotency_keys AS command
JOIN public.external_link_revisions AS revision ON revision.id = command.result_external_link_global_revision_id
WHERE command.actor_id = sqlc.arg(actor_id)::uuid AND command.operation_code = 10
    AND command.command_id = sqlc.arg(command_id)::uuid AND command.command_state = 2
UNION ALL
SELECT command.request_hash, revision.external_link_id, revision.id, revision.row_version, revision.locale, false::boolean
FROM public.idempotency_keys AS command
JOIN public.external_link_translation_revisions AS revision ON revision.id = command.result_external_link_locale_revision_id
WHERE command.actor_id = sqlc.arg(actor_id)::uuid AND command.operation_code = 10
    AND command.command_id = sqlc.arg(command_id)::uuid AND command.command_state = 2;

-- name: InsertExternalLinkRestoreAudit :exec
INSERT INTO public.audit_events
    (id, actor_id, operation_code, action_code, target_type, target_external_link_id, command_id, request_id, metadata)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, 10, 19, 5, sqlc.arg(link_id)::uuid,
    sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text, '{}'::jsonb);

-- name: CompleteExternalLinkRestore :execrows
UPDATE public.idempotency_keys
SET command_state = 2, completed_at = clock_timestamp(), result_external_link_id = sqlc.arg(link_id)::uuid,
    result_external_link_global_revision_id = sqlc.narg(global_revision_id)::uuid,
    result_external_link_locale_revision_id = sqlc.narg(locale_revision_id)::uuid
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 10
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;
