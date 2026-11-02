-- A closed no-effect attempt may wait durably without keeping a running lease.
ALTER TABLE public.jobs DROP CONSTRAINT jobs_attempt_nonnegative;
ALTER TABLE public.jobs ADD CONSTRAINT jobs_attempt_budget CHECK (attempt_count BETWEEN 0 AND 5);
ALTER TABLE public.job_attempts ADD CONSTRAINT job_attempts_budget CHECK (attempt_number <= 5);
ALTER TABLE public.job_attempts ADD COLUMN retry_at timestamptz;
ALTER TABLE public.job_attempts ADD COLUMN retry_delay_ms integer;
ALTER TABLE public.job_attempts ADD COLUMN retry_minimum_ms integer;

ALTER TABLE public.jobs DROP CONSTRAINT jobs_queue_attempt;
ALTER TABLE public.jobs ADD CONSTRAINT jobs_queue_attempt
    CHECK (job_state <> 1 OR attempt_count BETWEEN 0 AND 4);

ALTER TABLE public.job_attempts DROP CONSTRAINT job_attempts_result_shape;
ALTER TABLE public.job_attempts ADD CONSTRAINT job_attempts_result_shape CHECK ((
    (outcome IS NULL AND finished_at IS NULL AND error_class IS NULL)
    OR (outcome IN (3, 5) AND finished_at IS NOT NULL AND error_class IS NULL)
    OR (outcome IN (4, 6) AND finished_at IS NOT NULL AND error_class = 1
        AND finished_at >= lease_expires_at)
    OR (outcome = 4 AND finished_at IS NOT NULL AND error_class IN (2, 4)
        AND finished_at < lease_expires_at)
    OR (outcome = 6 AND finished_at IS NOT NULL AND error_class = 3
        AND finished_at < lease_expires_at)
) IS TRUE);

ALTER TABLE public.job_attempts DROP CONSTRAINT job_attempts_dispatch_outcome;
ALTER TABLE public.job_attempts ADD CONSTRAINT job_attempts_dispatch_outcome CHECK ((
    (outcome IS DISTINCT FROM 5 OR dispatched_at IS NULL)
    AND (outcome IS DISTINCT FROM 6 OR dispatched_at IS NOT NULL)
    AND (outcome IS DISTINCT FROM 4 OR error_class IN (2, 4) OR dispatched_at IS NULL)
    AND (outcome IS DISTINCT FROM 3 OR finished_at <= lease_expires_at)
) IS TRUE);

ALTER TABLE public.job_attempts ADD CONSTRAINT job_attempts_retry_shape CHECK ((
    (error_class IS DISTINCT FROM 4 AND retry_at IS NULL
        AND retry_delay_ms IS NULL AND retry_minimum_ms IS NULL)
    OR (error_class = 4 AND outcome = 4 AND attempt_number BETWEEN 1 AND 4
        AND retry_delay_ms BETWEEN 1000 AND 86400000
        AND retry_minimum_ms BETWEEN 0 AND retry_delay_ms
        AND retry_delay_ms = CASE WHEN attempt_number BETWEEN 1 AND 4
            THEN greatest(1000 << (attempt_number - 1), retry_minimum_ms) END
        AND retry_at IS NOT NULL AND isfinite(retry_at)
        AND retry_at = finished_at + retry_delay_ms * interval '1 millisecond')
) IS TRUE);

CREATE OR REPLACE FUNCTION public.protect_job_command() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    current_outcome smallint;
    current_dispatch timestamptz;
BEGIN
    IF NEW.id IS DISTINCT FROM OLD.id OR NEW.job_kind IS DISTINCT FROM OLD.job_kind
        OR NEW.semantic_key IS DISTINCT FROM OLD.semantic_key OR NEW.payload IS DISTINCT FROM OLD.payload
        OR NEW.created_by IS DISTINCT FROM OLD.created_by OR NEW.created_at IS DISTINCT FROM OLD.created_at
        OR (OLD.job_state BETWEEN 3 AND 6 AND NEW IS DISTINCT FROM OLD)
        OR NEW.attempt_count < OLD.attempt_count
        OR NEW.attempt_count::bigint > OLD.attempt_count::bigint + 1 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'immutable job command or terminal history';
    END IF;
    IF OLD.job_state = 1 AND NEW.job_state = 2 AND (
        NEW.attempt_count::bigint <> OLD.attempt_count::bigint + 1
        OR NEW.updated_at < OLD.next_run_at OR clock_timestamp() < OLD.next_run_at) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'retry claim is not due or not a new attempt';
    END IF;
    IF OLD.job_state = 2 AND NEW.job_state = 1 AND NEW.attempt_count <> OLD.attempt_count THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'retry scheduling retains its closed head';
    END IF;
    IF OLD.job_state = 2 AND NEW.job_state = 5 THEN
        SELECT outcome, dispatched_at INTO current_outcome, current_dispatch
            FROM public.job_attempts WHERE job_id = OLD.id AND attempt_number = OLD.attempt_count;
        IF current_outcome IS DISTINCT FROM 5 OR current_dispatch IS NOT NULL THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'active cancellation needs an undispatched canceled head';
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION public.check_job_attempt_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    target_id uuid;
    job_record public.jobs%ROWTYPE;
    attempt_record public.job_attempts%ROWTYPE;
    retained_count bigint;
    retained_max integer;
