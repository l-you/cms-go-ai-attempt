-- name: PublishPostPointers :one
WITH locked_post AS MATERIALIZED (
    SELECT id FROM public.posts
    WHERE id = sqlc.arg(post_id)::uuid AND deleted_at IS NULL
        AND draft_global_revision_id = sqlc.arg(expected_shared_revision_id)::uuid
        AND (sqlc.arg(publish_shared)::boolean OR published_global_revision_id IS NOT NULL)
    FOR UPDATE
), localized AS (
    UPDATE public.post_translations AS head
    SET published_revision_id = head.draft_revision_id, withdrawn_revision_id = NULL,
        withdrawal_id = NULL, wide_withdrawal_id = NULL
    FROM locked_post
    JOIN public.post_slugs AS route ON route.post_id = locked_post.id
        AND route.locale = sqlc.arg(locale)::text AND route.is_draft
    JOIN public.post_translation_revisions AS revision ON revision.post_id = locked_post.id
        AND revision.locale = route.locale AND revision.slug = route.normalized_slug
        AND revision.id = sqlc.arg(expected_locale_revision_id)::uuid
    WHERE head.post_id = locked_post.id AND head.locale = sqlc.arg(locale)::text
        AND head.draft_revision_id = sqlc.arg(expected_locale_revision_id)::uuid
        AND EXISTS (SELECT 1 FROM public.locales WHERE code = head.locale AND enabled)
    RETURNING head.post_id, head.locale, head.published_revision_id, route.normalized_slug
), redirected AS (
    UPDATE public.post_slugs AS route
    SET is_published = false, is_retained = false, redirect_slug = localized.normalized_slug
    FROM localized
    WHERE route.post_id = localized.post_id AND route.locale = localized.locale
        AND route.normalized_slug <> localized.normalized_slug
        AND (route.is_published OR route.is_retained OR (
            route.redirect_slug IS NOT NULL AND route.redirect_slug <> localized.normalized_slug
        ))
    RETURNING route.post_id
), activated AS (
    UPDATE public.post_slugs AS route
    SET is_published = true, is_retained = false
    FROM localized
    WHERE route.post_id = localized.post_id AND route.locale = localized.locale
        AND route.normalized_slug = localized.normalized_slug
        -- Consume the redirect writes before claiming the unique published slot.
        AND (SELECT count(*) FROM redirected) >= 0
    RETURNING route.post_id
)
UPDATE public.posts AS post
SET published_global_revision_id = CASE WHEN sqlc.arg(publish_shared)::boolean
        THEN post.draft_global_revision_id ELSE post.published_global_revision_id END,
    first_published_at = COALESCE(post.first_published_at, GREATEST(post.created_at, statement_timestamp())),
    updated_at = GREATEST(post.updated_at, statement_timestamp())
FROM localized JOIN activated USING (post_id)
WHERE post.id = localized.post_id
RETURNING post.published_global_revision_id, localized.published_revision_id, post.first_published_at;

-- name: ReadLivePostPublishHeads :one
-- The caller holds the locale fence and the owning post lock.
SELECT post.draft_global_revision_id AS shared_draft_id, head.draft_revision_id AS locale_draft_id,
    (post.published_global_revision_id IS NOT NULL)::boolean AS shared_published
FROM public.posts AS post
JOIN public.post_translations AS head ON head.post_id = post.id
JOIN public.locales AS registry ON registry.code = head.locale AND registry.enabled
WHERE post.id = sqlc.arg(post_id)::uuid AND head.locale = sqlc.arg(locale)::text AND post.deleted_at IS NULL;
