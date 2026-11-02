-- name: ClaimReadyJob :one
WITH candidate AS MATERIALIZED (
    SELECT job.id, job.job_state, job.attempt_count, job.lease_owner
    FROM public.jobs AS job
    WHERE job.job_kind = sqlc.arg(kind)::smallint
        AND sqlc.arg(lease_milliseconds)::integer BETWEEN 1 AND 60000
        AND (
            (job.job_state = 1 AND job.next_run_at <= clock_timestamp())
            OR (job.job_state = 2 AND job.lease_expires_at <= clock_timestamp()
                AND EXISTS (SELECT 1 FROM public.job_attempts AS attempt
                    WHERE attempt.job_id = job.id AND attempt.attempt_number = job.attempt_count
                        AND attempt.outcome IS NULL AND attempt.dispatched_at IS NULL))
        )
    ORDER BY job.priority DESC, job.next_run_at, job.id
    LIMIT 1 FOR UPDATE OF job SKIP LOCKED
), instant AS MATERIALIZED (
    SELECT clock_timestamp() AS granted_at FROM candidate
), closed AS (
    UPDATE public.job_attempts AS attempt
    SET outcome = 4, error_class = 1, finished_at = instant.granted_at
    FROM candidate CROSS JOIN instant
    WHERE candidate.job_state = 2 AND attempt.job_id = candidate.id
        AND attempt.attempt_number = candidate.attempt_count AND attempt.lease_owner = candidate.lease_owner
        AND attempt.outcome IS NULL AND attempt.dispatched_at IS NULL
        AND attempt.lease_expires_at <= instant.granted_at
    RETURNING attempt.job_id
), exhausted AS (
    UPDATE public.jobs AS job
    SET job_state = 4, error_class = 1, finished_at = instant.granted_at,
        updated_at = instant.granted_at, lease_owner = NULL, lease_expires_at = NULL
    FROM candidate CROSS JOIN instant
    WHERE job.id = candidate.id AND candidate.job_state = 2 AND candidate.attempt_count >= 5
        AND EXISTS (SELECT 1 FROM closed WHERE closed.job_id = candidate.id)
    RETURNING job.id
), leased AS (
    UPDATE public.jobs AS job
    SET job_state = 2, attempt_count = job.attempt_count + 1,
        lease_owner = uuidv7(), updated_at = instant.granted_at,
        lease_expires_at = instant.granted_at + sqlc.arg(lease_milliseconds)::integer * interval '1 millisecond'
    FROM candidate CROSS JOIN instant
    WHERE job.id = candidate.id AND candidate.attempt_count < 5
        AND (candidate.job_state = 1 OR EXISTS (SELECT 1 FROM closed WHERE closed.job_id = candidate.id))
    RETURNING job.id, job.job_kind, job.attempt_count, job.lease_owner, job.updated_at, job.lease_expires_at
), recorded AS (
    INSERT INTO public.job_attempts (job_id, attempt_number, lease_owner, started_at, lease_expires_at)
    SELECT id, attempt_count, lease_owner, updated_at, lease_expires_at FROM leased
    RETURNING job_id
)
SELECT leased.id, leased.job_kind, leased.attempt_count, leased.lease_owner,
    leased.updated_at, leased.lease_expires_at
FROM leased JOIN recorded ON recorded.job_id = leased.id;
