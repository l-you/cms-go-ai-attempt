-- name: ReadProvisionIdentityJob :one
SELECT (payload->>'commandId')::uuid AS command_id,
    (payload->>'email')::text AS email,
    (payload->>'role')::smallint AS user_role
FROM public.jobs
WHERE id = sqlc.arg(job_id)::uuid AND job_kind = 9 AND job_state = 2
    AND lease_owner = sqlc.arg(owner_id)::uuid AND attempt_count = sqlc.arg(attempt_number)::integer;

-- name: ReadDeactivateIdentityJob :one
SELECT (payload->>'identityId')::uuid AS identity_id
FROM public.jobs
WHERE id = sqlc.arg(job_id)::uuid AND job_kind = 10 AND job_state = 2
    AND lease_owner = sqlc.arg(owner_id)::uuid AND attempt_count = sqlc.arg(attempt_number)::integer;
