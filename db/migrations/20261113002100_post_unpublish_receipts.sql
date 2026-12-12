ALTER TABLE public.post_translations
    ADD COLUMN withdrawal_id uuid,
    ADD COLUMN withdrawn_revision_id uuid,
    ADD CONSTRAINT post_translations_withdrawal_shape CHECK (
        (withdrawal_id IS NULL AND withdrawn_revision_id IS NULL)
        OR ((uuid_extract_version(withdrawal_id) = 7) IS TRUE
            AND withdrawn_revision_id IS NOT NULL AND published_revision_id IS NULL)
    ),
    ADD CONSTRAINT post_translations_withdrawn_revision_fk
        FOREIGN KEY (post_id, locale, withdrawn_revision_id)
        REFERENCES public.post_translation_revisions(post_id, locale, id);

CREATE FUNCTION public.check_post_withdrawal_head() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $withdrawal_head$
BEGIN
    IF NEW.withdrawal_id IS NOT NULL
        AND (NEW.withdrawal_id, NEW.withdrawn_revision_id) IS DISTINCT FROM (OLD.withdrawal_id, OLD.withdrawn_revision_id)
        AND (OLD.published_revision_id IS NULL OR NEW.withdrawn_revision_id IS DISTINCT FROM OLD.published_revision_id)
    THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'post_withdrawal_expected_head',
            MESSAGE = 'post withdrawal must capture the last published head';
    END IF;
    RETURN NEW;
END;
$withdrawal_head$;

CREATE TRIGGER post_translations_withdrawal_head
    BEFORE UPDATE OF withdrawal_id, withdrawn_revision_id ON public.post_translations
    FOR EACH ROW EXECUTE FUNCTION public.check_post_withdrawal_head();

CREATE TABLE public.post_unpublish_receipts (
    actor_id uuid NOT NULL REFERENCES public.cms_users(id) ON DELETE RESTRICT,
    command_id uuid NOT NULL CHECK ((uuid_extract_version(command_id) BETWEEN 1 AND 8) IS TRUE),
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    post_id uuid NOT NULL,
    locale text NOT NULL,
    shared_revision_id uuid NOT NULL,
    locale_revision_id uuid NOT NULL,
    first_published_at timestamptz NOT NULL CHECK (isfinite(first_published_at)),
    withdrawal_id uuid NOT NULL UNIQUE CHECK ((uuid_extract_version(withdrawal_id) = 7) IS TRUE),
    request_id text NOT NULL CHECK (octet_length(request_id) BETWEEN 1 AND 64 AND request_id !~ '[[:cntrl:]]'),
    PRIMARY KEY (actor_id, command_id),
    FOREIGN KEY (post_id, shared_revision_id) REFERENCES public.post_global_revisions(post_id, id) ON DELETE RESTRICT,
    FOREIGN KEY (post_id, locale, locale_revision_id)
        REFERENCES public.post_translation_revisions(post_id, locale, id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX audit_events_post_unpublish_once
    ON public.audit_events (actor_id, command_id) WHERE operation_code = 17;

ALTER TABLE public.audit_events
    DROP CONSTRAINT audit_events_command_shape,
    DROP CONSTRAINT audit_events_metadata_shape,
    ADD CONSTRAINT audit_events_command_shape CHECK (
        ((operation_code IN (4, 5, 6)) = (target_author_id IS NOT NULL))
        AND ((operation_code IN (7, 8)) = (target_tag_id IS NOT NULL))
        AND ((operation_code IN (9, 10, 11)) = (target_external_link_id IS NOT NULL))
        AND ((operation_code IN (12, 13, 14, 15, 16, 17)) = (target_post_id IS NOT NULL))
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
            ELSE false
        END
    ),
    ADD CONSTRAINT audit_events_metadata_shape CHECK (
        (operation_code IN (2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17) AND metadata = '{}'::jsonb)
        OR (operation_code IN (1, 3) AND jsonb_typeof(metadata) = 'object' AND metadata ? 'role'
            AND metadata - 'role' = '{}'::jsonb
            AND jsonb_typeof(metadata->'role') = 'number'
            AND metadata->>'role' IN ('1', '2'))
    );

CREATE FUNCTION public.check_post_unpublish_receipt() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $unpublish_receipt$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.posts AS post
        JOIN public.post_translations AS head ON head.post_id = post.id AND head.locale = NEW.locale
        JOIN public.post_translation_revisions AS previous ON previous.id = NEW.locale_revision_id
        JOIN public.post_slugs AS route ON route.post_id = post.id AND route.locale = head.locale
            AND route.is_retained AND route.normalized_slug = previous.slug
        WHERE post.id = NEW.post_id AND post.deleted_at IS NULL
            AND post.published_global_revision_id = NEW.shared_revision_id
            AND post.first_published_at = NEW.first_published_at AND head.published_revision_id IS NULL
            AND head.withdrawn_revision_id = NEW.locale_revision_id AND head.withdrawal_id = NEW.withdrawal_id
            AND NOT EXISTS (SELECT 1 FROM public.search_documents AS search
                WHERE search.subject_kind = 1 AND search.subject_id = post.id AND search.locale = head.locale)
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'post_unpublish_receipt_provenance',
            MESSAGE = 'post unpublish receipt does not match withdrawal';
    END IF;
    RETURN NULL;
END;
$unpublish_receipt$;

CREATE CONSTRAINT TRIGGER post_unpublish_receipt_provenance
    AFTER INSERT ON public.post_unpublish_receipts DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION public.check_post_unpublish_receipt();

CREATE TRIGGER post_unpublish_receipt_immutable
    BEFORE UPDATE OR DELETE OR TRUNCATE ON public.post_unpublish_receipts
    FOR EACH STATEMENT EXECUTE FUNCTION public.reject_post_snapshot_update();
CREATE FUNCTION public.record_post_unpublish_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_unpublish_audit$
BEGIN
    INSERT INTO public.audit_events (
        id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata
    ) VALUES (
        pg_catalog.uuidv7(), NEW.actor_id, 17, 29, 6, NEW.post_id, NEW.command_id, NEW.request_id, '{}'::jsonb
    );

    RETURN NULL;
END;
$post_unpublish_audit$;

CREATE TRIGGER post_unpublish_receipts_audit AFTER INSERT ON public.post_unpublish_receipts
    FOR EACH ROW EXECUTE FUNCTION public.record_post_unpublish_audit();

CREATE FUNCTION public.check_post_unpublish_audit() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog AS $post_unpublish_audit_match$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM public.post_unpublish_receipts AS receipt
        WHERE receipt.actor_id = NEW.actor_id AND receipt.command_id = NEW.command_id
            AND receipt.post_id = NEW.target_post_id AND receipt.request_id = NEW.request_id
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'audit_events_post_unpublish_receipt',
            MESSAGE = 'post restore audit does not match its receipt';
    END IF;

    RETURN NULL;
END;
$post_unpublish_audit_match$;

CREATE CONSTRAINT TRIGGER audit_events_post_unpublish_receipt
    AFTER INSERT ON public.audit_events DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.operation_code = 17) EXECUTE FUNCTION public.check_post_unpublish_audit();

CREATE INDEX post_unpublish_receipts_retention_idx ON public.post_unpublish_receipts (post_id, locale);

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
