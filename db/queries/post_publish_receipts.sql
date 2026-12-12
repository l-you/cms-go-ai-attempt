-- name: ReadPostPublishReceipt :one
SELECT request_hash, post_id, locale, shared_revision_id, locale_revision_id, first_published_at
FROM public.post_publish_receipts
WHERE actor_id = $1 AND command_id = $2;

-- name: InsertPostPublishReceipt :exec
INSERT INTO public.post_publish_receipts (
    actor_id, command_id, request_hash, post_id, locale, publish_mode, expected_shared_revision_id,
    shared_revision_id, locale_revision_id, first_published_at, request_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);
