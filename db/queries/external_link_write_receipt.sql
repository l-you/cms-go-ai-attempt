-- name: LockExternalLinkWriteLocales :exec
SELECT pg_advisory_xact_lock_shared(763002, 4);

-- name: ExternalLinkWriteLocaleEnabled :one
SELECT coalesce((SELECT enabled FROM public.locales WHERE code = sqlc.arg(locale)::text), false)::boolean;

-- name: ClaimExternalLinkWrite :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, 11, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea);

-- name: ReadExternalLinkWriteReceipt :one
SELECT command.request_hash, revision.external_link_id, revision.id AS revision_id, revision.row_version,
    ''::text AS locale, (revision.deleted_at IS NOT NULL)::boolean AS retired
FROM public.idempotency_keys AS command
JOIN public.external_link_revisions AS revision ON revision.id = command.result_external_link_global_revision_id
WHERE command.actor_id = sqlc.arg(actor_id)::uuid AND command.operation_code = 11
    AND command.command_id = sqlc.arg(command_id)::uuid AND command.command_state = 2
UNION ALL
SELECT command.request_hash, revision.external_link_id, revision.id, revision.row_version, revision.locale, false::boolean
FROM public.idempotency_keys AS command
JOIN public.external_link_translation_revisions AS revision ON revision.id = command.result_external_link_locale_revision_id
WHERE command.actor_id = sqlc.arg(actor_id)::uuid AND command.operation_code = 11
    AND command.command_id = sqlc.arg(command_id)::uuid AND command.command_state = 2;

-- name: InsertExternalLinkWriteAudit :exec
INSERT INTO public.audit_events
    (id, actor_id, operation_code, action_code, target_type, target_external_link_id, command_id, request_id, metadata)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, 11, sqlc.arg(action_code)::smallint, 5,
    sqlc.arg(link_id)::uuid, sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text, '{}'::jsonb);

-- name: CompleteExternalLinkWrite :execrows
UPDATE public.idempotency_keys
SET command_state = 2, completed_at = clock_timestamp(), result_external_link_id = sqlc.arg(link_id)::uuid,
    result_external_link_global_revision_id = sqlc.narg(global_revision_id)::uuid,
    result_external_link_locale_revision_id = sqlc.narg(locale_revision_id)::uuid
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 11
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;
