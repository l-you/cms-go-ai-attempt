-- name: InsertPostRevisionLink :exec
INSERT INTO public.translation_revision_links (
    revision_id, position, reference_count, target_post_id, external_link_id
) VALUES ($1, $2, $3, $4, $5);

-- name: ListPostRevisionLinks :many
SELECT position, target_post_id, external_link_id
FROM public.translation_revision_links
WHERE revision_id = $1
ORDER BY position;
