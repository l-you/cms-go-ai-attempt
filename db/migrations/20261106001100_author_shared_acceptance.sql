ALTER TABLE public.metadata_changes
    ADD COLUMN command_scope smallint NOT NULL DEFAULT 1,
    ADD CONSTRAINT metadata_changes_command_scope CHECK (
        command_scope = 1 OR (command_scope = 2 AND subject_kind = 1 AND action IN (2, 3, 4) AND origin = 1)
    );

CREATE UNIQUE INDEX metadata_changes_original_command_once
    ON public.metadata_changes (actor_id, subject_kind, action, command_id) WHERE command_scope = 1;
-- All existing history has scope 1. The new partial index initially has no matching rows.
CREATE UNIQUE INDEX metadata_changes_shared_author_command_once
    ON public.metadata_changes (actor_id, command_id) WHERE command_scope = 2;
ALTER TABLE public.metadata_changes DROP CONSTRAINT metadata_changes_command_once;

ALTER TABLE public.idempotency_keys
    ADD COLUMN author_shared_unchanged boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT idempotency_author_shared_unchanged_shape
        CHECK (NOT author_shared_unchanged OR (operation_code = 6 AND command_state = 2));

ALTER TABLE public.idempotency_keys
    DROP CONSTRAINT idempotency_known_operation,
    DROP CONSTRAINT idempotency_result_shape,
    ADD CONSTRAINT idempotency_known_operation CHECK (operation_code IN (1, 2, 3, 4, 5, 6)),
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
                ELSE false
            END)
    );

-- Operation 6 is still prohibited when the partial index is built.
CREATE UNIQUE INDEX audit_events_author_shared_once
    ON public.audit_events (actor_id, operation_code, command_id) WHERE operation_code = 6;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND CASE operation_code
            WHEN 1 THEN action_code = 1 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NULL
            WHEN 2 THEN action_code = 2 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NOT NULL
            WHEN 3 THEN action_code = 3 AND target_type = 2 AND target_id IS NULL AND target_user_id IS NOT NULL
            WHEN 4 THEN action_code = 4 AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 5 THEN action_code IN (5, 6, 7) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 6 THEN action_code IN (8, 9, 10) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE OR REPLACE FUNCTION public.check_author_translation_acceptance() RETURNS trigger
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

    IF command_record.author_translation_unchanged THEN
        IF NOT EXISTS (
            SELECT 1 FROM public.author_translation_revisions AS revision
            JOIN public.author_translations AS head ON head.author_id = revision.author_id
                AND head.locale = revision.locale AND head.current_revision_id = revision.id
            JOIN public.authors AS author ON author.id = revision.author_id AND author.deleted_at IS NULL
            JOIN public.metadata_changes AS change ON change.id = revision.change_id
            WHERE revision.id = command_record.result_author_locale_revision_id
                AND revision.author_id = command_record.result_author_id
                AND change.command_scope = 1
                AND NOT (change.action IN (2, 3) AND change.actor_id = command_record.actor_id
                    AND change.command_id = command_record.command_id)
        ) OR EXISTS (
            SELECT 1 FROM public.audit_events
            WHERE actor_id = command_record.actor_id AND operation_code = command_record.operation_code
                AND command_id = command_record.command_id
        ) THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid unchanged author translation receipt';
        END IF;

        RETURN NULL;
    END IF;

    SELECT revision.locale, revision.name, revision.bio, revision.row_version, registry.enabled,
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
        AND revision.author_id = command_record.result_author_id AND (revision.row_version > 1 OR change.action = 2)
        AND change.subject_kind = 1 AND change.command_scope = 1 AND change.action IN (2, 3) AND change.origin = 1
        AND change.actor_id = command_record.actor_id AND change.command_id = command_record.command_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched author translation snapshot';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = command_record.operation_code
            AND command_id = command_record.command_id AND target_author_id = command_record.result_author_id
            AND action_code = CASE WHEN snapshot.row_version = 1 THEN 7 WHEN snapshot.action = 2 THEN 5 ELSE 6 END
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

CREATE FUNCTION public.check_author_shared_acceptance() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $$
DECLARE
    command_record public.idempotency_keys%ROWTYPE;
    snapshot record;
