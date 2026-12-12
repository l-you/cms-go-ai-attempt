-- name: FindPublicMedia :one
SELECT medium.id, blob.mime_type, blob.byte_length, blob.width, blob.height,
    localized.alt_text, localized.description, localized.caption
FROM public.media AS medium
JOIN public.media_translations AS localized ON localized.media_id = medium.id
JOIN public.locales AS registry ON registry.code = localized.locale
JOIN public.media_blobs AS blob ON blob.id = medium.blob_id
WHERE medium.id = sqlc.arg(media_id)::uuid AND localized.locale = sqlc.arg(locale)::text
    AND medium.deleted_at IS NULL AND registry.enabled;
