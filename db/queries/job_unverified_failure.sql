-- name: SettleUnverifiedJob :one
WITH locked AS MATERIALIZED (
    SELECT job.id, job.job_kind, job.attempt_count, job.lease_owner
    FROM public.jobs AS job
    WHERE job.id = sqlc.arg(job_id)::uuid AND job.job_kind = sqlc.arg(kind)::smallint
        AND job.job_state = 2 AND job.lease_owner = sqlc.arg(owner_id)::uuid
        AND job.attempt_count = sqlc.arg(attempt_number)::integer
    FOR UPDATE OF job
), attempt_locked AS MATERIALIZED (
    SELECT locked.id, locked.job_kind, locked.attempt_count, locked.lease_owner, attempt.dispatched_at
    FROM public.job_attempts AS attempt JOIN locked
        ON attempt.job_id = locked.id AND attempt.attempt_number = locked.attempt_count
    WHERE attempt.lease_owner = locked.lease_owner AND attempt.outcome IS NULL
    FOR UPDATE OF attempt
)
SELECT coalesce((SELECT public.fail_owned_job(
    id, lease_owner, job_kind, attempt_count,
    (CASE WHEN dispatched_at IS NULL THEN 2 ELSE 3 END)::smallint
) FROM attempt_locked), false)::boolean AS completed;
