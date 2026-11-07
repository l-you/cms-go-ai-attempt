ALTER TABLE public.idempotency_keys
    DROP CONSTRAINT idempotency_known_operation,
    DROP CONSTRAINT idempotency_result_shape,
    ADD COLUMN result_tag_id uuid REFERENCES public.tags(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD COLUMN result_tag_global_revision_id uuid REFERENCES public.tag_revisions(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD COLUMN result_tag_locale_revision_id uuid
        REFERENCES public.tag_translation_revisions(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT idempotency_known_operation CHECK (operation_code IN (1, 2, 3, 4, 5, 6, 7)),
    ADD CONSTRAINT idempotency_tag_receipt_key UNIQUE (actor_id, operation_code, command_id, result_tag_id),
    ADD CONSTRAINT idempotency_tag_result_shape CHECK (
        num_nonnulls(result_tag_id, result_tag_global_revision_id, result_tag_locale_revision_id) =
            CASE WHEN operation_code = 7 AND command_state = 2 THEN 3 ELSE 0 END
    ),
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
                WHEN 6 THEN result_job_id IS NULL AND result_user_id IS NULL
                    AND result_author_id IS NOT NULL AND result_author_global_revision_id IS NOT NULL
                    AND result_author_locale_revision_id IS NULL
                WHEN 7 THEN num_nonnulls(result_job_id, result_user_id, result_author_id,
                    result_author_global_revision_id, result_author_locale_revision_id) = 0
                ELSE false
            END)
    );

-- Operation 7 is still prohibited by the audit shape while this partial index is built.
CREATE UNIQUE INDEX audit_events_tag_creation_once
    ON public.audit_events (actor_id, operation_code, command_id) WHERE operation_code = 7;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD COLUMN target_tag_id uuid REFERENCES public.tags(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT audit_events_tag_command_fk
        FOREIGN KEY (actor_id, operation_code, command_id, target_tag_id)
        REFERENCES public.idempotency_keys(actor_id, operation_code, command_id, result_tag_id)
        ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code = 7) = (target_tag_id IS NOT NULL))
        AND CASE operation_code
            WHEN 1 THEN action_code = 1 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NULL
            WHEN 2 THEN action_code = 2 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NOT NULL
            WHEN 3 THEN action_code = 3 AND target_type = 2 AND target_id IS NULL AND target_user_id IS NOT NULL
            WHEN 4 THEN action_code = 4 AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 5 THEN action_code IN (5, 6, 7) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 6 THEN action_code IN (8, 9, 10) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 7 THEN action_code = 11 AND target_type = 4 AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.check_tag_creation_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
    snapshot record;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
    WHERE actor_id = NEW.actor_id AND operation_code = 7 AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete tag creation receipt';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.cms_users WHERE id = command_record.actor_id AND active AND user_role IN (1, 2)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inactive tag creation actor';
    END IF;

    SELECT localized.locale, localized.title, shared.identifier, registry.enabled, registry.search_config
    INTO snapshot
    FROM public.tag_revisions AS shared
    JOIN public.tag_translation_revisions AS localized ON localized.tag_id = shared.tag_id
        AND localized.change_id = shared.change_id
    JOIN public.tags AS tag ON tag.id = shared.tag_id AND tag.current_revision_id = shared.id
    JOIN public.tag_translations AS head ON head.tag_id = localized.tag_id AND head.locale = localized.locale
        AND head.current_revision_id = localized.id
    JOIN public.metadata_changes AS change ON change.id = shared.change_id
    JOIN public.locales AS registry ON registry.code = localized.locale
    WHERE shared.id = command_record.result_tag_global_revision_id
        AND localized.id = command_record.result_tag_locale_revision_id
        AND shared.tag_id = command_record.result_tag_id AND tag.deleted_at IS NULL
        AND shared.row_version = 1 AND localized.row_version = 1
        AND change.subject_kind = 2 AND change.action = 1 AND change.origin = 1
        AND change.actor_id = command_record.actor_id AND change.command_id = command_record.command_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched initial tag snapshots';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = 7 AND command_id = command_record.command_id
            AND target_tag_id = command_record.result_tag_id AND action_code = 11
            AND created_at BETWEEN command_record.created_at AND command_record.completed_at
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing tag creation audit';
    END IF;

    IF snapshot.enabled AND NOT EXISTS (
        SELECT 1 FROM public.search_documents AS document
        WHERE document.subject_kind = 3 AND document.subject_id = command_record.result_tag_id
            AND document.locale = snapshot.locale
            AND document.tag_global_revision_id = command_record.result_tag_global_revision_id
            AND document.tag_locale_revision_id = command_record.result_tag_locale_revision_id
            AND document.display_title = snapshot.title AND document.body_text = snapshot.identifier
            AND document.search_config = snapshot.search_config
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing initial tag search projection';
    END IF;

    IF NOT snapshot.enabled AND EXISTS (
        SELECT 1 FROM public.search_documents
        WHERE subject_kind = 3 AND subject_id = command_record.result_tag_id AND locale = snapshot.locale
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'disabled tag locale has a search projection';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_tag_creation_complete
    AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 7)
    EXECUTE FUNCTION public.check_tag_creation_acceptance();

COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY, 2 DISABLE_USER, 3 CHANGE_USER_ROLE, 4 CREATE_AUTHOR, 5 WRITE_AUTHOR_TRANSLATION, 6 WRITE_AUTHOR_SHARED, 7 CREATE_TAG.';
COMMENT ON COLUMN public.audit_events.target_type IS 'Closed numeric target: 1 JOB, 2 CMS_USER, 3 AUTHOR, 4 TAG.';
COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED, 4 AUTHOR_CREATED, 5 AUTHOR_TRANSLATION_EDITED, 6 AUTHOR_TRANSLATION_RESTORED, 7 AUTHOR_TRANSLATION_ADDED, 8 AUTHOR_SHARED_EDITED, 9 AUTHOR_SHARED_RESTORED, 10 AUTHOR_RETIRED, 11 TAG_CREATED.';
