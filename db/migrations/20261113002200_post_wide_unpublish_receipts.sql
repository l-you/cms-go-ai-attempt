CREATE TABLE public.post_wide_unpublish_receipts (
    post_id uuid NOT NULL,
    withdrawal_id uuid NOT NULL CHECK ((uuid_extract_version(withdrawal_id) = 7) IS TRUE),
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    shared_revision_id uuid NOT NULL,
    first_published_at timestamptz NOT NULL CHECK (isfinite(first_published_at)),
    locale_count smallint NOT NULL CHECK (locale_count BETWEEN 1 AND 8),
    request_id text NOT NULL CHECK (octet_length(request_id) BETWEEN 1 AND 64 AND request_id !~ '[[:cntrl:]]'),
    PRIMARY KEY (post_id, withdrawal_id),
    UNIQUE (actor_id, command_id),
    FOREIGN KEY (post_id, shared_revision_id)
        REFERENCES public.post_global_revisions(post_id, id) ON DELETE RESTRICT ON UPDATE RESTRICT
);

COMMENT ON TABLE public.post_wide_unpublish_receipts IS 'Immutable accepted whole-post withdrawal commands.';

CREATE TABLE public.post_wide_unpublish_receipt_locales (
    post_id uuid NOT NULL,
    withdrawal_id uuid NOT NULL,
    locale text NOT NULL,
    locale_revision_id uuid NOT NULL,
    PRIMARY KEY (post_id, withdrawal_id, locale),
    FOREIGN KEY (post_id, withdrawal_id)
        REFERENCES public.post_wide_unpublish_receipts(post_id, withdrawal_id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    FOREIGN KEY (post_id, locale, locale_revision_id)
        REFERENCES public.post_translation_revisions(post_id, locale, id) ON DELETE RESTRICT ON UPDATE RESTRICT
);

COMMENT ON TABLE public.post_wide_unpublish_receipt_locales IS 'Exact locale heads withdrawn by each accepted command.';

CREATE INDEX post_wide_unpublish_revisions_idx
    ON public.post_wide_unpublish_receipts (post_id, shared_revision_id);
CREATE INDEX post_wide_unpublish_locale_revisions_idx
    ON public.post_wide_unpublish_receipt_locales (post_id, locale, locale_revision_id);

ALTER TABLE public.post_translations
    ADD COLUMN wide_withdrawal_id uuid,
    ADD CONSTRAINT post_translations_wide_withdrawal_shape CHECK (
        wide_withdrawal_id IS NULL OR wide_withdrawal_id IS NOT DISTINCT FROM withdrawal_id
    ),
    ADD CONSTRAINT post_translations_wide_withdrawal_receipt
        FOREIGN KEY (post_id, wide_withdrawal_id)
        REFERENCES public.post_wide_unpublish_receipts(post_id, withdrawal_id)
        ON DELETE RESTRICT ON UPDATE RESTRICT DEFERRABLE INITIALLY DEFERRED;

CREATE FUNCTION public.check_post_wide_unpublish_receipt() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $wide_unpublish_receipt$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_wide_unpublish_receipts AS receipt
        JOIN public.posts AS post ON post.id = receipt.post_id
        WHERE receipt.post_id = NEW.post_id AND receipt.withdrawal_id = NEW.withdrawal_id
            AND post.deleted_at IS NULL AND post.first_published_at = receipt.first_published_at
            AND post.published_global_revision_id = receipt.shared_revision_id
            AND receipt.locale_count = (
                SELECT count(*) FROM public.post_translations AS head
                WHERE head.post_id = post.id AND head.wide_withdrawal_id = receipt.withdrawal_id
            )
            AND receipt.locale_count = (
                SELECT count(*) FROM public.post_wide_unpublish_receipt_locales AS item
                WHERE item.post_id = post.id AND item.withdrawal_id = receipt.withdrawal_id
            )
            AND NOT EXISTS (
                SELECT 1 FROM public.post_wide_unpublish_receipt_locales AS item
                JOIN public.post_translation_revisions AS revision ON revision.id = item.locale_revision_id
                WHERE item.post_id = post.id AND item.withdrawal_id = receipt.withdrawal_id
                    AND NOT EXISTS (
                        SELECT 1 FROM public.post_translations AS head
                        JOIN public.post_slugs AS route ON route.post_id = head.post_id AND route.locale = head.locale
                        WHERE head.post_id = item.post_id AND head.locale = item.locale
                            AND head.wide_withdrawal_id = item.withdrawal_id
                            AND head.withdrawn_revision_id = item.locale_revision_id
                            AND route.is_retained AND route.normalized_slug = revision.slug
                    )
            )
            AND NOT EXISTS (SELECT 1 FROM public.post_translations AS head
                WHERE head.post_id = post.id AND head.published_revision_id IS NOT NULL)
            AND NOT EXISTS (SELECT 1 FROM public.post_slugs AS route WHERE route.post_id = post.id AND route.is_published)
            AND NOT EXISTS (SELECT 1 FROM public.search_documents AS search
                WHERE search.subject_kind = 1 AND search.subject_id = post.id)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'post_wide_unpublish_receipt_provenance',
            MESSAGE = 'whole-post receipt does not match the complete withdrawal';
    END IF;

    RETURN NULL;
END;
$wide_unpublish_receipt$;

CREATE CONSTRAINT TRIGGER post_wide_unpublish_receipt_provenance
    AFTER INSERT ON public.post_wide_unpublish_receipts DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION public.check_post_wide_unpublish_receipt();
CREATE CONSTRAINT TRIGGER post_wide_unpublish_receipt_locale_provenance
    AFTER INSERT ON public.post_wide_unpublish_receipt_locales DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION public.check_post_wide_unpublish_receipt();

CREATE TRIGGER post_wide_unpublish_receipt_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.post_wide_unpublish_receipts
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();
CREATE TRIGGER post_wide_unpublish_receipt_locale_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.post_wide_unpublish_receipt_locales
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();

CREATE UNIQUE INDEX audit_events_post_wide_unpublish_once
    ON public.audit_events (actor_id, command_id) WHERE operation_code = 18;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
        AND ((operation_code IN (12, 13, 14, 15, 16, 17, 18)) = (target_post_id IS NOT NULL))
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
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.record_post_wide_unpublish_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_wide_unpublish_audit$
BEGIN
    INSERT INTO public.audit_events (
        id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata
    ) VALUES (
        pg_catalog.uuidv7(), NEW.actor_id, 18, 30, 6, NEW.post_id, NEW.command_id, NEW.request_id, '{}'::jsonb
    );

    RETURN NULL;
END;
$post_wide_unpublish_audit$;

CREATE TRIGGER post_wide_unpublish_receipts_audit AFTER INSERT ON public.post_wide_unpublish_receipts
    FOR EACH ROW EXECUTE FUNCTION public.record_post_wide_unpublish_audit();

CREATE FUNCTION public.check_post_wide_unpublish_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_wide_unpublish_audit_match$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_wide_unpublish_receipts AS receipt
        WHERE receipt.actor_id = NEW.actor_id AND receipt.command_id = NEW.command_id
            AND receipt.post_id = NEW.target_post_id AND receipt.request_id = NEW.request_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'audit_events_post_wide_unpublish_receipt',
            MESSAGE = 'whole-post withdrawal audit does not match its receipt';
    END IF;

    RETURN NULL;
END;
$post_wide_unpublish_audit_match$;

CREATE CONSTRAINT TRIGGER audit_events_post_wide_unpublish_receipt
    AFTER INSERT ON public.audit_events DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.operation_code = 18) EXECUTE FUNCTION public.check_post_wide_unpublish_audit();

