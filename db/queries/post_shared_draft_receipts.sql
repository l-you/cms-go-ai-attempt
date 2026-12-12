-- name: InsertPostSharedReceipt :exec
INSERT INTO public.post_shared_draft_receipts (
    actor_id, command_id, request_hash, post_id, change_id, revision_id, sequence, request_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ReadPostSharedReceipt :one
SELECT request_hash, post_id, revision_id, sequence
FROM public.post_shared_draft_receipts
WHERE actor_id = $1 AND command_id = $2;
