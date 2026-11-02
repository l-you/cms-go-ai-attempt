-- Keep the already-applied initial migration immutable; make nullable compound checks explicitly boolean.
ALTER TABLE public.jobs DROP CONSTRAINT jobs_lease_shape;
ALTER TABLE public.jobs ADD CONSTRAINT jobs_lease_shape CHECK ((
    (job_state = 2 AND attempt_count > 0 AND lease_owner IS NOT NULL
        AND (uuid_extract_version(lease_owner) = 7) IS TRUE
        AND lease_expires_at > updated_at AND lease_expires_at <= updated_at + interval '60 seconds')
    OR (job_state <> 2 AND lease_owner IS NULL AND lease_expires_at IS NULL)
) IS TRUE);

ALTER TABLE public.jobs DROP CONSTRAINT jobs_finish_shape;
ALTER TABLE public.jobs ADD CONSTRAINT jobs_finish_shape CHECK ((
    (job_state IN (1, 2) AND finished_at IS NULL AND error_class IS NULL)
    OR (job_state IN (3, 5) AND finished_at IS NOT NULL AND error_class IS NULL)
    OR (job_state IN (4, 6) AND finished_at IS NOT NULL AND error_class = 1)
) IS TRUE);

ALTER TABLE public.job_attempts DROP CONSTRAINT job_attempts_result_shape;
ALTER TABLE public.job_attempts ADD CONSTRAINT job_attempts_result_shape CHECK ((
    (outcome IS NULL AND finished_at IS NULL AND error_class IS NULL)
    OR (outcome IN (3, 5) AND finished_at IS NOT NULL AND error_class IS NULL)
    OR (outcome IN (4, 6) AND finished_at IS NOT NULL AND error_class = 1
        AND finished_at >= lease_expires_at)
) IS TRUE);

CREATE FUNCTION public.protect_job_attempt() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF EXISTS (SELECT 1 FROM public.jobs WHERE id = OLD.job_id) THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'retained job attempt cannot be deleted';
        END IF;
        RETURN OLD;
    END IF;
    IF NEW.job_id IS DISTINCT FROM OLD.job_id OR NEW.attempt_number IS DISTINCT FROM OLD.attempt_number
        OR NEW.lease_owner IS DISTINCT FROM OLD.lease_owner OR NEW.started_at IS DISTINCT FROM OLD.started_at
        OR (OLD.finished_at IS NOT NULL AND NEW IS DISTINCT FROM OLD)
        OR (OLD.dispatched_at IS NOT NULL AND NEW.dispatched_at IS DISTINCT FROM OLD.dispatched_at)
        OR (OLD.provider_request_id IS NOT NULL AND NEW.provider_request_id IS DISTINCT FROM OLD.provider_request_id)
        OR NEW.lease_expires_at < OLD.lease_expires_at THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'immutable job attempt history';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER job_attempts_protect_ledger BEFORE UPDATE OR DELETE ON public.job_attempts
    FOR EACH ROW EXECUTE FUNCTION public.protect_job_attempt();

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
    IF (job_record.job_state = 2 AND (
        attempt_record.outcome IS NOT NULL
        OR attempt_record.lease_owner IS DISTINCT FROM job_record.lease_owner
        OR attempt_record.lease_expires_at IS DISTINCT FROM job_record.lease_expires_at))
        OR (job_record.job_state BETWEEN 3 AND 6 AND (
            attempt_record.outcome IS DISTINCT FROM job_record.job_state
            OR attempt_record.finished_at IS DISTINCT FROM job_record.finished_at
            OR attempt_record.error_class IS DISTINCT FROM job_record.error_class)) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inconsistent current job attempt';
    END IF;
    RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION public.protect_job_command() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF NEW.id IS DISTINCT FROM OLD.id OR NEW.job_kind IS DISTINCT FROM OLD.job_kind
        OR NEW.semantic_key IS DISTINCT FROM OLD.semantic_key OR NEW.payload IS DISTINCT FROM OLD.payload
        OR NEW.created_by IS DISTINCT FROM OLD.created_by OR NEW.created_at IS DISTINCT FROM OLD.created_at
        OR (OLD.job_state BETWEEN 3 AND 6 AND NEW IS DISTINCT FROM OLD)
        OR NEW.attempt_count < OLD.attempt_count
        OR NEW.attempt_count::bigint > OLD.attempt_count::bigint + 1 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'immutable job command or terminal history';
    END IF;
    RETURN NEW;
END;
$$;
