-- name: PrunePostAutosaves :one
SELECT public.prune_post_autosaves(
    sqlc.arg(post_id)::uuid, sqlc.narg(locale)::text, sqlc.arg(batch_limit)::integer
)::integer AS deleted_count;

-- name: PruneClaimedPostAutosaves :one
SELECT public.prune_claimed_post_autosaves(
    sqlc.arg(job_id)::uuid, sqlc.arg(lease_owner)::uuid, sqlc.arg(attempt_number)::integer
)::integer AS deleted_count;

-- name: ClaimPostRetentionJob :one
SELECT id::uuid AS id, job_kind::smallint AS job_kind, attempt_count::integer AS attempt_count,
    lease_owner::uuid AS lease_owner, updated_at::timestamptz AS updated_at, lease_expires_at::timestamptz AS lease_expires_at
FROM public.claim_post_retention_job(sqlc.arg(lease_milliseconds)::integer)
    AS lease(id, job_kind, attempt_count, lease_owner, updated_at, lease_expires_at);

-- name: RenewPostRetentionJob :one
SELECT id::uuid AS id, job_kind::smallint AS job_kind, attempt_count::integer AS attempt_count,
    lease_owner::uuid AS lease_owner, updated_at::timestamptz AS updated_at, lease_expires_at::timestamptz AS lease_expires_at
FROM public.renew_post_retention_job(
    sqlc.arg(job_id)::uuid, sqlc.arg(lease_owner)::uuid, sqlc.arg(attempt_number)::integer,
    sqlc.arg(lease_milliseconds)::integer
) AS lease(id, job_kind, attempt_count, lease_owner, updated_at, lease_expires_at);
