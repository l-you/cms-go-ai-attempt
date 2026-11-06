ALTER TABLE public.idempotency_keys
    DROP CONSTRAINT idempotency_known_operation,
    DROP CONSTRAINT idempotency_result_shape,
    ADD CONSTRAINT idempotency_known_operation CHECK (operation_code IN (1, 2, 3, 4, 5)),
    ADD CONSTRAINT idempotency_result_shape CHECK (
        (command_state = 1 AND completed_at IS NULL AND num_nonnulls(
            result_job_id, result_user_id, result_author_id,
            result_author_global_revision_id, result_author_locale_revision_id
        ) = 0)
        OR (command_state = 2 AND completed_at IS NOT NULL AND completed_at >= created_at
            AND CASE operation_code
                WHEN 1 THEN result_job_id IS NOT NULL AND result_user_id IS NULL
                    AND num_nonnulls(result_author_id, result_author_global_revision_id, result_author_locale_revision_id) = 0
                WHEN 2 THEN result_job_id IS NOT NULL AND result_user_id IS NOT NULL
                    AND num_nonnulls(result_author_id, result_author_global_revision_id, result_author_locale_revision_id) = 0
                WHEN 3 THEN result_job_id IS NULL AND result_user_id IS NOT NULL
                    AND num_nonnulls(result_author_id, result_author_global_revision_id, result_author_locale_revision_id) = 0
                WHEN 4 THEN result_job_id IS NULL AND result_user_id IS NULL
                    AND num_nonnulls(result_author_id, result_author_global_revision_id, result_author_locale_revision_id) = 3
                WHEN 5 THEN result_job_id IS NULL AND result_user_id IS NULL
                    AND result_author_id IS NOT NULL AND result_author_global_revision_id IS NULL
                    AND result_author_locale_revision_id IS NOT NULL
                ELSE false
            END)
    );

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5)) = (target_author_id IS NOT NULL))
        AND CASE operation_code
            WHEN 1 THEN action_code = 1 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NULL
            WHEN 2 THEN action_code = 2 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NOT NULL
            WHEN 3 THEN action_code = 3 AND target_type = 2 AND target_id IS NULL AND target_user_id IS NOT NULL
            WHEN 4 THEN action_code = 4 AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 5 THEN action_code IN (5, 6) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE UNIQUE INDEX audit_events_author_translation_once
    ON public.audit_events (actor_id, operation_code, command_id) WHERE operation_code = 5;

CREATE FUNCTION public.check_author_translation_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
    snapshot record;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
    WHERE actor_id = NEW.actor_id AND operation_code = NEW.operation_code AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete author translation receipt';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.cms_users WHERE id = command_record.actor_id AND active AND user_role IN (1, 2)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inactive author translation actor';
    END IF;

    SELECT revision.locale, revision.name, revision.bio, registry.enabled,
        change.action, author.current_revision_id AS shared_revision_id
    INTO snapshot
    FROM public.author_translation_revisions AS revision
    JOIN public.metadata_changes AS change ON change.id = revision.change_id
    JOIN public.author_translations AS head
        ON head.author_id = revision.author_id AND head.locale = revision.locale
        AND head.current_revision_id = revision.id
    JOIN public.authors AS author ON author.id = revision.author_id AND author.deleted_at IS NULL
    JOIN public.locales AS registry ON registry.code = revision.locale
    WHERE revision.id = command_record.result_author_locale_revision_id
        AND revision.author_id = command_record.result_author_id AND revision.row_version > 1
        AND change.subject_kind = 1 AND change.action IN (2, 3) AND change.origin = 1
        AND change.actor_id = command_record.actor_id AND change.command_id = command_record.command_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched author translation snapshot';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = command_record.operation_code
            AND command_id = command_record.command_id AND target_author_id = command_record.result_author_id
            AND action_code = CASE snapshot.action WHEN 2 THEN 5 ELSE 6 END
            AND created_at BETWEEN command_record.created_at AND command_record.completed_at
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing matching author translation audit';
    END IF;

    IF snapshot.enabled THEN
        IF NOT EXISTS (
            SELECT 1 FROM public.search_documents AS document
            WHERE document.subject_kind = 2 AND document.subject_id = command_record.result_author_id
                AND document.locale = snapshot.locale
                AND document.author_global_revision_id = snapshot.shared_revision_id
                AND document.author_locale_revision_id = command_record.result_author_locale_revision_id
                AND document.display_title = snapshot.name AND document.body_text = coalesce(snapshot.bio, '')
        ) THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing current author translation search projection';
        END IF;
    ELSIF EXISTS (
        SELECT 1 FROM public.search_documents AS document
        WHERE document.subject_kind = 2 AND document.subject_id = command_record.result_author_id
            AND document.locale = snapshot.locale
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'disabled author translation has a search projection';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_author_translation_complete
    AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 5)
    EXECUTE FUNCTION public.check_author_translation_acceptance();

COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY, 2 DISABLE_USER, 3 CHANGE_USER_ROLE, 4 CREATE_AUTHOR, 5 WRITE_AUTHOR_TRANSLATION.';
COMMENT ON COLUMN public.idempotency_keys.result_author_id IS 'Stable author ID returned for an accepted author command.';
COMMENT ON COLUMN public.idempotency_keys.result_author_locale_revision_id IS
    'Immutable localized snapshot returned on create, edit or restore replay.';
COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED, 4 AUTHOR_CREATED, 5 AUTHOR_TRANSLATION_EDITED, 6 AUTHOR_TRANSLATION_RESTORED.';
COMMENT ON COLUMN public.audit_events.target_author_id IS 'Author targeted by the accepted editorial command.';
COMMENT ON COLUMN public.audit_events.metadata IS
    'Numeric role for provision or role change; empty for disablement and author commands. No content or credentials.';
