-- name: ReadPostEditorDraft :one
SELECT post.draft_global_revision_id, post.draft_global_sequence, post.published_global_revision_id,
    head.draft_revision_id, head.draft_sequence, head.published_revision_id,
    revision.title, revision.content, revision.slug, revision.seo_title,
    revision.seo_description, revision.seo_media_id, shared.attachment_id,
    ARRAY(SELECT author.author_id FROM public.post_global_revision_authors AS author
        WHERE author.revision_id = shared.id ORDER BY author.position)::uuid[] AS author_ids,
    ARRAY(SELECT tag.tag_id FROM public.post_global_revision_tags AS tag
        WHERE tag.revision_id = shared.id ORDER BY tag.position)::uuid[] AS tag_ids
FROM public.posts AS post
JOIN public.post_global_revisions AS shared ON shared.id = post.draft_global_revision_id
JOIN public.post_translations AS head ON head.post_id = post.id
JOIN public.locales AS locale ON locale.code = head.locale AND locale.enabled
JOIN public.post_translation_revisions AS revision ON revision.post_id = head.post_id
    AND revision.locale = head.locale AND revision.id = head.draft_revision_id
    AND revision.sequence = head.draft_sequence
WHERE post.id = sqlc.arg(post_id)::uuid AND head.locale = sqlc.arg(locale)::text
    AND post.deleted_at IS NULL;
