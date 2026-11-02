-- Identity queue persistence starts with the only two implemented payload contracts.
CREATE FUNCTION public.valid_identity_job_payload(kind smallint, body jsonb) RETURNS boolean
LANGUAGE plpgsql IMMUTABLE STRICT SET search_path = pg_catalog AS $$
DECLARE
    external_id uuid;
BEGIN
    IF jsonb_typeof(body) <> 'object' OR octet_length(body::text) > 16384 THEN
        RETURN false;
    END IF;
    IF kind = 9 THEN
        IF NOT (body ?& ARRAY['commandId', 'email', 'role'])
            OR body - ARRAY['commandId', 'email', 'role'] <> '{}'::jsonb
            OR jsonb_typeof(body->'commandId') <> 'string'
            OR jsonb_typeof(body->'email') <> 'string'
            OR jsonb_typeof(body->'role') <> 'number' THEN
            RETURN false;
        END IF;
        external_id := (body->>'commandId')::uuid;
        RETURN coalesce(
            uuid_extract_version(external_id) BETWEEN 1 AND 8
            AND external_id::text = body->>'commandId'
            AND body->>'email' = lower(btrim(body->>'email'))
            AND octet_length(body->>'email') BETWEEN 3 AND 254
            AND body->>'email' ~ '^[^@[:space:][:cntrl:]]+@[^@[:space:][:cntrl:]]+$'
            AND body->>'role' IN ('1', '2'), false);
    ELSIF kind = 10 THEN
        IF NOT (body ? 'identityId') OR body - 'identityId' <> '{}'::jsonb
            OR jsonb_typeof(body->'identityId') <> 'string' THEN
            RETURN false;
        END IF;
        external_id := (body->>'identityId')::uuid;
        RETURN coalesce(uuid_extract_version(external_id) BETWEEN 1 AND 8
            AND external_id::text = body->>'identityId', false);
    END IF;
    RETURN false;
EXCEPTION WHEN invalid_text_representation OR numeric_value_out_of_range THEN
    RETURN false;
END;
$$;

CREATE TABLE public.jobs (
    id uuid PRIMARY KEY,
    job_kind smallint NOT NULL,
    job_state smallint NOT NULL DEFAULT 1,
    semantic_key text NOT NULL,
    payload jsonb NOT NULL,
    priority smallint NOT NULL DEFAULT 0,
    attempt_count integer NOT NULL DEFAULT 0,
    current_attempt integer GENERATED ALWAYS AS (nullif(attempt_count, 0)) STORED,
    next_run_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    lease_owner uuid,
    lease_expires_at timestamptz,
    created_by uuid REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    finished_at timestamptz,
    error_class smallint,
    CONSTRAINT jobs_uuid_v7 CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    CONSTRAINT jobs_supported_kind CHECK (job_kind IN (9, 10)),
    CONSTRAINT jobs_known_state CHECK (job_state BETWEEN 1 AND 6),
    CONSTRAINT jobs_typed_payload CHECK (public.valid_identity_job_payload(job_kind, payload) IS TRUE),
    CONSTRAINT jobs_semantic_key CHECK (
        octet_length(semantic_key) BETWEEN 1 AND 254
        AND semantic_key = CASE job_kind WHEN 9 THEN payload->>'email' WHEN 10 THEN payload->>'identityId' END
    ),
    CONSTRAINT jobs_priority CHECK (priority BETWEEN -100 AND 100),
    CONSTRAINT jobs_attempt_nonnegative CHECK (attempt_count >= 0),
    CONSTRAINT jobs_finite_times CHECK (
        isfinite(created_at) AND isfinite(updated_at) AND isfinite(next_run_at)
        AND (lease_expires_at IS NULL OR isfinite(lease_expires_at))
        AND (finished_at IS NULL OR isfinite(finished_at))
    ),
    CONSTRAINT jobs_time_order CHECK (updated_at >= created_at AND (finished_at IS NULL OR finished_at >= created_at)),
    CONSTRAINT jobs_lease_shape CHECK (
        (job_state = 2 AND attempt_count > 0 AND lease_owner IS NOT NULL
            AND (uuid_extract_version(lease_owner) = 7) IS TRUE
            AND lease_expires_at > updated_at AND lease_expires_at <= updated_at + interval '60 seconds')
        OR (job_state <> 2 AND lease_owner IS NULL AND lease_expires_at IS NULL)
    ),
    CONSTRAINT jobs_finish_shape CHECK (
        (job_state IN (1, 2) AND finished_at IS NULL AND error_class IS NULL)
        OR (job_state IN (3, 5) AND finished_at IS NOT NULL AND error_class IS NULL)
        OR (job_state IN (4, 6) AND finished_at IS NOT NULL AND error_class = 1)
    ),
    CONSTRAINT jobs_queue_attempt CHECK (job_state <> 1 OR attempt_count = 0),
    CONSTRAINT jobs_terminal_attempt CHECK (job_state NOT IN (3, 4, 6) OR attempt_count > 0)
);

CREATE UNIQUE INDEX jobs_active_semantic ON public.jobs(job_kind, semantic_key) WHERE job_state IN (1, 2);
CREATE INDEX jobs_ready_order ON public.jobs(priority DESC, next_run_at, id) WHERE job_state = 1;
CREATE INDEX jobs_expired_lease ON public.jobs(lease_expires_at, id) WHERE job_state = 2;

