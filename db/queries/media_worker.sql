-- name: CompleteMediaVerification :one
SELECT public.complete_media_verification(
    sqlc.arg(job_id)::uuid, sqlc.arg(lease_owner)::uuid, sqlc.arg(attempt_number)::integer,
    sqlc.arg(digest)::bytea, sqlc.arg(width)::integer, sqlc.arg(height)::integer
)::uuid AS media_id;

-- name: ClaimMediaVerificationJob :one
SELECT id::uuid AS id, job_kind::smallint AS job_kind, attempt_count::integer AS attempt_count,
    lease_owner::uuid AS lease_owner, updated_at::timestamptz AS updated_at, lease_expires_at::timestamptz AS lease_expires_at
FROM public.claim_media_verification_job(sqlc.arg(lease_milliseconds)::integer)
    AS lease(id, job_kind, attempt_count, lease_owner, updated_at, lease_expires_at);

-- name: RenewMediaVerificationJob :one
SELECT id::uuid AS id, job_kind::smallint AS job_kind, attempt_count::integer AS attempt_count,
    lease_owner::uuid AS lease_owner, updated_at::timestamptz AS updated_at, lease_expires_at::timestamptz AS lease_expires_at
FROM public.renew_media_verification_job(
    sqlc.arg(job_id)::uuid, sqlc.arg(lease_owner)::uuid, sqlc.arg(attempt_number)::integer,
    sqlc.arg(lease_milliseconds)::integer
) AS lease(id, job_kind, attempt_count, lease_owner, updated_at, lease_expires_at);

-- name: ReadMediaVerificationWork :one
SELECT upload_id::uuid AS upload_id, observed_length::bigint AS observed_length,
    observed_mime::text AS observed_mime, observed_checksum::bytea AS observed_checksum,
    object_etag::text AS object_etag, coalesce(object_version, '')::text AS object_version
FROM public.read_media_verification_work(
    sqlc.arg(job_id)::uuid, sqlc.arg(lease_owner)::uuid, sqlc.arg(attempt_number)::integer
) AS work(upload_id, observed_length, observed_mime, observed_checksum, object_etag, object_version);

-- name: FailMediaVerification :one
SELECT public.fail_media_verification(
    sqlc.arg(job_id)::uuid, sqlc.arg(lease_owner)::uuid, sqlc.arg(attempt_number)::integer
)::boolean AS failed;
