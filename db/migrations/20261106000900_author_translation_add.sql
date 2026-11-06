ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5)) = (target_author_id IS NOT NULL))
        AND CASE operation_code
            WHEN 1 THEN action_code = 1 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NULL
            WHEN 2 THEN action_code = 2 AND target_type = 1 AND target_id IS NOT NULL AND target_user_id IS NOT NULL
            WHEN 3 THEN action_code = 3 AND target_type = 2 AND target_id IS NULL AND target_user_id IS NOT NULL
            WHEN 4 THEN action_code = 4 AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 5 THEN action_code IN (5, 6, 7) AND target_type = 3 AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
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
        AND change.subject_kind = 1 AND change.action IN (2, 3) AND change.origin = 1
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

COMMENT ON COLUMN public.audit_events.action_code IS
    'Closed numeric action: 1 PROVISION_ACCEPTED, 2 USER_DISABLED, 3 USER_ROLE_CHANGED, 4 AUTHOR_CREATED, 5 AUTHOR_TRANSLATION_EDITED, 6 AUTHOR_TRANSLATION_RESTORED, 7 AUTHOR_TRANSLATION_ADDED.';
COMMENT ON COLUMN public.idempotency_keys.result_author_locale_revision_id IS
    'Immutable localized snapshot returned on author creation or locale add, edit or restore replay.';
