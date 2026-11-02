-- name: ClaimQueuedJob :one
WITH candidate AS MATERIALIZED (
    SELECT id FROM public.jobs
    WHERE job_state = 1 AND job_kind = sqlc.arg(kind)::smallint
        AND next_run_at <= clock_timestamp()
        AND sqlc.arg(lease_milliseconds)::integer BETWEEN 1 AND 60000
    ORDER BY priority DESC, next_run_at, id
    LIMIT 1 FOR UPDATE SKIP LOCKED
), instant AS MATERIALIZED (
    SELECT clock_timestamp() AS granted_at FROM candidate
), leased AS (
    UPDATE public.jobs AS job
    SET job_state = 2, attempt_count = job.attempt_count + 1,
        lease_owner = uuidv7(), updated_at = instant.granted_at,
        lease_expires_at = instant.granted_at + sqlc.arg(lease_milliseconds)::integer * interval '1 millisecond'
    FROM candidate CROSS JOIN instant WHERE job.id = candidate.id
    RETURNING job.id, job.job_kind, job.attempt_count, job.lease_owner, job.updated_at, job.lease_expires_at
), recorded AS (
    INSERT INTO public.job_attempts (job_id, attempt_number, lease_owner, started_at, lease_expires_at)
    SELECT id, attempt_count, lease_owner, updated_at, lease_expires_at FROM leased
    RETURNING job_id
)
SELECT leased.id, leased.job_kind, leased.attempt_count, leased.lease_owner,
    leased.updated_at, leased.lease_expires_at
FROM leased JOIN recorded ON recorded.job_id = leased.id;
