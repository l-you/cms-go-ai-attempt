-- name: CompleteJob :one
WITH locked AS MATERIALIZED (
    SELECT job.id, job.attempt_count, job.lease_expires_at
    FROM public.jobs AS job
    WHERE job.id = sqlc.arg(job_id)::uuid AND job.job_kind = sqlc.arg(kind)::smallint
        AND job.job_state = 2 AND job.lease_owner = sqlc.arg(owner_id)::uuid
        AND job.attempt_count = sqlc.arg(attempt_number)::integer
    FOR UPDATE OF job
), attempt_locked AS MATERIALIZED (
    SELECT attempt.job_id
    FROM public.job_attempts AS attempt JOIN locked
        ON attempt.job_id = locked.id AND attempt.attempt_number = locked.attempt_count
    WHERE attempt.lease_owner = sqlc.arg(owner_id)::uuid AND attempt.outcome IS NULL
    FOR UPDATE OF attempt
), instant AS MATERIALIZED (
    SELECT clock_timestamp() AS checked_at FROM attempt_locked
), completed AS (
    UPDATE public.jobs AS job
    SET job_state = 3, lease_owner = NULL, lease_expires_at = NULL,
        updated_at = instant.checked_at, finished_at = instant.checked_at
    FROM locked CROSS JOIN instant
    WHERE job.id = locked.id AND locked.lease_expires_at > instant.checked_at
    RETURNING job.id, job.attempt_count, job.finished_at
), closed AS (
    UPDATE public.job_attempts AS attempt
    SET outcome = 3, finished_at = completed.finished_at
    FROM completed
    WHERE attempt.job_id = completed.id AND attempt.attempt_number = completed.attempt_count
        AND attempt.lease_owner = sqlc.arg(owner_id)::uuid AND attempt.outcome IS NULL
    RETURNING attempt.job_id
)
SELECT EXISTS (SELECT 1 FROM closed) AS completed;
