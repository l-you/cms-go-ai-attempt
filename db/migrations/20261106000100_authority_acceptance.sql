-- Extend the typed acceptance ledger for local authority changes.
ALTER TABLE public.idempotency_keys
    DROP CONSTRAINT idempotency_keys_operation_code_check,
    DROP CONSTRAINT idempotency_result_shape,
    ADD COLUMN result_user_id uuid REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT idempotency_known_operation CHECK (operation_code IN (1, 2, 3)),
    ADD CONSTRAINT idempotency_user_receipt_key UNIQUE (actor_id, operation_code, command_id, result_user_id),
    ADD CONSTRAINT idempotency_result_shape CHECK (
        (command_state = 1 AND result_job_id IS NULL AND result_user_id IS NULL AND completed_at IS NULL)
        OR (command_state = 2 AND completed_at IS NOT NULL AND completed_at >= created_at
            AND ((operation_code = 1 AND result_job_id IS NOT NULL AND result_user_id IS NULL)
                OR (operation_code = 2 AND result_job_id IS NOT NULL AND result_user_id IS NOT NULL)
                OR (operation_code = 3 AND result_job_id IS NULL AND result_user_id IS NOT NULL)))
    );

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_operation_code_check,
    DROP CONSTRAINT audit_events_action_code_check,
    DROP CONSTRAINT audit_events_target_type_check,
    DROP CONSTRAINT audit_provision_metadata,
    ALTER COLUMN target_id DROP NOT NULL,
    ADD COLUMN target_user_id uuid REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT audit_events_user_command_fk
        FOREIGN KEY (actor_id, operation_code, command_id, target_user_id)
        REFERENCES public.idempotency_keys(actor_id, operation_code, command_id, result_user_id)
        ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        action_code = operation_code
        AND ((operation_code = 1 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NULL)
            OR (operation_code = 2 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NOT NULL)
            OR (operation_code = 3 AND target_type = 2 AND target_id IS NULL AND target_user_id IS NOT NULL))
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code = 2 AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE UNIQUE INDEX audit_events_authority_command_once
    ON public.audit_events (actor_id, operation_code, command_id) WHERE operation_code IN (2, 3);

-- The provision validator retains its exact original mailbox and job contract.
DROP TRIGGER idempotency_keys_complete ON public.idempotency_keys;
CREATE CONSTRAINT TRIGGER idempotency_keys_complete AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 1)
    EXECUTE FUNCTION public.check_provision_acceptance();

CREATE FUNCTION public.check_authority_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
    audit_record public.audit_events%ROWTYPE;
    target_external_id uuid;
    target_role smallint;
    target_active boolean;
    expected_hash bytea;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
        WHERE actor_id = NEW.actor_id AND operation_code = NEW.operation_code AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete authority acceptance';
    END IF;
    SELECT * INTO audit_record FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = command_record.operation_code
            AND command_id = command_record.command_id AND target_user_id = command_record.result_user_id;
    IF NOT FOUND OR audit_record.target_id IS DISTINCT FROM command_record.result_job_id
        OR audit_record.created_at < command_record.created_at
        OR audit_record.created_at > command_record.completed_at THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched authority audit';
    END IF;
    SELECT ory_identity_id, user_role, active INTO target_external_id, target_role, target_active
        FROM public.cms_users WHERE id = command_record.result_user_id;
    IF NOT FOUND OR NOT EXISTS (SELECT 1 FROM public.cms_users WHERE active AND user_role = 1) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid authority state';
    END IF;
    IF command_record.operation_code = 2 THEN
        IF target_active OR NOT EXISTS (
            SELECT 1 FROM public.jobs WHERE id = command_record.result_job_id AND job_kind = 10
                AND created_by = command_record.actor_id AND payload->>'identityId' = target_external_id::text
        ) THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched accepted deactivation';
        END IF;
        expected_hash := sha256(convert_to('cms.identity.disable/v1', 'UTF8') || decode('00', 'hex')
            || uuid_send(command_record.result_user_id));
    ELSE
        IF NOT target_active OR audit_record.metadata->>'role' IS DISTINCT FROM target_role::text THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched accepted role';
        END IF;
        expected_hash := sha256(convert_to('cms.identity.role/v1', 'UTF8') || decode('00', 'hex')
            || decode(CASE target_role WHEN 1 THEN '01' WHEN 2 THEN '02' END, 'hex')
            || uuid_send(command_record.result_user_id));
    END IF;
    IF command_record.request_hash IS DISTINCT FROM expected_hash THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched authority request';
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_authority_complete AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code IN (2, 3))
    EXECUTE FUNCTION public.check_authority_acceptance();

COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY, 2 DISABLE_USER, 3 CHANGE_USER_ROLE.';
COMMENT ON COLUMN public.idempotency_keys.result_user_id IS
    'Committed local target for disablement and role changes, scoped by the immutable receipt.';
COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED.';
COMMENT ON COLUMN public.audit_events.target_type IS 'Closed numeric target: 1 JOB, 2 CMS_USER.';
COMMENT ON COLUMN public.audit_events.target_user_id IS 'Local target for disablement and role changes.';
COMMENT ON COLUMN public.audit_events.metadata IS
    'Strict numeric role for provision and role changes, empty for disablement. No provider or credential data.';
