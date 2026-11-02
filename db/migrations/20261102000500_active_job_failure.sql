-- Active-owner failures are distinct from the already-supported expired-lease reconciliation.
ALTER TABLE public.jobs DROP CONSTRAINT jobs_finish_shape;
ALTER TABLE public.jobs ADD CONSTRAINT jobs_finish_shape CHECK ((
    (job_state IN (1, 2) AND finished_at IS NULL AND error_class IS NULL)
    OR (job_state IN (3, 5) AND finished_at IS NOT NULL AND error_class IS NULL)
    OR (job_state = 4 AND finished_at IS NOT NULL AND error_class IN (1, 2))
    OR (job_state = 6 AND finished_at IS NOT NULL AND error_class IN (1, 3))
) IS TRUE);

ALTER TABLE public.job_attempts DROP CONSTRAINT job_attempts_result_shape;
ALTER TABLE public.job_attempts ADD CONSTRAINT job_attempts_result_shape CHECK ((
    (outcome IS NULL AND finished_at IS NULL AND error_class IS NULL)
    OR (outcome IN (3, 5) AND finished_at IS NOT NULL AND error_class IS NULL)
    OR (outcome IN (4, 6) AND finished_at IS NOT NULL AND error_class = 1
        AND finished_at >= lease_expires_at)
    OR (outcome = 4 AND finished_at IS NOT NULL AND error_class = 2
        AND finished_at < lease_expires_at)
    OR (outcome = 6 AND finished_at IS NOT NULL AND error_class = 3
        AND finished_at < lease_expires_at)
) IS TRUE);

ALTER TABLE public.job_attempts DROP CONSTRAINT job_attempts_dispatch_outcome;
ALTER TABLE public.job_attempts ADD CONSTRAINT job_attempts_dispatch_outcome CHECK ((
    (outcome IS DISTINCT FROM 5 OR dispatched_at IS NULL)
    AND (outcome IS DISTINCT FROM 6 OR dispatched_at IS NOT NULL)
    AND (outcome IS DISTINCT FROM 4 OR error_class = 2 OR dispatched_at IS NULL)
    AND (outcome IS DISTINCT FROM 3 OR finished_at <= lease_expires_at)
) IS TRUE);

CREATE FUNCTION public.fail_owned_job(
    target_job uuid, target_owner uuid, target_kind smallint, target_attempt integer, failure_class smallint
) RETURNS boolean
LANGUAGE plpgsql STRICT SECURITY INVOKER SET search_path = pg_catalog AS $$
DECLARE
    current_job public.jobs%ROWTYPE;
    current_attempt public.job_attempts%ROWTYPE;
    checked_at timestamptz;
    terminal_state smallint;
BEGIN
    IF failure_class NOT IN (2, 3) THEN
        RETURN false;
    END IF;
    SELECT * INTO current_job FROM public.jobs
        WHERE id = target_job AND job_kind = target_kind AND job_state = 2
            AND lease_owner = target_owner AND attempt_count = target_attempt
        FOR UPDATE;
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    SELECT * INTO current_attempt FROM public.job_attempts
        WHERE job_id = target_job AND attempt_number = target_attempt
            AND lease_owner = target_owner AND outcome IS NULL
        FOR UPDATE;
    IF NOT FOUND OR current_attempt.lease_expires_at IS DISTINCT FROM current_job.lease_expires_at
        OR (failure_class = 3 AND current_attempt.dispatched_at IS NULL) THEN
        RETURN false;
    END IF;
    checked_at := clock_timestamp();
    IF checked_at >= current_job.lease_expires_at THEN
        RETURN false;
    END IF;
    terminal_state := CASE failure_class WHEN 2 THEN 4 ELSE 6 END;
    UPDATE public.job_attempts SET outcome = terminal_state, error_class = failure_class,
        finished_at = checked_at
        WHERE job_id = target_job AND attempt_number = target_attempt;
    UPDATE public.jobs SET job_state = terminal_state, error_class = failure_class,
        finished_at = checked_at, updated_at = checked_at, lease_owner = NULL, lease_expires_at = NULL
        WHERE id = target_job;
    RETURN true;
END;
$$;

REVOKE ALL ON FUNCTION public.fail_owned_job(uuid, uuid, smallint, integer, smallint) FROM PUBLIC;

COMMENT ON COLUMN public.jobs.error_class IS
    'Stable numeric cause: 1 LEASE_EXPIRED, 2 KNOWN_FAILURE, 3 UNCERTAIN_EFFECT; state/class pairs are constrained.';
COMMENT ON COLUMN public.job_attempts.error_class IS
    '1 is expiry-only; 2/3 require active-owner completion; UNKNOWN always requires dispatch evidence.';