CREATE OR REPLACE FUNCTION public.prune_post_autosaves(target_post uuid, target_locale text, batch_limit integer)
RETURNS integer LANGUAGE plpgsql SECURITY INVOKER SET search_path = pg_catalog AS $post_retention$
DECLARE
    removed integer;
BEGIN
    IF target_post IS NULL OR batch_limit IS NULL OR batch_limit NOT BETWEEN 1 AND 100 THEN
        RAISE EXCEPTION USING ERRCODE = '22023', MESSAGE = 'invalid post retention scope or batch limit';
    END IF;

    -- A separate statement after this lock observes heads committed by the previous writer.
    PERFORM id FROM public.posts WHERE id = target_post FOR UPDATE;
    IF NOT FOUND THEN
        RETURN 0;
    END IF;

    IF target_locale IS NULL THEN
        WITH candidates AS MATERIALIZED (
            SELECT revision.id
            FROM public.post_global_revisions AS revision
            JOIN public.posts AS post ON post.id = revision.post_id
            JOIN public.post_changes AS change ON change.post_id = revision.post_id AND change.id = revision.change_id
            WHERE post.id = target_post AND change.save_kind = 1
                AND revision.sequence < (
                    SELECT recent.sequence FROM public.post_global_revisions AS recent
                    WHERE recent.post_id = target_post ORDER BY recent.sequence DESC OFFSET 49 LIMIT 1
                )
                AND revision.id IS DISTINCT FROM post.draft_global_revision_id
                AND revision.id IS DISTINCT FROM post.published_global_revision_id
                AND NOT EXISTS (SELECT 1 FROM public.post_wide_unpublish_receipts AS receipt
                    WHERE receipt.post_id = post.id AND receipt.shared_revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.post_unpublish_receipts AS receipt
                    WHERE receipt.post_id = post.id AND receipt.shared_revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.post_publish_receipts AS receipt
                    WHERE receipt.post_id = post.id
                        AND revision.id IN (receipt.shared_revision_id, receipt.expected_shared_revision_id))
                AND NOT EXISTS (SELECT 1 FROM public.post_restore_receipts AS receipt
                    WHERE receipt.post_id = post.id AND receipt.locale IS NULL
                        AND revision.id IN (receipt.shared_source_revision_id, receipt.shared_revision_id))
                AND NOT EXISTS (SELECT 1 FROM public.post_changes AS derived
                    WHERE derived.post_id = post.id AND derived.source_change_id = revision.change_id)
                AND NOT EXISTS (SELECT 1 FROM public.post_creation_receipts AS receipt
                    WHERE receipt.post_id = post.id AND receipt.global_revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.post_shared_draft_receipts AS receipt
                    WHERE receipt.post_id = post.id AND receipt.revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.search_documents AS search
                    WHERE search.post_id = post.id AND search.post_global_revision_id = revision.id)
            ORDER BY revision.sequence LIMIT batch_limit
        )
        DELETE FROM public.post_global_revisions AS revision
        USING candidates WHERE revision.id = candidates.id;
    ELSE
        WITH candidates AS MATERIALIZED (
            SELECT revision.id
            FROM public.post_translation_revisions AS revision
            JOIN public.post_translations AS head ON head.post_id = revision.post_id AND head.locale = revision.locale
            JOIN public.post_changes AS change ON change.post_id = revision.post_id AND change.id = revision.change_id
            WHERE head.post_id = target_post AND head.locale = target_locale AND change.save_kind = 1
                AND revision.sequence < (
                    SELECT recent.sequence FROM public.post_translation_revisions AS recent
                    WHERE recent.post_id = target_post AND recent.locale = target_locale
                    ORDER BY recent.sequence DESC OFFSET 49 LIMIT 1
                )
                AND revision.id <> head.draft_revision_id
                AND revision.id IS DISTINCT FROM head.published_revision_id
                AND revision.id IS DISTINCT FROM head.withdrawn_revision_id
                AND NOT EXISTS (SELECT 1 FROM public.post_wide_unpublish_receipt_locales AS item
                    WHERE item.post_id = head.post_id AND item.locale = head.locale AND item.locale_revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.post_unpublish_receipts AS receipt
                    WHERE receipt.post_id = head.post_id AND receipt.locale = head.locale
                        AND receipt.locale_revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.post_translation_revisions AS derived
                    WHERE derived.post_id = head.post_id AND derived.locale = head.locale
                        AND derived.source_sequence = revision.sequence AND derived.source_revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.post_publish_receipts AS receipt
                    WHERE receipt.post_id = head.post_id AND receipt.locale = head.locale
                        AND receipt.locale_revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.post_restore_receipts AS receipt
                    WHERE receipt.post_id = head.post_id AND receipt.locale = head.locale
                        AND revision.id IN (receipt.locale_source_revision_id, receipt.locale_revision_id))
                AND NOT EXISTS (SELECT 1 FROM public.post_creation_receipts AS receipt
                    WHERE receipt.post_id = head.post_id AND receipt.locale = head.locale
                        AND receipt.revision_id = revision.id)
                AND NOT EXISTS (SELECT 1 FROM public.search_documents AS search
                    WHERE search.post_id = head.post_id AND search.locale = head.locale
                        AND search.post_locale_revision_id = revision.id)
            ORDER BY revision.sequence LIMIT batch_limit
        )
        DELETE FROM public.post_translation_revisions AS revision
        USING candidates WHERE revision.id = candidates.id;
    END IF;

    GET DIAGNOSTICS removed = ROW_COUNT;
    RETURN removed;
END;
$post_retention$;
