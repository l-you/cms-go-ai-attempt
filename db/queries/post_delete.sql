-- name: ReadPostDeletionHeads :many
SELECT post.draft_global_revision_id AS shared_draft_revision_id,
    post.published_global_revision_id AS shared_published_revision_id,
    head.locale, head.draft_revision_id, head.published_revision_id
FROM public.posts AS post
JOIN public.post_translations AS head ON head.post_id = post.id
WHERE post.id = sqlc.arg(post_id)::uuid AND post.deleted_at IS NULL
ORDER BY head.locale COLLATE "C";

-- name: InsertPostDeleteReceipt :one
INSERT INTO public.post_delete_receipts (actor_id, command_id, post_id, request_hash, deleted_at, request_id)
SELECT sqlc.arg(actor_id), sqlc.arg(command_id), id, sqlc.arg(request_hash),
    greatest(updated_at, statement_timestamp()), sqlc.arg(request_id)
FROM public.posts WHERE id = sqlc.arg(post_id)::uuid AND deleted_at IS NULL
RETURNING deleted_at;

-- name: ReadPostDeleteReceipt :one
SELECT post_id, request_hash, deleted_at FROM public.post_delete_receipts
WHERE actor_id = sqlc.arg(actor_id) AND command_id = sqlc.arg(command_id);
