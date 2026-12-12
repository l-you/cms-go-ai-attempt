-- name: ReadPostRestoreReceipt :one
SELECT request_hash, post_id, locale, shared_source_revision_id, shared_revision_id,
    locale_source_revision_id, locale_revision_id, sequence
FROM public.post_restore_receipts
WHERE actor_id = $1 AND command_id = $2;

-- name: InsertPostRestoreReceipt :exec
INSERT INTO public.post_restore_receipts (
    actor_id, command_id, request_hash, post_id, change_id, locale,
    shared_source_revision_id, shared_revision_id, locale_source_revision_id, locale_revision_id, sequence, request_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);
