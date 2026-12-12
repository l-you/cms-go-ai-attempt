ALTER TABLE public.idempotency_keys
    DROP CONSTRAINT idempotency_known_operation,
    DROP CONSTRAINT idempotency_result_shape,
    DROP CONSTRAINT idempotency_external_link_result_shape,
    ADD CONSTRAINT idempotency_known_operation CHECK (operation_code IN (1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)),
    ADD CONSTRAINT idempotency_external_link_result_shape CHECK (
        num_nonnulls(result_external_link_id, result_external_link_global_revision_id, result_external_link_locale_revision_id) =
            CASE
                WHEN operation_code = 9 AND command_state = 2 THEN 3
                WHEN operation_code IN (10, 11) AND command_state = 2 THEN 2
                ELSE 0
            END
        AND (operation_code NOT IN (10, 11) OR command_state <> 2 OR result_external_link_id IS NOT NULL)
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
                WHEN 10 THEN num_nonnulls(result_job_id, result_user_id, result_author_id,
                    result_author_global_revision_id, result_author_locale_revision_id) = 0
                WHEN 11 THEN num_nonnulls(result_job_id, result_user_id, result_author_id,
                    result_author_global_revision_id, result_author_locale_revision_id) = 0
                ELSE false
            END)
    );

-- Operation 11 is still prohibited by the audit shape while this partial index is built.
CREATE UNIQUE INDEX audit_events_external_link_write_once
    ON public.audit_events (actor_id, operation_code, command_id) WHERE operation_code = 11;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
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
            WHEN 10 THEN action_code = 19 AND target_type = 5 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 11 THEN action_code IN (20, 21, 22, 23) AND target_type = 5
                AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.check_external_link_write_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    receipt public.idempotency_keys%ROWTYPE;
    snapshot record;
BEGIN
    SELECT * INTO receipt FROM public.idempotency_keys
    WHERE actor_id = NEW.actor_id AND operation_code = 11 AND command_id = NEW.command_id;
    IF NOT FOUND OR receipt.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete external_link write receipt';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.cms_users WHERE id = receipt.actor_id AND active AND user_role IN (1, 2)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inactive external_link write actor';
    END IF;

    SELECT revision.change_id,
        CASE WHEN revision.deleted_at IS NULL THEN 2 ELSE 4 END AS change_action,
        CASE WHEN revision.deleted_at IS NULL THEN 20 ELSE 23 END AS audit_action
    INTO snapshot
    FROM public.external_link_revisions AS revision
    JOIN public.external_links AS head ON head.id = revision.external_link_id AND head.current_revision_id = revision.id
    WHERE revision.id = receipt.result_external_link_global_revision_id
        AND head.id = receipt.result_external_link_id AND revision.row_version > 1
    UNION ALL
    SELECT revision.change_id, 2, CASE WHEN revision.row_version = 1 THEN 22 ELSE 21 END
    FROM public.external_link_translation_revisions AS revision
    JOIN public.external_link_translations AS head ON head.external_link_id = revision.external_link_id
        AND head.locale = revision.locale AND head.current_revision_id = revision.id
    JOIN public.external_links AS link ON link.id = revision.external_link_id AND link.deleted_at IS NULL
    JOIN public.locales AS registry ON registry.code = revision.locale AND registry.enabled
    WHERE revision.id = receipt.result_external_link_locale_revision_id
        AND link.id = receipt.result_external_link_id AND head.origin = 1;

    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched external_link write snapshot';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.metadata_changes AS change WHERE change.id = snapshot.change_id
            AND change.subject_kind = 3 AND change.action = snapshot.change_action
            AND change.origin = 1 AND change.command_scope = 1
            AND change.actor_id = receipt.actor_id AND change.command_id = receipt.command_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched external_link write change';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.audit_events
        WHERE actor_id = receipt.actor_id AND operation_code = 11 AND command_id = receipt.command_id
            AND target_external_link_id = receipt.result_external_link_id AND action_code = snapshot.audit_action
            AND created_at BETWEEN receipt.created_at AND receipt.completed_at
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing or mismatched external_link write audit';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_external_link_write_complete
    AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 11)
    EXECUTE FUNCTION public.check_external_link_write_acceptance();

COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY, 2 DISABLE_USER, 3 CHANGE_USER_ROLE, 4 CREATE_AUTHOR, 5 WRITE_AUTHOR_TRANSLATION, 6 WRITE_AUTHOR_SHARED, 7 CREATE_TAG, 8 WRITE_TAG, 9 CREATE_EXTERNAL_LINK, 10 RESTORE_EXTERNAL_LINK, 11 WRITE_EXTERNAL_LINK.';
COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED, 4 AUTHOR_CREATED, 5 AUTHOR_TRANSLATION_EDITED, 6 AUTHOR_TRANSLATION_RESTORED, 7 AUTHOR_TRANSLATION_ADDED, 8 AUTHOR_SHARED_EDITED, 9 AUTHOR_SHARED_RESTORED, 10 AUTHOR_RETIRED, 11 TAG_CREATED, 12 TAG_IDENTIFIER_EDITED, 13 TAG_SHARED_RESTORED, 14 TAG_RETIRED, 15 TAG_LOCALE_ADDED, 16 TAG_TITLE_EDITED, 17 TAG_TITLE_RESTORED, 18 EXTERNAL_LINK_CREATED, 19 EXTERNAL_LINK_RESTORED, 20 EXTERNAL_LINK_TARGET_EDITED, 21 EXTERNAL_LINK_TITLE_EDITED, 22 EXTERNAL_LINK_LOCALE_ADDED, 23 EXTERNAL_LINK_RETIRED.';
