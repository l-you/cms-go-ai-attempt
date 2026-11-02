-- name: HeartbeatJob :one
WITH locked AS MATERIALIZED (
    SELECT job.id, job.job_kind, job.attempt_count, job.lease_owner, job.updated_at, job.lease_expires_at
    FROM public.jobs AS job
    WHERE job.id = sqlc.arg(job_id)::uuid AND job.job_kind = sqlc.arg(kind)::smallint
        AND job.job_state = 2 AND job.lease_owner = sqlc.arg(owner_id)::uuid
        AND job.attempt_count = sqlc.arg(attempt_number)::integer
        AND sqlc.arg(lease_milliseconds)::integer BETWEEN 1 AND 60000
    FOR UPDATE OF job
), attempt_locked AS MATERIALIZED (
    SELECT attempt.job_id
    FROM public.job_attempts AS attempt JOIN locked
        ON attempt.job_id = locked.id AND attempt.attempt_number = locked.attempt_count
    WHERE attempt.lease_owner = locked.lease_owner AND attempt.outcome IS NULL
    FOR UPDATE OF attempt
), instant AS MATERIALIZED (
    SELECT clock_timestamp() AS checked_at FROM attempt_locked
), renewed AS (
    UPDATE public.jobs AS job
    SET updated_at = CASE
            WHEN instant.checked_at + sqlc.arg(lease_milliseconds)::integer * interval '1 millisecond'
                > locked.lease_expires_at THEN instant.checked_at ELSE locked.updated_at END,
        lease_expires_at = greatest(locked.lease_expires_at,
            instant.checked_at + sqlc.arg(lease_milliseconds)::integer * interval '1 millisecond')
    FROM locked CROSS JOIN instant
    WHERE job.id = locked.id AND locked.lease_expires_at > instant.checked_at
    RETURNING job.id, job.job_kind, job.attempt_count, job.lease_owner, job.updated_at, job.lease_expires_at
), synchronized AS (
    UPDATE public.job_attempts AS attempt
    SET lease_expires_at = renewed.lease_expires_at
    FROM renewed
    WHERE attempt.job_id = renewed.id AND attempt.attempt_number = renewed.attempt_count
        AND attempt.lease_owner = renewed.lease_owner AND attempt.outcome IS NULL
    RETURNING attempt.job_id
)
SELECT renewed.id, renewed.job_kind, renewed.attempt_count, renewed.lease_owner,
    renewed.updated_at, renewed.lease_expires_at
FROM renewed JOIN synchronized ON synchronized.job_id = renewed.id;
