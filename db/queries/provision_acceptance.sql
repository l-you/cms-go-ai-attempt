-- name: LockProvisionActor :one
SELECT id, ory_identity_id, email, user_role, active
FROM public.cms_users
WHERE id = sqlc.arg(actor_id)::uuid
FOR UPDATE;

-- name: ReadProvisionReceipt :one
SELECT request_hash, command_state, result_job_id
FROM public.idempotency_keys
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 1
    AND command_id = sqlc.arg(command_id)::uuid;

-- name: InsertProvisionKey :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, 1, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea);

-- name: InsertProvisionJob :exec
INSERT INTO public.jobs (id, job_kind, semantic_key, payload, created_by)
VALUES (sqlc.arg(job_id)::uuid, 9, sqlc.arg(email)::text,
    jsonb_build_object('commandId', sqlc.arg(job_id)::uuid::text,
        'email', sqlc.arg(email)::text, 'role', sqlc.arg(user_role)::smallint),
    sqlc.arg(actor_id)::uuid);

-- name: InsertProvisionAudit :exec
INSERT INTO public.audit_events (
    id, actor_id, operation_code, action_code, target_type, target_id, command_id, request_id, metadata
)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, 1, 1, 1, sqlc.arg(job_id)::uuid,
    sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text,
    jsonb_build_object('role', sqlc.arg(user_role)::smallint));

-- name: CompleteProvisionKey :execrows
UPDATE public.idempotency_keys
SET command_state = 2, result_job_id = sqlc.arg(job_id)::uuid, completed_at = clock_timestamp()
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 1
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;
