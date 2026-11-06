ALTER TABLE public.idempotency_keys
    DROP CONSTRAINT idempotency_known_operation,
    DROP CONSTRAINT idempotency_result_shape,
    ADD COLUMN result_author_id uuid NULL REFERENCES public.authors(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD COLUMN result_author_global_revision_id uuid NULL
        REFERENCES public.author_revisions(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD COLUMN result_author_locale_revision_id uuid NULL
        REFERENCES public.author_translation_revisions(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT idempotency_known_operation CHECK (operation_code IN (1, 2, 3, 4)),
    ADD CONSTRAINT idempotency_author_receipt_key UNIQUE (actor_id, operation_code, command_id, result_author_id),
    ADD CONSTRAINT idempotency_result_shape CHECK (
        ((operation_code = 4 AND command_state = 2 AND result_author_id IS NOT NULL
            AND result_author_global_revision_id IS NOT NULL AND result_author_locale_revision_id IS NOT NULL)
            OR ((operation_code <> 4 OR command_state = 1)
                AND num_nonnulls(result_author_id, result_author_global_revision_id, result_author_locale_revision_id) = 0))
        AND (
            (command_state = 1 AND result_job_id IS NULL AND result_user_id IS NULL AND completed_at IS NULL)
            OR (command_state = 2 AND completed_at IS NOT NULL AND completed_at >= created_at
                AND CASE operation_code
                    WHEN 1 THEN result_job_id IS NOT NULL AND result_user_id IS NULL
                    WHEN 2 THEN result_job_id IS NOT NULL AND result_user_id IS NOT NULL
                    WHEN 3 THEN result_job_id IS NULL AND result_user_id IS NOT NULL
                    WHEN 4 THEN result_job_id IS NULL AND result_user_id IS NULL
                    ELSE false
                END)
        )
    );

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD COLUMN target_author_id uuid NULL REFERENCES public.authors(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT audit_events_author_command_fk
        FOREIGN KEY (actor_id, operation_code, command_id, target_author_id)
        REFERENCES public.idempotency_keys(actor_id, operation_code, command_id, result_author_id)
        ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        action_code = operation_code
        AND ((operation_code = 4) = (target_author_id IS NOT NULL))
        AND CASE operation_code
            WHEN 1 THEN target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NULL
            WHEN 2 THEN target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NOT NULL
            WHEN 3 THEN target_type = 2 AND target_id IS NULL AND target_user_id IS NOT NULL
            WHEN 4 THEN target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE UNIQUE INDEX audit_events_author_creation_once
    ON public.audit_events (actor_id, operation_code, command_id) WHERE operation_code = 4;

CREATE FUNCTION public.check_author_creation_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
        WHERE actor_id = NEW.actor_id AND operation_code = NEW.operation_code AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete author creation receipt';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.cms_users WHERE id = command_record.actor_id AND active AND user_role IN (1, 2)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inactive author creation actor';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.author_revisions AS shared
        JOIN public.author_translation_revisions AS localized
            ON localized.author_id = shared.author_id AND localized.change_id = shared.change_id
        JOIN public.metadata_changes AS change ON change.id = shared.change_id
        WHERE shared.id = command_record.result_author_global_revision_id
            AND localized.id = command_record.result_author_locale_revision_id
            AND shared.author_id = command_record.result_author_id
            AND shared.row_version = 1 AND localized.row_version = 1 AND shared.deleted_at IS NULL
            AND change.subject_kind = 1 AND change.action = 1 AND change.origin = 1
            AND change.actor_id = command_record.actor_id AND change.command_id = command_record.command_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched initial author snapshots';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = command_record.operation_code
            AND command_id = command_record.command_id AND target_author_id = command_record.result_author_id
            AND created_at BETWEEN command_record.created_at AND command_record.completed_at
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing author creation audit';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_author_creation_complete
    AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 4)
    EXECUTE FUNCTION public.check_author_creation_acceptance();

COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY, 2 DISABLE_USER, 3 CHANGE_USER_ROLE, 4 CREATE_AUTHOR.';
COMMENT ON COLUMN public.idempotency_keys.result_author_id IS 'Stable author ID returned for a completed create command.';
COMMENT ON COLUMN public.idempotency_keys.result_author_global_revision_id IS 'Initial shared snapshot returned on replay.';
COMMENT ON COLUMN public.idempotency_keys.result_author_locale_revision_id IS 'Initial localized snapshot returned on replay.';
COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED, 4 AUTHOR_CREATED.';
COMMENT ON COLUMN public.audit_events.target_type IS 'Closed numeric target: 1 JOB, 2 CMS_USER, 3 AUTHOR.';
COMMENT ON COLUMN public.audit_events.target_author_id IS 'Author targeted by the accepted create command.';
COMMENT ON COLUMN public.audit_events.metadata IS
    'Numeric role for provision or role change; empty for disablement and author creation. No content or credentials.';
