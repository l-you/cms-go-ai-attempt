-- name: ListPostIndex :many
SELECT post.id, post.updated_at, revision.title, revision.slug, revision.post_kind,
    (head.published_revision_id IS NOT NULL AND post.published_global_revision_id IS NOT NULL)::boolean AS published
FROM public.posts AS post
JOIN public.post_translations AS head ON head.post_id = post.id
JOIN public.locales AS registry ON registry.code = head.locale AND registry.enabled
JOIN public.post_translation_revisions AS revision ON revision.post_id = head.post_id
    AND revision.locale = head.locale AND revision.id = head.draft_revision_id
    AND revision.sequence = head.draft_sequence
WHERE head.locale = sqlc.arg(locale)::text AND post.deleted_at IS NULL
    AND (post.updated_at, post.id) < (
        COALESCE(sqlc.narg(before_updated_at)::timestamptz, 'infinity'::timestamptz),
        COALESCE(sqlc.narg(before_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
    )
    AND (sqlc.arg(search)::text = ''
        OR strpos(lower(revision.title), lower(sqlc.arg(search)::text)) > 0
        OR strpos(lower(revision.content), lower(sqlc.arg(search)::text)) > 0)
    AND (sqlc.narg(kind)::smallint IS NULL OR revision.post_kind = sqlc.narg(kind)::smallint)
    AND (sqlc.narg(published)::boolean IS NULL OR sqlc.narg(published)::boolean =
        (head.published_revision_id IS NOT NULL AND post.published_global_revision_id IS NOT NULL))
    AND (sqlc.narg(author_id)::uuid IS NULL OR EXISTS (
        SELECT 1 FROM public.post_global_revision_authors AS author
        WHERE author.revision_id = post.draft_global_revision_id AND author.author_id = sqlc.narg(author_id)::uuid
    ))
    AND (sqlc.narg(tag_id)::uuid IS NULL OR EXISTS (
        SELECT 1 FROM public.post_global_revision_tags AS tag
        WHERE tag.revision_id = post.draft_global_revision_id AND tag.tag_id = sqlc.narg(tag_id)::uuid
    ))
ORDER BY post.updated_at DESC, post.id DESC
LIMIT sqlc.arg(page_size)::integer;
