-- name: FindMediaDownloadBlob :one
SELECT blob.sha256_digest, blob.byte_length
FROM public.media AS medium
JOIN public.media_blobs AS blob ON blob.id=medium.blob_id
WHERE medium.id=sqlc.arg(media_id)::uuid AND medium.deleted_at IS NULL;
