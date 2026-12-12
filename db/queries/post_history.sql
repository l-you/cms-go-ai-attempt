-- name: ListPostLocaleHistory :many
SELECT revision.id AS revision_id, revision.sequence, revision.created_at,
    change.origin, change.save_kind, revision.source_revision_id AS source_id,
    revision.id = head.draft_revision_id AS is_current_draft,
    (revision.id IS NOT DISTINCT FROM head.published_revision_id) AS is_current_published
FROM public.post_translations AS head
JOIN public.post_translation_revisions AS revision ON revision.post_id = head.post_id AND revision.locale = head.locale
JOIN public.post_changes AS change ON change.post_id = revision.post_id AND change.id = revision.change_id
WHERE head.post_id = sqlc.arg(post_id)::uuid AND head.locale = sqlc.arg(locale)::text
    AND (sqlc.narg(before_sequence)::bigint IS NULL OR revision.sequence < sqlc.narg(before_sequence)::bigint)
ORDER BY revision.sequence DESC
LIMIT sqlc.arg(fetch_limit)::integer;

-- name: ListPostSharedHistory :many
SELECT revision.id AS revision_id, revision.sequence, revision.created_at,
    change.origin, change.save_kind, change.source_change_id AS source_id,
    (revision.id IS NOT DISTINCT FROM post.draft_global_revision_id) AS is_current_draft,
    (revision.id IS NOT DISTINCT FROM post.published_global_revision_id) AS is_current_published
FROM public.posts AS post
JOIN public.post_global_revisions AS revision ON revision.post_id = post.id
JOIN public.post_changes AS change ON change.post_id = revision.post_id AND change.id = revision.change_id
WHERE post.id = sqlc.arg(post_id)::uuid
    AND (sqlc.narg(before_sequence)::bigint IS NULL OR revision.sequence < sqlc.narg(before_sequence)::bigint)
ORDER BY revision.sequence DESC
LIMIT sqlc.arg(fetch_limit)::integer;

-- name: ReadPostLocaleHistorySnapshot :one
SELECT revision.id AS revision_id, revision.sequence, revision.title, revision.content AS markdown,
    revision.slug, revision.seo_title, revision.seo_description, revision.seo_media_id, revision.source_revision_id
FROM public.post_translation_revisions AS revision
WHERE revision.post_id = sqlc.arg(post_id)::uuid AND revision.locale = sqlc.arg(locale)::text
    AND revision.id = sqlc.arg(revision_id)::uuid;

-- name: ReadPostSharedHistorySnapshot :one
SELECT revision.id AS revision_id, revision.sequence, revision.attachment_id,
    ARRAY(SELECT member.author_id FROM public.post_global_revision_authors AS member
        WHERE member.revision_id = revision.id ORDER BY member.position)::uuid[] AS author_ids,
    ARRAY(SELECT member.tag_id FROM public.post_global_revision_tags AS member
        WHERE member.revision_id = revision.id ORDER BY member.position)::uuid[] AS tag_ids
FROM public.post_global_revisions AS revision
WHERE revision.post_id = sqlc.arg(post_id)::uuid AND revision.id = sqlc.arg(revision_id)::uuid;
