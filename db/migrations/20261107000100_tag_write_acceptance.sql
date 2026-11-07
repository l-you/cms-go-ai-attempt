ALTER TABLE public.metadata_changes
    DROP CONSTRAINT metadata_changes_command_scope,
    ADD CONSTRAINT metadata_changes_command_scope CHECK (
        command_scope = 1
        OR (command_scope = 2 AND subject_kind = 1 AND action IN (2, 3, 4) AND origin = 1)
        OR (command_scope = 3 AND subject_kind = 2 AND action IN (2, 3, 4) AND origin = 1)
    );

-- Existing rows have scope 1 or 2 under the previous constraint.
CREATE UNIQUE INDEX metadata_changes_tag_write_once
    ON public.metadata_changes (actor_id, command_id) WHERE command_scope = 3;

ALTER TABLE public.idempotency_keys
    ADD COLUMN tag_write_unchanged boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT idempotency_tag_write_unchanged_shape
        CHECK (NOT tag_write_unchanged OR (operation_code = 8 AND command_state = 2));

ALTER TABLE public.idempotency_keys
    DROP CONSTRAINT idempotency_known_operation,
    DROP CONSTRAINT idempotency_result_shape,
    DROP CONSTRAINT idempotency_tag_result_shape,
    ADD CONSTRAINT idempotency_known_operation CHECK (operation_code IN (1, 2, 3, 4, 5, 6, 7, 8)),
    ADD CONSTRAINT idempotency_tag_result_shape CHECK (
        CASE WHEN command_state = 2 AND operation_code = 7
            THEN num_nonnulls(result_tag_id, result_tag_global_revision_id, result_tag_locale_revision_id) = 3
        WHEN command_state = 2 AND operation_code = 8
            THEN result_tag_id IS NOT NULL
                AND num_nonnulls(result_tag_global_revision_id, result_tag_locale_revision_id) = 1
        ELSE num_nonnulls(result_tag_id, result_tag_global_revision_id, result_tag_locale_revision_id) = 0 END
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
                ELSE false
            END)
    );

