-- name: QuarantineExpiredJob :one
WITH candidate AS MATERIALIZED (
    SELECT job.id, job.attempt_count, job.lease_owner, job.lease_expires_at
    FROM public.jobs AS job
    WHERE job.job_kind = sqlc.arg(kind)::smallint AND job.job_state = 2
        AND job.lease_expires_at <= clock_timestamp()
        AND EXISTS (SELECT 1 FROM public.job_attempts AS attempt
            WHERE attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count
                AND attempt.lease_owner = job.lease_owner
                AND attempt.outcome IS NULL AND attempt.dispatched_at IS NOT NULL)
    ORDER BY job.lease_expires_at, job.id
    LIMIT 1 FOR UPDATE OF job SKIP LOCKED
), attempt_locked AS MATERIALIZED (
    SELECT attempt.job_id
    FROM public.job_attempts AS attempt JOIN candidate
        ON attempt.job_id = candidate.id AND attempt.attempt_number = candidate.attempt_count
    WHERE attempt.lease_owner = candidate.lease_owner
        AND attempt.outcome IS NULL AND attempt.dispatched_at IS NOT NULL
    FOR UPDATE OF attempt
), instant AS MATERIALIZED (
    SELECT clock_timestamp() AS checked_at FROM attempt_locked
), quarantined AS (
    UPDATE public.jobs AS job
    SET job_state = 6, error_class = 1, lease_owner = NULL, lease_expires_at = NULL,
        updated_at = instant.checked_at, finished_at = instant.checked_at
    FROM candidate CROSS JOIN instant
    WHERE job.id = candidate.id AND candidate.lease_expires_at <= instant.checked_at
    RETURNING job.id, job.attempt_count, job.finished_at
), closed AS (
    UPDATE public.job_attempts AS attempt
    SET outcome = 6, error_class = 1, finished_at = quarantined.finished_at
    FROM quarantined JOIN candidate ON candidate.id = quarantined.id
    WHERE attempt.job_id = quarantined.id AND attempt.attempt_number = quarantined.attempt_count
        AND attempt.lease_owner = candidate.lease_owner
        AND attempt.outcome IS NULL AND attempt.dispatched_at IS NOT NULL
    RETURNING attempt.job_id
)
SELECT EXISTS (SELECT 1 FROM closed) AS quarantined;
