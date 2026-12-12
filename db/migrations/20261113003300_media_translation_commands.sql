CREATE TABLE public.media_translation_command_receipts (
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    media_id uuid NOT NULL REFERENCES public.media(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    locale text NOT NULL REFERENCES public.locales(code) ON DELETE RESTRICT ON UPDATE RESTRICT,
    expected_version bigint NOT NULL,
    action smallint NOT NULL,
    alt_text text CHECK (public.media_alt_text_valid(alt_text)),
    description text CHECK (octet_length(description) <= 16384),
    caption text CHECK (octet_length(caption) <= 4096),
    source_revision_id uuid,
    request_id text NOT NULL CHECK (octet_length(request_id) BETWEEN 1 AND 64 AND request_id !~ '[[:cntrl:]]'),
    result_version bigint,
    result_revision_id uuid,
    unchanged boolean,
    PRIMARY KEY (actor_id, command_id),
    CONSTRAINT media_translation_command_input CHECK (
        (action = 1 AND expected_version = 0 AND alt_text IS NOT NULL AND source_revision_id IS NULL)
        OR (action = 2 AND expected_version > 0 AND alt_text IS NOT NULL AND source_revision_id IS NULL)
        OR (action = 3 AND expected_version > 0 AND source_revision_id IS NOT NULL
            AND num_nonnulls(alt_text, description, caption) = 0)
    ),
    CONSTRAINT media_translation_command_result_shape CHECK (
        num_nonnulls(result_version, result_revision_id, unchanged) IN (0, 3)
        AND (unchanged IS NULL OR (unchanged AND action = 2 AND result_version = expected_version)
            OR (NOT unchanged AND result_version > expected_version AND result_version - expected_version = 1))
    ),
    FOREIGN KEY (media_id, locale, result_version, result_revision_id)
        REFERENCES public.media_translation_revisions(media_id, locale, row_version, id)
        ON DELETE RESTRICT ON UPDATE RESTRICT
);

COMMENT ON TABLE public.media_translation_command_receipts IS
    'Accepted editorial media text commands, exact request identity and immutable original result.';
COMMENT ON COLUMN public.media_translation_command_receipts.action IS '1 ADD_LOCALE, 2 EDIT, 3 RESTORE.';

-- The prior audit shape rejects operation 20, so the partial index starts empty.
CREATE UNIQUE INDEX audit_events_media_translation_once
    ON public.audit_events (actor_id, command_id) WHERE operation_code = 20;

ALTER TABLE public.audit_events
    ADD COLUMN target_media_id uuid REFERENCES public.media(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
        AND ((operation_code IN (12, 13, 14, 15, 16, 17, 18, 19)) = (target_post_id IS NOT NULL))
        AND ((operation_code = 20) = (target_media_id IS NOT NULL))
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
            WHEN 12 THEN action_code = 24 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 13 THEN action_code = 25 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 14 THEN action_code = 26 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 15 THEN action_code = 27 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 16 THEN action_code = 28 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 17 THEN action_code = 29 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 18 THEN action_code = 30 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 19 THEN action_code = 31 AND target_type = 6 AND target_id IS NULL AND target_user_id IS NULL
            WHEN 20 THEN action_code IN (32, 33, 34) AND target_type = 7
                AND target_id IS NULL AND target_user_id IS NULL
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );


ALTER TABLE public.metadata_changes
    DROP CONSTRAINT metadata_changes_command_scope,
    ADD CONSTRAINT metadata_changes_command_scope CHECK (
        command_scope = 1
        OR (command_scope = 2 AND subject_kind = 1 AND action IN (2, 3, 4) AND origin = 1)
        OR (command_scope = 3 AND subject_kind = 2 AND action IN (2, 3, 4) AND origin = 1)
        OR (command_scope = 4 AND subject_kind = 4 AND action IN (1, 2, 3) AND origin = 1)
    );

COMMENT ON COLUMN public.metadata_changes.command_scope IS
    'Closed numeric scope: 1 ORIGINAL, 2 WRITE_AUTHOR_SHARED, 3 WRITE_TAG, 4 WRITE_MEDIA_TRANSLATION.';

CREATE FUNCTION public.apply_media_translation_command() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog AS $media_command$
DECLARE
    head public.media_translations%ROWTYPE;
    source public.media_translation_revisions%ROWTYPE;
    next_alt text := NEW.alt_text;
    next_description text := NEW.description;
    next_caption text := NEW.caption;
    next_version bigint;
    next_revision uuid;
    change uuid;
    is_unchanged boolean;
BEGIN
    PERFORM 1 FROM public.cms_users WHERE id = NEW.actor_id AND active AND user_role IN (1, 2) FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_translation_command_actor',
            MESSAGE = 'media text command requires an active editorial actor';
    END IF;

    -- The live parent serializes new locale creation as well as edits.
    PERFORM 1 FROM public.media WHERE id = NEW.media_id AND deleted_at IS NULL FOR NO KEY UPDATE;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_translation_command_live_media',
            MESSAGE = 'media text command requires live media';
    END IF;

    PERFORM 1 FROM public.locales WHERE code = NEW.locale AND enabled FOR SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_translation_command_enabled_locale',
            MESSAGE = 'media text command requires an enabled locale';
    END IF;

    SELECT * INTO head FROM public.media_translations WHERE media_id = NEW.media_id AND locale = NEW.locale;
    IF coalesce(head.row_version, 0) <> NEW.expected_version THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_translation_command_version',
            MESSAGE = 'media text version is stale';
    END IF;

    IF NEW.action = 3 THEN
        SELECT * INTO source FROM public.media_translation_revisions
        WHERE id = NEW.source_revision_id AND media_id = NEW.media_id AND locale = NEW.locale;
        IF NOT FOUND THEN
            RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_translation_command_source',
                MESSAGE = 'media text restore source must belong to the same media and locale';
        END IF;
        next_alt := source.alt_text;
        next_description := source.description;
        next_caption := source.caption;
    END IF;

    is_unchanged := NEW.action = 2 AND (head.alt_text, head.description, head.caption)
        IS NOT DISTINCT FROM (next_alt, next_description, next_caption);
    IF is_unchanged THEN
        next_version := head.row_version;
        next_revision := head.current_revision_id;
    ELSE
        next_version := NEW.expected_version + 1;
        next_revision := pg_catalog.uuidv7();
        change := pg_catalog.uuidv7();
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id,
            restored_from_change_id, command_scope)
        VALUES (change, NEW.actor_id, 4, NEW.action, 1, NEW.command_id, source.change_id, 4);

        IF NEW.action = 1 THEN
            INSERT INTO public.media_translations (media_id, locale, alt_text, description, caption, origin,
                row_version, current_revision_id)
            VALUES (NEW.media_id, NEW.locale, next_alt, next_description, next_caption, 1, next_version, next_revision);
        ELSE
            UPDATE public.media_translations
            SET alt_text = next_alt, description = next_description, caption = next_caption, origin = 1,
                row_version = next_version, current_revision_id = next_revision
            WHERE media_id = NEW.media_id AND locale = NEW.locale;
        END IF;

        INSERT INTO public.media_translation_revisions (id, media_id, locale, row_version, change_id,
            alt_text, description, caption)
        VALUES (next_revision, NEW.media_id, NEW.locale, next_version, change, next_alt, next_description, next_caption);

        INSERT INTO public.audit_events (id, actor_id, operation_code, action_code, target_type,
            target_media_id, command_id, request_id, metadata)
        VALUES (pg_catalog.uuidv7(), NEW.actor_id, 20, 31 + NEW.action, 7, NEW.media_id,
            NEW.command_id, NEW.request_id, '{}'::jsonb);
    END IF;

    UPDATE public.media_translation_command_receipts
    SET result_version = next_version, result_revision_id = next_revision, unchanged = is_unchanged
    WHERE actor_id = NEW.actor_id AND command_id = NEW.command_id;
    RETURN NULL;