-- The previous audit shape prohibits operation 8, so this index starts with no matching rows.
CREATE UNIQUE INDEX audit_events_tag_write_once
    ON public.audit_events (actor_id, operation_code, command_id) WHERE operation_code = 8;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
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
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.check_tag_write_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
    snapshot record;
    expected_audit smallint;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
    WHERE actor_id = NEW.actor_id AND operation_code = 8 AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete tag write receipt';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.cms_users WHERE id = command_record.actor_id AND active AND user_role IN (1, 2)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inactive tag write actor';
    END IF;

    SELECT revision.id, revision.row_version, revision.change_id, NULL::text AS locale,
        tag.identifier, NULL::text AS title, tag.deleted_at IS NOT NULL AS retired,
        tag.current_revision_id AS shared_revision_id,
        change.action, change.origin, change.command_scope, change.actor_id, change.command_id
    INTO snapshot
    FROM public.tag_revisions AS revision
    JOIN public.tags AS tag ON tag.id = revision.tag_id AND tag.current_revision_id = revision.id
    JOIN public.metadata_changes AS change ON change.id = revision.change_id
    WHERE revision.id = command_record.result_tag_global_revision_id AND tag.id = command_record.result_tag_id
    UNION ALL
    SELECT revision.id, revision.row_version, revision.change_id, revision.locale,
        tag.identifier, revision.title, false, tag.current_revision_id,
        change.action, change.origin, change.command_scope, change.actor_id, change.command_id
    FROM public.tag_translation_revisions AS revision
    JOIN public.tag_translations AS head ON head.tag_id = revision.tag_id AND head.locale = revision.locale
        AND head.current_revision_id = revision.id
    JOIN public.tags AS tag ON tag.id = revision.tag_id AND tag.deleted_at IS NULL
    JOIN public.metadata_changes AS change ON change.id = revision.change_id
    WHERE revision.id = command_record.result_tag_locale_revision_id AND tag.id = command_record.result_tag_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched tag write snapshot';
    END IF;

    IF command_record.tag_write_unchanged THEN
        IF snapshot.retired OR EXISTS (
            SELECT 1 FROM public.metadata_changes
            WHERE actor_id = command_record.actor_id AND command_id = command_record.command_id AND command_scope = 3
        ) OR EXISTS (
            SELECT 1 FROM public.audit_events
            WHERE actor_id = command_record.actor_id AND operation_code = 8 AND command_id = command_record.command_id
        ) THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid unchanged tag write receipt';
        END IF;
        RETURN NULL;
    END IF;

    IF snapshot.command_scope <> 3 OR snapshot.origin <> 1 OR snapshot.actor_id <> command_record.actor_id
        OR snapshot.command_id <> command_record.command_id
        OR (snapshot.locale IS NULL AND snapshot.row_version < 2)
        OR (snapshot.locale IS NOT NULL AND snapshot.action = 4)
        OR (snapshot.row_version = 1 AND snapshot.action <> 2)
        OR (snapshot.locale IS NULL AND snapshot.action = 2 AND snapshot.retired)
        OR (snapshot.action = 4 AND NOT snapshot.retired) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid tag write change';
    END IF;

    IF snapshot.locale IS NULL THEN
        expected_audit := CASE snapshot.action WHEN 2 THEN 12 WHEN 3 THEN 13 ELSE 14 END;
    ELSE
        expected_audit := CASE WHEN snapshot.row_version = 1 THEN 15 WHEN snapshot.action = 2 THEN 16 ELSE 17 END;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = 8 AND command_id = command_record.command_id
            AND target_tag_id = command_record.result_tag_id AND action_code = expected_audit
            AND created_at BETWEEN command_record.created_at AND command_record.completed_at
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing matching tag write audit';
    END IF;

    IF NOT snapshot.retired AND EXISTS (
        SELECT 1 FROM public.tag_translations AS localized
        JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
        WHERE localized.tag_id = command_record.result_tag_id
            AND (snapshot.locale IS NULL OR localized.locale = snapshot.locale)
            AND NOT EXISTS (
                SELECT 1 FROM public.search_documents AS document
                WHERE document.subject_kind = 3 AND document.subject_id = localized.tag_id
                    AND document.locale = localized.locale
                    AND document.tag_global_revision_id = snapshot.shared_revision_id
                    AND document.tag_locale_revision_id = localized.current_revision_id
                    AND document.display_title = localized.title AND document.body_text = snapshot.identifier
                    AND document.search_config = registry.search_config
            )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing current tag write search projection';
    END IF;

    IF EXISTS (
        SELECT 1 FROM public.search_documents AS document
        WHERE document.subject_kind = 3 AND document.subject_id = command_record.result_tag_id
            AND (snapshot.locale IS NULL OR document.locale = snapshot.locale)
            AND (snapshot.retired OR NOT EXISTS (
                SELECT 1 FROM public.tag_translations AS localized
                JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
                WHERE localized.tag_id = document.subject_id AND localized.locale = document.locale
            ))
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'ineligible tag write search projection';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_tag_write_complete
    AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 8)
    EXECUTE FUNCTION public.check_tag_write_acceptance();

COMMENT ON COLUMN public.metadata_changes.command_scope IS
    'Closed numeric scope: 1 ORIGINAL, 2 WRITE_AUTHOR_SHARED, 3 WRITE_TAG.';
COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY, 2 DISABLE_USER, 3 CHANGE_USER_ROLE, 4 CREATE_AUTHOR, 5 WRITE_AUTHOR_TRANSLATION, 6 WRITE_AUTHOR_SHARED, 7 CREATE_TAG, 8 WRITE_TAG.';
COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED, 4 AUTHOR_CREATED, 5 AUTHOR_TRANSLATION_EDITED, 6 AUTHOR_TRANSLATION_RESTORED, 7 AUTHOR_TRANSLATION_ADDED, 8 AUTHOR_SHARED_EDITED, 9 AUTHOR_SHARED_RESTORED, 10 AUTHOR_RETIRED, 11 TAG_CREATED, 12 TAG_IDENTIFIER_EDITED, 13 TAG_SHARED_RESTORED, 14 TAG_RETIRED, 15 TAG_LOCALE_ADDED, 16 TAG_TITLE_EDITED, 17 TAG_TITLE_RESTORED.';
