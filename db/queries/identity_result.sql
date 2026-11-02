-- name: ApplyProvisionIdentityResult :one
SELECT public.apply_provision_identity_result(
    sqlc.arg(job_id)::uuid, sqlc.arg(owner_id)::uuid, sqlc.arg(attempt_number)::integer,
    sqlc.arg(command_id)::uuid, sqlc.arg(email)::text, sqlc.arg(user_role)::smallint,
    sqlc.arg(identity_id)::uuid
)::smallint AS outcome;
