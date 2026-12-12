-- name: FindAdminMediaText :one
SELECT translation.current_revision_id, translation.row_version,
    translation.alt_text, translation.description, translation.caption
FROM public.media_translations AS translation
JOIN public.media AS medium ON medium.id = translation.media_id
WHERE translation.media_id = sqlc.arg(media_id)::uuid AND translation.locale = sqlc.arg(locale)::text
    AND medium.deleted_at IS NULL;

-- name: ListMediaHistory :many
SELECT revision.id, revision.row_version, revision.created_at, change.action
FROM public.media_translation_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
WHERE revision.media_id = sqlc.arg(media_id)::uuid AND revision.locale = sqlc.arg(locale)::text
    AND (revision.row_version, revision.id) <
        (coalesce(sqlc.narg(before_version)::bigint, 9223372036854775807),
         coalesce(sqlc.narg(before_id)::uuid, 'ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid))
ORDER BY revision.row_version DESC, revision.id DESC
LIMIT sqlc.arg(page_size)::integer;

-- name: FindMediaRevision :one
SELECT revision.id, revision.row_version, revision.created_at, change.action,
    revision.alt_text, revision.description, revision.caption,
    source.id AS source_id, source.row_version AS source_version
FROM public.media_translation_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
LEFT JOIN public.media_translation_revisions AS source ON source.media_id = revision.media_id
    AND source.locale = revision.locale AND source.change_id = change.restored_from_change_id
WHERE revision.media_id = sqlc.arg(media_id)::uuid AND revision.locale = sqlc.arg(locale)::text
    AND revision.id = sqlc.arg(revision_id)::uuid;

-- name: ListAdminMedia :many
SELECT medium.id, medium.original_filename, translation.alt_text,
    blob.mime_type, blob.byte_length, blob.width, blob.height
FROM public.media AS medium
JOIN public.media_blobs AS blob ON blob.id=medium.blob_id
LEFT JOIN public.media_translations AS translation
    ON translation.media_id=medium.id AND translation.locale=sqlc.arg(locale)::text
WHERE medium.deleted_at IS NULL
    AND medium.id > coalesce(sqlc.narg(after_id)::uuid,'00000000-0000-0000-0000-000000000000'::uuid)
ORDER BY medium.id
LIMIT sqlc.arg(page_size)::integer;

-- name: FindAdminMediaFile :one
SELECT medium.id, medium.original_filename, translation.alt_text,
    blob.mime_type, blob.byte_length, blob.width, blob.height
FROM public.media AS medium
JOIN public.media_blobs AS blob ON blob.id=medium.blob_id
LEFT JOIN public.media_translations AS translation
    ON translation.media_id=medium.id AND translation.locale=sqlc.arg(locale)::text
WHERE medium.deleted_at IS NULL AND medium.id=sqlc.arg(media_id)::uuid;
