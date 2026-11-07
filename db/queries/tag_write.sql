-- name: LockTagForWrite :one
SELECT current_revision_id, row_version, (deleted_at IS NOT NULL)::boolean AS retired
FROM public.tags WHERE id = sqlc.arg(tag_id)::uuid FOR NO KEY UPDATE;

-- name: ReadTagLocaleHead :one
SELECT current_revision_id, row_version
FROM public.tag_translations WHERE tag_id = sqlc.arg(tag_id)::uuid AND locale = sqlc.arg(locale)::text;

-- name: ClaimTagWrite :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, 8, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea);

-- name: ReadTagWriteReceipt :one
SELECT command.request_hash, revision.tag_id, revision.id AS revision_id, revision.row_version,
    ''::text AS locale, (revision.deleted_at IS NOT NULL)::boolean AS retired
FROM public.idempotency_keys AS command
JOIN public.tag_revisions AS revision ON revision.id = command.result_tag_global_revision_id
WHERE command.actor_id = sqlc.arg(actor_id)::uuid AND command.operation_code = 8
    AND command.command_id = sqlc.arg(command_id)::uuid AND command.command_state = 2
UNION ALL
SELECT command.request_hash, revision.tag_id, revision.id, revision.row_version, revision.locale, false::boolean
FROM public.idempotency_keys AS command
JOIN public.tag_translation_revisions AS revision ON revision.id = command.result_tag_locale_revision_id
WHERE command.actor_id = sqlc.arg(actor_id)::uuid AND command.operation_code = 8
    AND command.command_id = sqlc.arg(command_id)::uuid AND command.command_state = 2;

-- name: InsertTagWriteAudit :exec
INSERT INTO public.audit_events
    (id, actor_id, operation_code, action_code, target_type, target_tag_id, command_id, request_id, metadata)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, 8, sqlc.arg(action_code)::smallint,
    4, sqlc.arg(tag_id)::uuid, sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text, '{}'::jsonb);

-- name: CompleteTagWrite :execrows
UPDATE public.idempotency_keys
SET command_state = 2, completed_at = clock_timestamp(), result_tag_id = sqlc.arg(tag_id)::uuid,
    result_tag_global_revision_id = sqlc.narg(global_revision_id)::uuid,
    result_tag_locale_revision_id = sqlc.narg(locale_revision_id)::uuid,
    tag_write_unchanged = sqlc.arg(unchanged)::boolean
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 8
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;