BEGIN
    SELECT * INTO command_record FROM public.idempotency_keys
    WHERE actor_id = NEW.actor_id AND operation_code = 6 AND command_id = NEW.command_id;
    IF NOT FOUND OR command_record.command_state <> 2 THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'incomplete shared author receipt';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.cms_users WHERE id = command_record.actor_id AND active AND user_role IN (1, 2)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'inactive shared author actor';
    END IF;

    SELECT revision.row_version, revision.deleted_at, change.action, change.command_scope,
        change.actor_id, change.command_id
    INTO snapshot
    FROM public.author_revisions AS revision
    JOIN public.metadata_changes AS change ON change.id = revision.change_id
    JOIN public.authors AS head ON head.id = revision.author_id AND head.current_revision_id = revision.id
    WHERE revision.id = command_record.result_author_global_revision_id
        AND revision.author_id = command_record.result_author_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'mismatched shared author snapshot';
    END IF;

    IF command_record.author_shared_unchanged THEN
        IF snapshot.deleted_at IS NOT NULL OR EXISTS (
            SELECT 1 FROM public.metadata_changes
            WHERE actor_id = command_record.actor_id AND command_id = command_record.command_id AND command_scope = 2
        ) OR EXISTS (
            SELECT 1 FROM public.audit_events
            WHERE actor_id = command_record.actor_id AND operation_code = 6 AND command_id = command_record.command_id
        ) THEN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid unchanged shared author receipt';
        END IF;
        RETURN NULL;
    END IF;

    IF snapshot.row_version < 2 OR snapshot.command_scope <> 2
        OR snapshot.actor_id <> command_record.actor_id OR snapshot.command_id <> command_record.command_id
        OR (snapshot.action = 2 AND snapshot.deleted_at IS NOT NULL)
        OR (snapshot.action = 4 AND snapshot.deleted_at IS NULL) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'invalid shared author change';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM public.audit_events
        WHERE actor_id = command_record.actor_id AND operation_code = 6 AND command_id = command_record.command_id
            AND target_author_id = command_record.result_author_id
            AND action_code = CASE snapshot.action WHEN 2 THEN 8 WHEN 3 THEN 9 ELSE 10 END
            AND created_at BETWEEN command_record.created_at AND command_record.completed_at
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing matching shared author audit';
    END IF;

    IF snapshot.deleted_at IS NULL AND EXISTS (
        SELECT 1 FROM public.author_translations AS localized
        JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
        WHERE localized.author_id = command_record.result_author_id AND NOT EXISTS (
            SELECT 1 FROM public.search_documents AS document
            WHERE document.subject_kind = 2 AND document.subject_id = localized.author_id
                AND document.locale = localized.locale
                AND document.author_global_revision_id = command_record.result_author_global_revision_id
                AND document.author_locale_revision_id = localized.current_revision_id
                AND document.display_title = localized.name AND document.body_text = coalesce(localized.bio, '')
                AND document.search_config = registry.search_config
        )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'missing current shared author search projection';
    END IF;

    IF EXISTS (
        SELECT 1 FROM public.search_documents AS document
        WHERE document.subject_kind = 2 AND document.subject_id = command_record.result_author_id
            AND (snapshot.deleted_at IS NOT NULL OR NOT EXISTS (
                SELECT 1 FROM public.author_translations AS localized
                JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
                WHERE localized.author_id = document.subject_id AND localized.locale = document.locale
            ))
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'ineligible shared author search projection';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER idempotency_keys_author_shared_complete
    AFTER INSERT OR UPDATE ON public.idempotency_keys
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 6)
    EXECUTE FUNCTION public.check_author_shared_acceptance();

COMMENT ON COLUMN public.metadata_changes.command_scope IS
    'Closed numeric scope: 1 ORIGINAL, 2 WRITE_AUTHOR_SHARED.';
COMMENT ON COLUMN public.idempotency_keys.operation_code IS
    'Closed numeric operation: 1 PROVISION_IDENTITY, 2 DISABLE_USER, 3 CHANGE_USER_ROLE, 4 CREATE_AUTHOR, 5 WRITE_AUTHOR_TRANSLATION, 6 WRITE_AUTHOR_SHARED.';
COMMENT ON COLUMN public.idempotency_keys.author_shared_unchanged IS
    'True only for a completed no-op shared edit that retained an existing snapshot.';
COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED, 4 AUTHOR_CREATED, 5 AUTHOR_TRANSLATION_EDITED, 6 AUTHOR_TRANSLATION_RESTORED, 7 AUTHOR_TRANSLATION_ADDED, 8 AUTHOR_SHARED_EDITED, 9 AUTHOR_SHARED_RESTORED, 10 AUTHOR_RETIRED.';