CREATE TABLE public.job_attempts (
    job_id uuid NOT NULL REFERENCES public.jobs(id) ON UPDATE RESTRICT ON DELETE CASCADE,
    attempt_number integer NOT NULL CHECK (attempt_number > 0),
    lease_owner uuid NOT NULL UNIQUE,
    started_at timestamptz NOT NULL,
    lease_expires_at timestamptz NOT NULL,
    dispatched_at timestamptz,
    finished_at timestamptz,
    outcome smallint,
    error_class smallint,
    provider_request_id text,
    PRIMARY KEY (job_id, attempt_number),
    UNIQUE (job_id, attempt_number, lease_owner),
    CONSTRAINT job_attempts_owner_v7 CHECK ((uuid_extract_version(lease_owner) = 7) IS TRUE),
    CONSTRAINT job_attempts_finite_times CHECK (
        isfinite(started_at) AND isfinite(lease_expires_at)
        AND (dispatched_at IS NULL OR isfinite(dispatched_at))
        AND (finished_at IS NULL OR isfinite(finished_at))
    ),
    CONSTRAINT job_attempts_time_order CHECK (
        lease_expires_at > started_at
        AND (dispatched_at IS NULL OR dispatched_at >= started_at)
        AND (finished_at IS NULL OR finished_at >= coalesce(dispatched_at, started_at))
    ),
    CONSTRAINT job_attempts_result_shape CHECK (
        (outcome IS NULL AND finished_at IS NULL AND error_class IS NULL)
        OR (outcome IN (3, 5) AND finished_at IS NOT NULL AND error_class IS NULL)
        OR (outcome IN (4, 6) AND finished_at IS NOT NULL AND error_class = 1
            AND finished_at >= lease_expires_at)
    ),
    CONSTRAINT job_attempts_dispatch_outcome CHECK (
        (outcome IS DISTINCT FROM 5 OR dispatched_at IS NULL)
        AND (outcome IS DISTINCT FROM 6 OR dispatched_at IS NOT NULL)
        AND (outcome IS DISTINCT FROM 4 OR dispatched_at IS NULL)
        AND (outcome IS DISTINCT FROM 3 OR finished_at <= lease_expires_at)
    ),
    CONSTRAINT job_attempts_request_id CHECK (
        provider_request_id IS NULL OR (octet_length(provider_request_id) BETWEEN 1 AND 255
            AND provider_request_id !~ '[[:cntrl:]]')
    )
);

ALTER TABLE public.jobs ADD CONSTRAINT jobs_current_attempt_fk
    FOREIGN KEY (id, current_attempt) REFERENCES public.job_attempts(job_id, attempt_number)
    ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE public.jobs ADD CONSTRAINT jobs_current_owner_fk
    FOREIGN KEY (id, current_attempt, lease_owner)
    REFERENCES public.job_attempts(job_id, attempt_number, lease_owner)
    ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;

CREATE FUNCTION public.protect_job_command() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF NEW.id IS DISTINCT FROM OLD.id OR NEW.job_kind IS DISTINCT FROM OLD.job_kind
        OR NEW.semantic_key IS DISTINCT FROM OLD.semantic_key OR NEW.payload IS DISTINCT FROM OLD.payload
        OR NEW.created_by IS DISTINCT FROM OLD.created_by OR NEW.created_at IS DISTINCT FROM OLD.created_at
        OR (OLD.job_state BETWEEN 3 AND 6 AND NEW IS DISTINCT FROM OLD)
        OR NEW.attempt_count < OLD.attempt_count OR NEW.attempt_count > OLD.attempt_count + 1 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'immutable job command or terminal history';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER jobs_protect_command BEFORE UPDATE ON public.jobs
    FOR EACH ROW EXECUTE FUNCTION public.protect_job_command();

CREATE FUNCTION public.check_job_attempt_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    target_id uuid;
    job_record public.jobs%ROWTYPE;
    attempt_record public.job_attempts%ROWTYPE;
BEGIN
    IF TG_TABLE_NAME = 'jobs' THEN
        target_id := NEW.id;
    ELSE
        target_id := NEW.job_id;
    END IF;
    SELECT * INTO job_record FROM public.jobs WHERE id = target_id;
    IF NOT FOUND OR job_record.attempt_count = 0 THEN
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
CREATE CONSTRAINT TRIGGER jobs_attempt_head AFTER INSERT OR UPDATE ON public.jobs
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_job_attempt_head();
CREATE CONSTRAINT TRIGGER job_attempts_head AFTER INSERT OR UPDATE ON public.job_attempts
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_job_attempt_head();

COMMENT ON TABLE public.jobs IS 'Durable job envelope; currently typed identity kinds 9/10, all effects worker-owned.';
COMMENT ON COLUMN public.jobs.payload IS 'Immutable strict identity command; 16 KiB serialized cap, no credential material.';
COMMENT ON COLUMN public.jobs.created_by IS 'CMS actor; NULL only for explicitly authorized system/bootstrap paths.';
COMMENT ON COLUMN public.jobs.error_class IS 'Stable numeric error classification: 1 LEASE_EXPIRED; future classes require migration.';
COMMENT ON COLUMN public.jobs.semantic_key IS 'Canonical provision email or external identity UUID; active per-kind deduplication.';
COMMENT ON TABLE public.job_attempts IS 'One retained record per claimed lease; unique owner token cannot be reused across claims.';
COMMENT ON COLUMN public.job_attempts.outcome IS 'NULL while active; terminal values match job_state 3/4/5/6.';
COMMENT ON COLUMN public.job_attempts.error_class IS 'Stable numeric cause: 1 LEASE_EXPIRED; outcome distinguishes known/unknown effects.';
