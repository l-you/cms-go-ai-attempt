-- name: ClaimAuthorCreation :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, 4, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea);

-- name: ReadAuthorCreationReceipt :one
SELECT request_hash, result_author_id, result_author_global_revision_id, result_author_locale_revision_id
FROM public.idempotency_keys
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 4
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 2;

-- name: InsertAuthorCreationAudit :exec
INSERT INTO public.audit_events
    (id, actor_id, operation_code, action_code, target_type, target_author_id, command_id, request_id, metadata)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, 4, 4, 3, sqlc.arg(author_id)::uuid,
    sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text, '{}'::jsonb);

-- name: CompleteAuthorCreation :execrows
UPDATE public.idempotency_keys
SET command_state = 2, completed_at = clock_timestamp(), result_author_id = sqlc.arg(author_id)::uuid,
    result_author_global_revision_id = sqlc.arg(global_revision_id)::uuid,
    result_author_locale_revision_id = sqlc.arg(locale_revision_id)::uuid
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 4
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;

-- name: ClaimAuthorTranslation :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, 5, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea);

-- name: ReadAuthorTranslationReceipt :one
SELECT command.request_hash, revision.author_id, revision.id AS revision_id, revision.locale, revision.row_version
FROM public.idempotency_keys AS command
JOIN public.author_translation_revisions AS revision ON revision.id = command.result_author_locale_revision_id
WHERE command.actor_id = sqlc.arg(actor_id)::uuid AND command.operation_code = 5
    AND command.command_id = sqlc.arg(command_id)::uuid AND command.command_state = 2;

-- name: InsertAuthorTranslationAudit :exec
INSERT INTO public.audit_events
    (id, actor_id, operation_code, action_code, target_type, target_author_id, command_id, request_id, metadata)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, 5, sqlc.arg(action_code)::smallint,
    3, sqlc.arg(author_id)::uuid, sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text, '{}'::jsonb);

-- name: CompleteAuthorTranslation :execrows
UPDATE public.idempotency_keys
SET command_state = 2, completed_at = clock_timestamp(), result_author_id = sqlc.arg(author_id)::uuid,
    result_author_locale_revision_id = sqlc.arg(revision_id)::uuid
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 5
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;

-- name: CompleteUnchangedAuthorTranslation :execrows
UPDATE public.idempotency_keys
SET command_state = 2, completed_at = clock_timestamp(), result_author_id = sqlc.arg(author_id)::uuid,
    result_author_locale_revision_id = sqlc.arg(revision_id)::uuid, author_translation_unchanged = true
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 5
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;
