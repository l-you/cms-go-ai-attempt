ALTER TABLE public.idempotency_keys
    ADD COLUMN author_translation_unchanged boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT idempotency_author_translation_unchanged_shape
        CHECK (NOT author_translation_unchanged OR (operation_code = 5 AND command_state = 2));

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

COMMENT ON COLUMN public.idempotency_keys.author_translation_unchanged IS
    'True only for a completed no-op locale edit that retained an existing snapshot.';
