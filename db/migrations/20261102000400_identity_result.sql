-- Atomic storage only; callers must validate provider result evidence before invoking.
CREATE FUNCTION public.apply_provision_identity_result(
    requested_job_id uuid, requested_owner_id uuid, requested_attempt integer,
    requested_command_id uuid, requested_email text, requested_role smallint, requested_identity_id uuid
) RETURNS smallint
LANGUAGE plpgsql VOLATILE STRICT SECURITY INVOKER SET search_path = pg_catalog AS $$
DECLARE
    claimed public.jobs%ROWTYPE;
    mapped_id uuid;
    completed_at timestamptz;
BEGIN
    SELECT job.* INTO claimed FROM public.jobs AS job
    WHERE job.id = requested_job_id AND job.job_kind = 9 AND job.job_state = 2
        AND job.lease_owner = requested_owner_id AND job.attempt_count = requested_attempt
        AND job.payload->>'commandId' = requested_command_id::text
        AND job.payload->>'email' = requested_email
        AND (job.payload->>'role')::smallint = requested_role
    FOR UPDATE OF job;
    IF NOT FOUND OR claimed.lease_expires_at <= clock_timestamp() THEN
        RETURN 1;
    END IF;

    BEGIN
        INSERT INTO public.cms_users (id, ory_identity_id, email, user_role, active)
        VALUES (uuidv7(), requested_identity_id, requested_email, requested_role, true)
        ON CONFLICT DO NOTHING RETURNING id INTO mapped_id;

        PERFORM 1 FROM public.job_attempts
        WHERE job_id = claimed.id AND attempt_number = claimed.attempt_count
            AND lease_owner = requested_owner_id AND outcome IS NULL
        FOR UPDATE;
        IF NOT FOUND THEN
            RAISE EXCEPTION USING ERRCODE = 'CM001', MESSAGE = 'identity result ownership lost';
        END IF;
        completed_at := clock_timestamp();
        IF claimed.lease_expires_at <= completed_at THEN
            RAISE EXCEPTION USING ERRCODE = 'CM001', MESSAGE = 'identity result lease expired';
        END IF;
        IF mapped_id IS NULL THEN
            RETURN 3;
        END IF;

        UPDATE public.job_attempts SET outcome = 3, finished_at = completed_at
        WHERE job_id = claimed.id AND attempt_number = claimed.attempt_count
            AND lease_owner = requested_owner_id AND outcome IS NULL;
        IF NOT FOUND THEN
            RAISE EXCEPTION USING ERRCODE = 'CM001', MESSAGE = 'identity result head lost';
        END IF;
        UPDATE public.jobs SET job_state = 3, lease_owner = NULL, lease_expires_at = NULL,
            updated_at = completed_at, finished_at = completed_at
        WHERE id = claimed.id AND job_state = 2 AND lease_owner = requested_owner_id
            AND attempt_count = requested_attempt;
        IF NOT FOUND THEN
            RAISE EXCEPTION USING ERRCODE = 'CM001', MESSAGE = 'identity result job lost';
        END IF;
        RETURN 2;
    EXCEPTION WHEN SQLSTATE 'CM001' THEN
        -- CM001 is reserved for this local guard: roll back ALL tentative mapping/head writes.
        RETURN 1;
    END;
END;
$$;

REVOKE ALL ON FUNCTION public.apply_provision_identity_result(uuid, uuid, integer, uuid, text, smallint, uuid)
    FROM PUBLIC;
COMMENT ON FUNCTION public.apply_provision_identity_result(uuid, uuid, integer, uuid, text, smallint, uuid) IS
    'Private atomic mapping + success. 1 lease lost, 2 applied, 3 mapping collision. CM001 rolls back tentative writes.';