BEGIN
    IF TG_TABLE_NAME = 'jobs' THEN
        target_id := NEW.id;
    ELSE
        target_id := NEW.job_id;
    END IF;
    SELECT * INTO job_record FROM public.jobs WHERE id = target_id;
    IF NOT FOUND THEN
        RETURN NULL;
    END IF;
    SELECT count(*), max(attempt_number) INTO retained_count, retained_max
        FROM public.job_attempts WHERE job_id = target_id;
    IF retained_count <> job_record.attempt_count
        OR (job_record.attempt_count > 0 AND retained_max IS DISTINCT FROM job_record.attempt_count) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete job attempt history';
    END IF;
    IF job_record.attempt_count = 0 THEN
        RETURN NULL;
    END IF;
    SELECT * INTO attempt_record FROM public.job_attempts
        WHERE job_id = target_id AND attempt_number = job_record.attempt_count;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing current job attempt';
    END IF;
    IF (job_record.job_state = 1 AND (
        attempt_record.outcome IS DISTINCT FROM 4 OR attempt_record.error_class IS DISTINCT FROM 4
        OR attempt_record.retry_at IS DISTINCT FROM job_record.next_run_at))
        OR (job_record.job_state = 2 AND (
            attempt_record.outcome IS NOT NULL
            OR attempt_record.lease_owner IS DISTINCT FROM job_record.lease_owner
            OR attempt_record.lease_expires_at IS DISTINCT FROM job_record.lease_expires_at))
        OR (job_record.job_state IN (3, 4, 6) AND (
            attempt_record.outcome IS DISTINCT FROM job_record.job_state
            OR attempt_record.finished_at IS DISTINCT FROM job_record.finished_at
            OR attempt_record.error_class IS DISTINCT FROM job_record.error_class)) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inconsistent current job attempt';
    END IF;
    IF job_record.job_state = 5 AND NOT coalesce(
        (attempt_record.outcome = 5 AND attempt_record.error_class IS NULL
            AND attempt_record.finished_at = job_record.finished_at)
        OR (attempt_record.outcome = 4 AND attempt_record.error_class = 4
            AND attempt_record.retry_at = job_record.next_run_at
            AND attempt_record.finished_at <= job_record.finished_at), false) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'canceled job must preserve its actual attempt outcome';
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION public.reschedule_owned_job(
    target_job uuid, target_owner uuid, target_kind smallint, target_attempt integer,
    delay_ms integer, minimum_ms integer
) RETURNS boolean
LANGUAGE plpgsql STRICT SECURITY INVOKER SET search_path = pg_catalog AS $$
DECLARE
    current_job public.jobs%ROWTYPE;
    current_attempt public.job_attempts%ROWTYPE;
    checked_at timestamptz;
    scheduled_at timestamptz;
BEGIN
    IF target_attempt NOT BETWEEN 1 AND 4 OR minimum_ms NOT BETWEEN 0 AND 86400000
        OR delay_ms NOT BETWEEN 1000 AND 86400000 THEN
        RETURN false;
    END IF;
    IF delay_ms <> greatest(1000 << (target_attempt - 1), minimum_ms) THEN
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
    IF NOT FOUND OR current_attempt.lease_expires_at IS DISTINCT FROM current_job.lease_expires_at THEN
        RETURN false;
    END IF;
    checked_at := clock_timestamp();
    IF checked_at >= current_job.lease_expires_at THEN
        RETURN false;
    END IF;
    scheduled_at := checked_at + delay_ms * interval '1 millisecond';
    UPDATE public.job_attempts SET outcome = 4, error_class = 4, finished_at = checked_at,
        retry_at = scheduled_at, retry_delay_ms = delay_ms, retry_minimum_ms = minimum_ms
        WHERE job_id = target_job AND attempt_number = target_attempt;
    UPDATE public.jobs SET job_state = 1, updated_at = checked_at, next_run_at = scheduled_at,
        lease_owner = NULL, lease_expires_at = NULL
        WHERE id = target_job;
    RETURN true;
END;
$$;

REVOKE ALL ON FUNCTION public.reschedule_owned_job(uuid, uuid, smallint, integer, integer, integer) FROM PUBLIC;
COMMENT ON COLUMN public.job_attempts.error_class IS
    '1 LEASE_EXPIRED;2 KNOWN_FAILURE;3 UNCERTAIN_EFFECT;4 RETRYABLE_NO_EFFECT. Closed history is immutable.';
COMMENT ON COLUMN public.job_attempts.retry_at IS
    'Only class4: exact durable next_run_at, retaining a failed no-effect attempt while the job queues.';
COMMENT ON COLUMN public.job_attempts.retry_minimum_ms IS
    'Rounded-up provider minimum. Never greater than scheduled delay, never reused to prove unknown effects safe.';
