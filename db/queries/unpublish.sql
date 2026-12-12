-- name: UnpublishPostLocale :one
-- The command caller takes the locale fence before taking the post lock.
WITH locked_post AS MATERIALIZED (
    SELECT id
    FROM public.posts
    WHERE id = sqlc.arg(post_id)::uuid AND deleted_at IS NULL
        AND published_global_revision_id = sqlc.arg(expected_shared_revision_id)::uuid
        AND first_published_at IS NOT NULL
        AND EXISTS (SELECT 1 FROM public.locales WHERE code = sqlc.arg(locale)::text AND enabled)
    FOR UPDATE
), localized AS (
    UPDATE public.post_translations AS head
    SET published_revision_id = NULL, withdrawn_revision_id = head.published_revision_id,
        withdrawal_id = pg_catalog.uuidv7()
    FROM locked_post
    JOIN public.post_slugs AS active ON active.post_id = locked_post.id
        AND active.locale = sqlc.arg(locale)::text AND active.is_published
    JOIN public.post_translation_revisions AS revision ON revision.post_id = locked_post.id
        AND revision.locale = active.locale AND revision.slug = active.normalized_slug
        AND revision.id = sqlc.arg(expected_published_revision_id)::uuid
    WHERE head.post_id = locked_post.id AND head.locale = active.locale
        AND head.published_revision_id = revision.id
    RETURNING head.post_id, head.locale, revision.id AS unpublished_revision_id, active.normalized_slug, head.withdrawal_id
), retained AS (
    UPDATE public.post_slugs AS route
    SET is_published = false, is_retained = true
    FROM localized
    WHERE route.post_id = localized.post_id AND route.locale = localized.locale
        AND route.normalized_slug = localized.normalized_slug
    RETURNING route.post_id
), removed_search AS (
    DELETE FROM public.search_documents AS document USING localized
    WHERE document.subject_kind = 1 AND document.subject_id = localized.post_id
        AND document.locale = localized.locale
)
UPDATE public.posts AS post
SET updated_at = GREATEST(post.updated_at, statement_timestamp())
FROM localized JOIN retained USING (post_id)
WHERE post.id = localized.post_id
RETURNING localized.unpublished_revision_id, post.first_published_at, localized.withdrawal_id;

-- name: InsertPostUnpublishReceipt :exec
INSERT INTO public.post_unpublish_receipts (
    actor_id, command_id, request_hash, post_id, locale, shared_revision_id,
    locale_revision_id, first_published_at, withdrawal_id, request_id
) VALUES (
    sqlc.arg(actor_id), sqlc.arg(command_id), sqlc.arg(request_hash), sqlc.arg(post_id), sqlc.arg(locale),
    sqlc.arg(shared_revision_id), sqlc.arg(locale_revision_id), sqlc.arg(first_published_at),
    sqlc.arg(withdrawal_id), sqlc.arg(request_id)
);

-- name: ReadPostUnpublishReceipt :one
SELECT request_hash, post_id, locale, shared_revision_id, locale_revision_id, first_published_at
FROM public.post_unpublish_receipts WHERE actor_id = sqlc.arg(actor_id) AND command_id = sqlc.arg(command_id);

-- name: ReadLivePostUnpublishHeads :one
SELECT post.published_global_revision_id AS shared_id, head.published_revision_id AS locale_id
FROM public.posts AS post
JOIN public.post_translations AS head ON head.post_id = post.id
JOIN public.locales AS registry ON registry.code = head.locale AND registry.enabled
WHERE post.id = sqlc.arg(post_id)::uuid AND post.deleted_at IS NULL AND head.locale = sqlc.arg(locale)::text;
