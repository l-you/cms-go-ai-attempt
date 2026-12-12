-- name: InsertMediaDeleteReceipt :execrows
INSERT INTO public.media_delete_receipts (actor_id, command_id, media_id, request_id)
VALUES (sqlc.arg(actor_id), sqlc.arg(command_id), sqlc.arg(media_id), sqlc.arg(request_id))
ON CONFLICT (actor_id, command_id) DO NOTHING;

-- name: ReadMediaDeleteReceipt :one
SELECT media_id, deleted_at, request_id FROM public.media_delete_receipts
WHERE actor_id=sqlc.arg(actor_id) AND command_id=sqlc.arg(command_id) AND deleted_at IS NOT NULL;
