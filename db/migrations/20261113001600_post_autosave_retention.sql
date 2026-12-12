CREATE INDEX post_translation_revisions_retention_source_idx
    ON public.post_translation_revisions (post_id, locale, source_sequence, source_revision_id)
    WHERE source_revision_id IS NOT NULL;

CREATE INDEX post_changes_retention_source_idx ON public.post_changes (post_id, source_change_id)
    WHERE source_change_id IS NOT NULL;

CREATE INDEX post_publish_receipts_retention_idx ON public.post_publish_receipts (post_id, locale);
CREATE INDEX post_restore_receipts_retention_idx ON public.post_restore_receipts (post_id, locale);

CREATE FUNCTION public.prune_post_autosaves(target_post uuid, target_locale text, batch_limit integer)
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

REVOKE ALL ON FUNCTION public.prune_post_autosaves(uuid, text, integer) FROM PUBLIC;
