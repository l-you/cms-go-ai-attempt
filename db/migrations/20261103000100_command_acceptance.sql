-- Local owner-command acceptance; operation/action/target codes grow only through reviewed migrations.
CREATE TABLE public.idempotency_keys (
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    operation_code smallint NOT NULL CHECK (operation_code = 1),
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    command_state smallint NOT NULL DEFAULT 1 CHECK (command_state IN (1, 2)),
    result_job_id uuid UNIQUE REFERENCES public.jobs(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    completed_at timestamptz,
    PRIMARY KEY (actor_id, operation_code, command_id),
    UNIQUE (actor_id, operation_code, command_id, result_job_id),
    CONSTRAINT idempotency_finite_times CHECK (
        isfinite(created_at) AND (completed_at IS NULL OR isfinite(completed_at))
    ),
    CONSTRAINT idempotency_result_shape CHECK (
        (command_state = 1 AND result_job_id IS NULL AND completed_at IS NULL)
        OR (command_state = 2 AND result_job_id IS NOT NULL AND completed_at IS NOT NULL
            AND completed_at >= created_at)
    )
);

CREATE TABLE public.audit_events (
    id uuid PRIMARY KEY CHECK ((uuid_extract_version(id) = 7) IS TRUE),
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    operation_code smallint NOT NULL CHECK (operation_code = 1),
    action_code smallint NOT NULL CHECK (action_code = 1),
    target_type smallint NOT NULL CHECK (target_type = 1),
    target_id uuid NOT NULL REFERENCES public.jobs(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    request_id text NOT NULL CHECK (
        octet_length(request_id) BETWEEN 1 AND 64 AND request_id !~ '[[:cntrl:]]'
    ),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK (isfinite(created_at)),
    metadata jsonb NOT NULL,
    UNIQUE (actor_id, operation_code, command_id, action_code, target_type, target_id),
    CONSTRAINT audit_provision_metadata CHECK (
        jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
        AND metadata - 'role' = '{}'::jsonb
        AND jsonb_typeof(metadata->'role') = 'number'
        AND metadata->>'role' IN ('1', '2')
    ),
    CONSTRAINT audit_events_command_fk
        FOREIGN KEY (actor_id, operation_code, command_id, target_id)
        REFERENCES public.idempotency_keys(actor_id, operation_code, command_id, result_job_id)
        ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED
);

CREATE FUNCTION public.protect_idempotency_key() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    IF TG_OP IN ('DELETE', 'TRUNCATE') THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'retained command history';
    END IF;
    IF NEW.actor_id IS DISTINCT FROM OLD.actor_id
        OR NEW.operation_code IS DISTINCT FROM OLD.operation_code
        OR NEW.command_id IS DISTINCT FROM OLD.command_id
        OR NEW.request_hash IS DISTINCT FROM OLD.request_hash
        OR NEW.created_at IS DISTINCT FROM OLD.created_at
        OR (OLD.command_state = 2 AND NEW IS DISTINCT FROM OLD) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'immutable accepted command';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER idempotency_keys_immutable BEFORE UPDATE OR DELETE ON public.idempotency_keys
    FOR EACH ROW EXECUTE FUNCTION public.protect_idempotency_key();
CREATE TRIGGER idempotency_keys_no_truncate BEFORE TRUNCATE ON public.idempotency_keys
    FOR EACH STATEMENT EXECUTE FUNCTION public.protect_idempotency_key();

CREATE FUNCTION public.protect_audit_event() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
BEGIN
    RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'immutable audit history';
END;
$$;
CREATE TRIGGER audit_events_immutable BEFORE UPDATE OR DELETE ON public.audit_events
    FOR EACH ROW EXECUTE FUNCTION public.protect_audit_event();
CREATE TRIGGER audit_events_no_truncate BEFORE TRUNCATE ON public.audit_events
    FOR EACH STATEMENT EXECUTE FUNCTION public.protect_audit_event();

CREATE FUNCTION public.check_provision_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
    job_record public.jobs%ROWTYPE;
    audit_record public.audit_events%ROWTYPE;
    expected_hash bytea;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
        WHERE actor_id = NEW.actor_id AND operation_code = NEW.operation_code AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete command acceptance';
    END IF;
    SELECT * INTO job_record FROM public.jobs WHERE id = command_record.result_job_id;
    IF NOT FOUND OR job_record.job_kind <> 9
        OR job_record.created_by IS DISTINCT FROM command_record.actor_id
        OR job_record.payload->>'commandId' IS DISTINCT FROM job_record.id::text THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched accepted job';
    END IF;
    expected_hash := sha256(
        convert_to('cms.identity.provision/v1', 'UTF8') || decode('00', 'hex')
        || decode(CASE job_record.payload->>'role' WHEN '1' THEN '01' WHEN '2' THEN '02' END, 'hex')
        || convert_to(job_record.payload->>'email', 'UTF8')
    );
    IF command_record.request_hash IS DISTINCT FROM expected_hash THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched accepted request';
    END IF;
    SELECT * INTO audit_record FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = command_record.operation_code
            AND command_id = command_record.command_id AND action_code = 1 AND target_type = 1
            AND target_id = job_record.id;
    IF NOT FOUND OR audit_record.metadata->'role' IS DISTINCT FROM job_record.payload->'role'
        OR audit_record.created_at < command_record.created_at
        OR audit_record.created_at > command_record.completed_at THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched acceptance audit';
    END IF;
    RETURN NULL;
END;
$$;
CREATE CONSTRAINT TRIGGER idempotency_keys_complete AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_provision_acceptance();

COMMENT ON TABLE public.idempotency_keys IS
    'Actor/operation/client UUID scoped acceptance ledger. Completed receipt and normalized digest are immutable.';
COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY. Future command types require forward migration.';
COMMENT ON COLUMN public.idempotency_keys.command_state IS
    '1 IN_PROGRESS inside the local transaction; 2 COMPLETED accepted receipt, not provider job completion.';
COMMENT ON COLUMN public.idempotency_keys.request_hash IS
    '32-byte SHA256 canonical body fingerprint. Comparison only, never encryption or diagnostic output.';
COMMENT ON COLUMN public.idempotency_keys.result_job_id IS
    'Globally unique accepted job and provider external command UUID; distinct from the scoped client UUID.';
COMMENT ON TABLE public.audit_events IS
    'Append-only security events. Current typed target is the accepted provision job; no emails/credentials.';
COMMENT ON COLUMN public.audit_events.action_code IS 'Closed numeric action: 1 PROVISION_ACCEPTED.';
COMMENT ON COLUMN public.audit_events.target_type IS
    'Closed numeric target: 1 JOB. Other target bindings require reviewed forward migration.';
COMMENT ON COLUMN public.audit_events.metadata IS 'Strict numeric requested CMS role only; never provider/body/credential data.';
