-- name: LockAuthorityGuard :exec
SELECT pg_advisory_xact_lock(763002, 3);

-- name: HasOtherActiveOwner :one
SELECT EXISTS (
    SELECT 1 FROM public.cms_users WHERE active AND user_role = 1 AND id <> sqlc.arg(target_id)::uuid
);

-- name: ReadAuthorityReceipt :one
SELECT request_hash, command_state, result_user_id, result_job_id
FROM public.idempotency_keys
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = sqlc.arg(operation_code)::smallint
    AND command_id = sqlc.arg(command_id)::uuid;

-- name: InsertAuthorityKey :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, sqlc.arg(operation_code)::smallint, sqlc.arg(command_id)::uuid,
    sqlc.arg(request_hash)::bytea);

-- name: ApplyLocalAuthority :execrows
UPDATE public.cms_users
SET active = sqlc.arg(active)::boolean, user_role = sqlc.arg(user_role)::smallint,
    updated_at = clock_timestamp()
WHERE id = sqlc.arg(target_id)::uuid AND active;

-- name: InsertDeactivationJob :exec
INSERT INTO public.jobs (id, job_kind, semantic_key, payload, created_by)
VALUES (sqlc.arg(job_id)::uuid, 10, sqlc.arg(external_id)::uuid::text,
    jsonb_build_object('identityId', sqlc.arg(external_id)::uuid::text), sqlc.arg(actor_id)::uuid);

-- name: InsertAuthorityAudit :exec
INSERT INTO public.audit_events (
    id, actor_id, operation_code, action_code, target_type, target_id, target_user_id, command_id, request_id, metadata
)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, sqlc.arg(operation_code)::smallint,
    sqlc.arg(operation_code)::smallint, CASE sqlc.arg(operation_code)::smallint WHEN 2 THEN 1 ELSE 2 END,
    sqlc.narg(job_id)::uuid, sqlc.arg(target_id)::uuid, sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text,
    CASE sqlc.arg(operation_code)::smallint WHEN 2 THEN '{}'::jsonb
        ELSE jsonb_build_object('role', sqlc.arg(user_role)::smallint) END);

-- name: CompleteAuthorityKey :execrows
UPDATE public.idempotency_keys
SET command_state = 2, result_job_id = sqlc.narg(job_id)::uuid, result_user_id = sqlc.arg(target_id)::uuid,
    completed_at = clock_timestamp()
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = sqlc.arg(operation_code)::smallint
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;
