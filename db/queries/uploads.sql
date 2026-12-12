-- name: InsertMediaUploadIntent :one
WITH moment AS (SELECT statement_timestamp() AS stamp)
INSERT INTO public.media_uploads (
    id, actor_id, command_id, request_hash, original_filename, declared_mime, byte_length, checksum_sha256,
    initial_locale, initial_alt_text, initial_description, initial_caption,
    created_at, expires_at
)
SELECT uuidv7(), sqlc.arg(actor_id)::uuid, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea,
    sqlc.arg(filename)::text, sqlc.arg(declared_mime)::text, sqlc.arg(byte_length)::bigint,
    sqlc.narg(checksum_sha256)::bytea,
    sqlc.narg(initial_locale)::text, sqlc.narg(initial_alt_text)::text,
    sqlc.narg(initial_description)::text, sqlc.narg(initial_caption)::text, stamp, stamp + interval '15 minutes'
FROM moment
ON CONFLICT (actor_id, command_id) DO NOTHING
RETURNING id, temporary_key, created_at, expires_at;

-- name: ReadMediaUploadIntent :one
SELECT id, temporary_key, created_at, expires_at, request_hash FROM public.media_uploads
WHERE actor_id = sqlc.arg(actor_id)::uuid AND command_id = sqlc.arg(command_id)::uuid;

-- name: ReadMediaUploadFinalization :one
SELECT id, verification_job_id, byte_length, declared_mime, checksum_sha256,
    (expires_at <= clock_timestamp())::boolean AS expired
FROM public.media_uploads
WHERE actor_id = sqlc.arg(actor_id)::uuid AND command_id = sqlc.arg(command_id)::uuid;

-- name: AcceptMediaUploadFinalization :one
INSERT INTO public.media_upload_finalizations (
    upload_id, actor_id, command_id, job_id, observed_length, observed_mime, observed_checksum, object_etag, object_version
) VALUES (
    sqlc.arg(upload_id)::uuid, sqlc.arg(actor_id)::uuid, sqlc.arg(command_id)::uuid, uuidv7(),
    sqlc.arg(observed_length)::bigint, sqlc.arg(observed_mime)::text, sqlc.narg(observed_checksum)::bytea,
    sqlc.arg(object_etag)::text, sqlc.narg(object_version)::text
)
RETURNING job_id;