END;
$media_command$;
REVOKE ALL ON FUNCTION public.apply_media_translation_command() FROM PUBLIC;

CREATE TRIGGER media_translation_command_apply AFTER INSERT ON public.media_translation_command_receipts
    FOR EACH ROW EXECUTE FUNCTION public.apply_media_translation_command();

CREATE FUNCTION public.check_media_translation_command_completion() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $media_command_complete$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.media_translation_command_receipts AS receipt
        WHERE receipt.actor_id = NEW.actor_id AND receipt.command_id = NEW.command_id
            AND receipt.result_revision_id IS NOT NULL
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'media_translation_command_complete',
            MESSAGE = 'media text command did not complete';
    END IF;
    RETURN NULL;
END;
$media_command_complete$;

CREATE CONSTRAINT TRIGGER media_translation_command_complete AFTER INSERT ON public.media_translation_command_receipts
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.check_media_translation_command_completion();

CREATE TRIGGER media_translation_command_immutable BEFORE UPDATE ON public.media_translation_command_receipts
    FOR EACH ROW WHEN (OLD.result_revision_id IS NOT NULL) EXECUTE FUNCTION public.reject_metadata_history_mutation();

CREATE TRIGGER media_translation_command_permanent BEFORE DELETE OR TRUNCATE ON public.media_translation_command_receipts
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_metadata_history_mutation();

CREATE FUNCTION public.check_media_translation_command_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $media_command_audit$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.media_translation_command_receipts AS receipt
        WHERE receipt.actor_id = NEW.actor_id AND receipt.command_id = NEW.command_id
            AND receipt.media_id = NEW.target_media_id AND receipt.request_id = NEW.request_id
            AND receipt.unchanged = false AND NEW.action_code = 31 + receipt.action
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'audit_events_media_translation_receipt',
            MESSAGE = 'media translation audit does not match an applied receipt';
    END IF;
    RETURN NULL;
END;
$media_command_audit$;

CREATE CONSTRAINT TRIGGER audit_events_media_translation_receipt
    AFTER INSERT ON public.audit_events DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.operation_code = 20) EXECUTE FUNCTION public.check_media_translation_command_audit();

COMMENT ON COLUMN public.audit_events.target_media_id IS
    'Media target for operation 20: actions 32 ADD_LOCALE, 33 EDIT, 34 RESTORE.';
