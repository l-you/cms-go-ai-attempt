-- name: FailJob :one
SELECT public.fail_owned_job(
    sqlc.arg(job_id)::uuid, sqlc.arg(owner_id)::uuid, sqlc.arg(kind)::smallint,
    sqlc.arg(attempt_number)::integer, sqlc.arg(error_class)::smallint
)::boolean AS completed;
