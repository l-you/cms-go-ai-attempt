ALTER TABLE public.idempotency_keys
    DROP CONSTRAINT idempotency_known_operation,
    DROP CONSTRAINT idempotency_result_shape,
    ADD COLUMN result_external_link_id uuid REFERENCES public.external_links(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD COLUMN result_external_link_global_revision_id uuid REFERENCES public.external_link_revisions(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD COLUMN result_external_link_locale_revision_id uuid
        REFERENCES public.external_link_translation_revisions(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT idempotency_known_operation CHECK (operation_code IN (1, 2, 3, 4, 5, 6, 7, 8, 9)),
    ADD CONSTRAINT idempotency_external_link_receipt_key UNIQUE (actor_id, operation_code, command_id, result_external_link_id),
    ADD CONSTRAINT idempotency_external_link_result_shape CHECK (
        num_nonnulls(result_external_link_id, result_external_link_global_revision_id, result_external_link_locale_revision_id) =
            CASE WHEN operation_code = 9 AND command_state = 2 THEN 3 ELSE 0 END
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
                WHEN 8 THEN num_nonnulls(result_job_id, result_user_id, result_author_id,
                    result_author_global_revision_id, result_author_locale_revision_id) = 0
                WHEN 9 THEN num_nonnulls(result_job_id, result_user_id, result_author_id,
                    result_author_global_revision_id, result_author_locale_revision_id) = 0
                ELSE false
            END)
    );

-- Operation 9 is still prohibited by the audit shape while this partial index is built.
CREATE UNIQUE INDEX audit_events_external_link_creation_once
    ON public.audit_events (actor_id, operation_code, command_id) WHERE operation_code = 9;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD COLUMN target_external_link_id uuid REFERENCES public.external_links(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    ADD CONSTRAINT audit_events_external_link_command_fk
        FOREIGN KEY (actor_id, operation_code, command_id, target_external_link_id)
        REFERENCES public.idempotency_keys(actor_id, operation_code, command_id, result_external_link_id)
        ON UPDATE NO ACTION ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code = 9) = (target_external_link_id IS NOT NULL))
        AND CASE operation_code
            WHEN 1 THEN action_code = 1 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NULL
            WHEN 2 THEN action_code = 2 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NOT NULL
            WHEN 3 THEN action_code = 3 AND target_type = 2 AND target_id IS NULL AND target_user_id IS NOT NULL
            WHEN 4 THEN action_code = 4 AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 5 THEN action_code IN (5, 6, 7) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 6 THEN action_code IN (8, 9, 10) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 7 THEN action_code = 11 AND target_type = 4 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 8 THEN action_code IN (12, 13, 14, 15, 16, 17) AND target_type = 4
                AND target_id IS NULL AND target_user_id IS NULL
            WHEN 9 THEN action_code = 18 AND target_type = 5 AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.check_external_link_creation_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
    WHERE actor_id = NEW.actor_id AND operation_code = 9 AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete external_link creation receipt';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.cms_users WHERE id = command_record.actor_id AND active AND user_role IN (1, 2)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inactive external_link creation actor';
    END IF;

    PERFORM 1
    FROM public.external_link_revisions AS shared
    JOIN public.external_link_translation_revisions AS localized ON localized.external_link_id = shared.external_link_id
        AND localized.change_id = shared.change_id
    JOIN public.external_links AS external_link ON external_link.id = shared.external_link_id
        AND external_link.current_revision_id = shared.id
    JOIN public.external_link_translations AS head ON head.external_link_id = localized.external_link_id
        AND head.locale = localized.locale
        AND head.current_revision_id = localized.id
    JOIN public.metadata_changes AS change ON change.id = shared.change_id
    WHERE shared.id = command_record.result_external_link_global_revision_id
        AND localized.id = command_record.result_external_link_locale_revision_id
        AND shared.external_link_id = command_record.result_external_link_id AND external_link.deleted_at IS NULL
        AND shared.row_version = 1 AND localized.row_version = 1
        AND shared.deleted_at IS NULL
        AND change.subject_kind = 3 AND change.action = 1 AND change.origin = 1 AND change.command_scope = 1
        AND change.actor_id = command_record.actor_id AND change.command_id = command_record.command_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched initial external_link snapshots';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = 9 AND command_id = command_record.command_id
            AND target_external_link_id = command_record.result_external_link_id AND action_code = 18
            AND created_at BETWEEN command_record.created_at AND command_record.completed_at
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing external_link creation audit';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_external_link_creation_complete
    AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 9)
    EXECUTE FUNCTION public.check_external_link_creation_acceptance();

COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY, 2 DISABLE_USER, 3 CHANGE_USER_ROLE, 4 CREATE_AUTHOR, 5 WRITE_AUTHOR_TRANSLATION, 6 WRITE_AUTHOR_SHARED, 7 CREATE_TAG, 8 WRITE_TAG, 9 CREATE_EXTERNAL_LINK.';
COMMENT ON COLUMN public.audit_events.target_type IS
    'Closed numeric target: 1 JOB, 2 CMS_USER, 3 AUTHOR, 4 TAG, 5 EXTERNAL_LINK.';
COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED, 4 AUTHOR_CREATED, 5 AUTHOR_TRANSLATION_EDITED, 6 AUTHOR_TRANSLATION_RESTORED, 7 AUTHOR_TRANSLATION_ADDED, 8 AUTHOR_SHARED_EDITED, 9 AUTHOR_SHARED_RESTORED, 10 AUTHOR_RETIRED, 11 TAG_CREATED, 12 TAG_IDENTIFIER_EDITED, 13 TAG_SHARED_RESTORED, 14 TAG_RETIRED, 15 TAG_LOCALE_ADDED, 16 TAG_TITLE_EDITED, 17 TAG_TITLE_RESTORED, 18 EXTERNAL_LINK_CREATED.';
