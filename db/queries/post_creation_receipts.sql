-- name: InsertPostCreationReceipt :exec
INSERT INTO public.post_creation_receipts (
    actor_id, command_id, request_hash, post_id, locale, change_id, global_revision_id, revision_id, request_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: ReadPostCreationReceipt :one
SELECT request_hash, post_id, locale, global_revision_id, revision_id
FROM public.post_creation_receipts
WHERE actor_id = $1 AND command_id = $2;
