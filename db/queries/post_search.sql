-- name: LoadPostSearchSources :many
-- The caller holds the owning post lock for the whole refresh. NULL selects all published locales.
SELECT head.locale, shared.id AS shared_revision_id, revision.id AS locale_revision_id,
    revision.content AS markdown
FROM public.posts AS post
JOIN public.post_global_revisions AS shared ON shared.id = post.published_global_revision_id
JOIN public.post_translations AS head ON head.post_id = post.id
JOIN public.post_translation_revisions AS revision ON revision.id = head.published_revision_id
JOIN public.locales AS registry ON registry.code = head.locale AND registry.enabled
WHERE post.id = sqlc.arg(post_id)::uuid AND post.deleted_at IS NULL AND post.first_published_at IS NOT NULL
    AND (sqlc.narg(locale)::text IS NULL OR head.locale = sqlc.narg(locale)::text)
ORDER BY head.locale;

-- name: StorePostSearchDocument :execrows
-- The caller converts the loaded revision's Markdown to plain text while holding the post lock.
-- A changed or nonpublic source affects no rows.
INSERT INTO public.search_documents (
    subject_kind, subject_id, locale, post_id, post_global_revision_id, post_locale_revision_id,
    display_title, body_text, seo_text, search_config, subject_priority, source_updated_at
)
SELECT 1, post.id, head.locale, post.id, shared.id, revision.id,
    revision.title, sqlc.arg(body_text)::text,
    concat_ws(' ', nullif(revision.seo_title, ''), nullif(revision.seo_description, '')),
    registry.search_config, 10, greatest(shared.created_at, revision.created_at)
FROM public.posts AS post
JOIN public.post_global_revisions AS shared ON shared.id = post.published_global_revision_id
JOIN public.post_translations AS head ON head.post_id = post.id
JOIN public.post_translation_revisions AS revision ON revision.id = head.published_revision_id
JOIN public.locales AS registry ON registry.code = head.locale AND registry.enabled
WHERE post.id = sqlc.arg(post_id)::uuid AND post.deleted_at IS NULL AND post.first_published_at IS NOT NULL
    AND head.locale = sqlc.arg(locale)::text
    AND shared.id = sqlc.arg(shared_revision_id)::uuid AND revision.id = sqlc.arg(locale_revision_id)::uuid
ON CONFLICT (subject_kind, subject_id, locale) DO UPDATE SET
    post_global_revision_id = excluded.post_global_revision_id,
    post_locale_revision_id = excluded.post_locale_revision_id,
    display_title = excluded.display_title,
    body_text = excluded.body_text,
    seo_text = excluded.seo_text,
    search_config = excluded.search_config,
    source_updated_at = excluded.source_updated_at;

-- name: PrunePostSearchDocuments :execrows
-- The caller holds the owning post lock. NULL removes ineligible documents across all locales.
DELETE FROM public.search_documents AS document
WHERE document.subject_kind = 1 AND document.subject_id = sqlc.arg(post_id)::uuid
    AND (sqlc.narg(locale)::text IS NULL OR document.locale = sqlc.narg(locale)::text)
    AND NOT EXISTS (
        SELECT 1 FROM public.posts AS post
        JOIN public.post_translations AS head ON head.post_id = post.id
        JOIN public.locales AS registry ON registry.code = head.locale AND registry.enabled
        WHERE post.id = document.subject_id AND head.locale = document.locale
            AND post.deleted_at IS NULL AND post.first_published_at IS NOT NULL
            AND post.published_global_revision_id IS NOT NULL AND head.published_revision_id IS NOT NULL
    );

-- name: LockPostSearchProjection :one
SELECT id FROM public.posts WHERE id = $1 FOR UPDATE;
