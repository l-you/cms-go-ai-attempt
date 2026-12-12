CREATE TABLE public.post_restore_receipts (
    actor_id uuid NOT NULL,
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    post_id uuid NOT NULL,
    change_id uuid NOT NULL,
    locale text NULL,
    shared_source_revision_id uuid NULL,
    shared_revision_id uuid NULL,
    locale_source_revision_id uuid NULL,
    locale_revision_id uuid NULL,
    sequence bigint NOT NULL CHECK (sequence > 1),
    request_id text NOT NULL CHECK (octet_length(request_id) BETWEEN 1 AND 64 AND request_id !~ '[[:cntrl:]]'),
    PRIMARY KEY (actor_id, command_id),
    CHECK (
        (locale IS NULL AND num_nonnulls(shared_source_revision_id, shared_revision_id) = 2
            AND shared_source_revision_id <> shared_revision_id
            AND num_nonnulls(locale_source_revision_id, locale_revision_id) = 0)
        OR (locale IS NOT NULL AND num_nonnulls(locale_source_revision_id, locale_revision_id) = 2
            AND locale_source_revision_id <> locale_revision_id
            AND num_nonnulls(shared_source_revision_id, shared_revision_id) = 0)
    ),
    FOREIGN KEY (actor_id) REFERENCES public.cms_users(id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    FOREIGN KEY (post_id, change_id) REFERENCES public.post_changes(post_id, id) ON UPDATE RESTRICT ON DELETE RESTRICT,
    FOREIGN KEY (post_id, shared_source_revision_id) REFERENCES public.post_global_revisions(post_id, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT,
    FOREIGN KEY (post_id, sequence, shared_revision_id) REFERENCES public.post_global_revisions(post_id, sequence, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT,
    FOREIGN KEY (post_id, locale, locale_source_revision_id) REFERENCES public.post_translation_revisions(post_id, locale, id)
        ON UPDATE RESTRICT ON DELETE RESTRICT,
    FOREIGN KEY (post_id, locale, sequence, locale_revision_id)
        REFERENCES public.post_translation_revisions(post_id, locale, sequence, id) ON UPDATE RESTRICT ON DELETE RESTRICT
);

COMMENT ON TABLE public.post_restore_receipts IS
    'CMS-owned immutable outcomes of shared and localized post restore commands.';

CREATE UNIQUE INDEX audit_events_post_restore_once
    ON public.audit_events (actor_id, command_id) WHERE operation_code = 16;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
        AND ((operation_code IN (12, 13, 14, 15, 16)) = (target_post_id IS NOT NULL))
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
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.check_post_restore_receipt() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_restore_receipt$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_changes AS change
        JOIN public.posts AS post ON post.id = change.post_id AND post.deleted_at IS NULL
        WHERE change.id = NEW.change_id AND post.id = NEW.post_id
            AND change.actor_id = NEW.actor_id AND change.command_id = NEW.command_id
            AND change.origin = 1 AND change.save_kind = 3
            AND CASE WHEN NEW.locale IS NULL THEN EXISTS (
                SELECT 1 FROM public.post_global_revisions AS result
                JOIN public.post_global_revisions AS source ON source.id = NEW.shared_source_revision_id
                WHERE result.id = NEW.shared_revision_id AND result.id = post.draft_global_revision_id
                    AND result.change_id = change.id AND source.change_id = change.source_change_id
                    AND source.sequence < result.sequence
            ) ELSE EXISTS (
                SELECT 1 FROM public.post_translation_revisions AS result
                JOIN public.post_translation_revisions AS source ON source.id = NEW.locale_source_revision_id
                JOIN public.post_translations AS head ON head.post_id = post.id AND head.locale = NEW.locale
                WHERE result.id = NEW.locale_revision_id AND result.id = head.draft_revision_id
                    AND result.change_id = change.id AND result.source_revision_id = source.id
                    AND source.change_id = change.source_change_id
            ) END
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'post_restore_receipt_provenance',
            MESSAGE = 'post restore receipt does not match its source and new draft';
    END IF;

    RETURN NULL;
END;
$post_restore_receipt$;

CREATE CONSTRAINT TRIGGER post_restore_receipt_provenance
    AFTER INSERT ON public.post_restore_receipts DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION public.check_post_restore_receipt();

CREATE TRIGGER post_restore_receipts_immutable BEFORE UPDATE OR DELETE OR TRUNCATE ON public.post_restore_receipts
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE FUNCTION public.record_post_restore_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_restore_audit$
BEGIN
    INSERT INTO public.audit_events (
        id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata
    ) VALUES (
        pg_catalog.uuidv7(), NEW.actor_id, 16, 28, 6, NEW.post_id, NEW.command_id, NEW.request_id, '{}'::jsonb
    );

    RETURN NULL;
END;
$post_restore_audit$;

CREATE TRIGGER post_restore_receipts_audit AFTER INSERT ON public.post_restore_receipts
    FOR EACH ROW EXECUTE FUNCTION public.record_post_restore_audit();

CREATE FUNCTION public.check_post_restore_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_restore_audit_match$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_restore_receipts AS receipt
        WHERE receipt.actor_id = NEW.actor_id AND receipt.command_id = NEW.command_id
            AND receipt.post_id = NEW.target_post_id AND receipt.request_id = NEW.request_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'audit_events_post_restore_receipt',
            MESSAGE = 'post restore audit does not match its receipt';
    END IF;

    RETURN NULL;
END;
$post_restore_audit_match$;

CREATE CONSTRAINT TRIGGER audit_events_post_restore_receipt
    AFTER INSERT ON public.audit_events DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.operation_code = 16) EXECUTE FUNCTION public.check_post_restore_audit();
