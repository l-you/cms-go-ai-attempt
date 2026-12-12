-- name: FindPublicPostRoute :one
SELECT post.id, revision.slug AS canonical_slug,
    (requested.redirect_slug IS NOT NULL)::boolean AS is_redirect,
    post.first_published_at, revision.title, revision.content, revision.post_kind,
    revision.seo_title, revision.seo_description, revision.seo_media_id, shared.attachment_id
FROM public.post_slugs AS requested
JOIN public.locales AS registry ON registry.code = requested.locale AND registry.enabled
JOIN public.post_slugs AS active ON active.post_id = requested.post_id
    AND active.locale = requested.locale AND active.is_published
    AND active.normalized_slug = COALESCE(requested.redirect_slug, requested.normalized_slug)
JOIN public.posts AS post ON post.id = active.post_id AND post.deleted_at IS NULL
    AND post.first_published_at IS NOT NULL
JOIN public.post_global_revisions AS shared ON shared.id = post.published_global_revision_id
JOIN public.post_translations AS head ON head.post_id = post.id AND head.locale = active.locale
JOIN public.post_translation_revisions AS revision ON revision.id = head.published_revision_id
    AND revision.post_id = head.post_id AND revision.locale = head.locale
    AND revision.slug = active.normalized_slug
WHERE requested.locale = sqlc.arg(locale)::text AND requested.normalized_slug = sqlc.arg(slug)::text
    AND (requested.is_published OR requested.redirect_slug IS NOT NULL);
