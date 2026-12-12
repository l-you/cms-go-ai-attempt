-- name: InsertPostDraftReceipt :exec
INSERT INTO public.post_draft_receipts (
    actor_id, command_id, request_hash, post_id, locale, change_id, revision_id, sequence, request_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: ReadPostDraftReceipt :one
SELECT request_hash, post_id, locale, revision_id, sequence
FROM public.post_draft_receipts
WHERE actor_id = $1 AND command_id = $2;
