-- name: LockAuthorForSharedWrite :one
SELECT current_revision_id, row_version, (deleted_at IS NOT NULL)::boolean AS retired
FROM public.authors
WHERE id = sqlc.arg(author_id)::uuid
FOR NO KEY UPDATE;

-- name: ClaimAuthorShared :exec
INSERT INTO public.idempotency_keys (actor_id, operation_code, command_id, request_hash)
VALUES (sqlc.arg(actor_id)::uuid, 6, sqlc.arg(command_id)::uuid, sqlc.arg(request_hash)::bytea);

-- name: ReadAuthorSharedReceipt :one
SELECT command.request_hash, revision.author_id, revision.id AS revision_id,
    revision.row_version, (revision.deleted_at IS NOT NULL)::boolean AS retired
FROM public.idempotency_keys AS command
JOIN public.author_revisions AS revision ON revision.id = command.result_author_global_revision_id
WHERE command.actor_id = sqlc.arg(actor_id)::uuid AND command.operation_code = 6
    AND command.command_id = sqlc.arg(command_id)::uuid AND command.command_state = 2;

-- name: SaveAuthorSharedRevision :one
-- The caller already holds the author row lock shared by all scopes.
WITH current_head AS (
    SELECT id, slug, user_id, avatar_id, deleted_at, row_version, current_revision_id
    FROM public.authors
    WHERE id = sqlc.arg(author_id)::uuid AND current_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND row_version = sqlc.arg(expected_version)::bigint
), desired AS (
    SELECT sqlc.arg(slug)::text AS slug, sqlc.narg(user_id)::uuid AS user_id,
        sqlc.narg(avatar_id)::uuid AS avatar_id, false AS retired, NULL::uuid AS source_change_id
    FROM current_head WHERE sqlc.arg(action_code)::smallint = 2 AND deleted_at IS NULL
    UNION ALL
    SELECT source.slug, source.user_id, source.avatar_id, source.deleted_at IS NOT NULL, source.change_id
    FROM current_head JOIN public.author_revisions AS source ON source.author_id = current_head.id
    WHERE sqlc.arg(action_code)::smallint = 3 AND source.id = sqlc.narg(source_revision_id)::uuid
    UNION ALL
    SELECT slug, user_id, avatar_id, true, NULL::uuid
    FROM current_head WHERE sqlc.arg(action_code)::smallint = 4 AND deleted_at IS NULL
), unchanged_head AS (
    SELECT current_head.current_revision_id AS revision_id, current_head.row_version
    FROM current_head CROSS JOIN desired
    WHERE sqlc.arg(action_code)::smallint = 2 AND desired.slug = current_head.slug
        AND desired.user_id = current_head.user_id AND desired.avatar_id IS NOT DISTINCT FROM current_head.avatar_id
), changed_head AS (
    UPDATE public.authors AS head SET slug = desired.slug, user_id = desired.user_id, avatar_id = desired.avatar_id,
        deleted_at = CASE WHEN desired.retired THEN coalesce(head.deleted_at, statement_timestamp()) ELSE NULL END,
        updated_at = statement_timestamp(), row_version = head.row_version + 1,
        current_revision_id = sqlc.arg(revision_id)::uuid
    FROM current_head CROSS JOIN desired
    WHERE head.id = current_head.id AND head.current_revision_id = current_head.current_revision_id
        AND NOT EXISTS (SELECT 1 FROM unchanged_head)
    RETURNING head.id, head.slug, head.user_id, head.avatar_id, head.deleted_at, head.row_version,
        head.current_revision_id, desired.source_change_id
), accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id,
        restored_from_change_id, command_scope)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 1, sqlc.arg(action_code)::smallint, 1,
        sqlc.arg(command_id)::uuid, changed_head.source_change_id, 2
    FROM changed_head
    RETURNING id
), saved_revision AS (
    INSERT INTO public.author_revisions (id, author_id, row_version, change_id, slug, user_id, avatar_id, deleted_at)
    SELECT head.current_revision_id, head.id, head.row_version, change.id, head.slug, head.user_id, head.avatar_id,
        head.deleted_at
    FROM changed_head AS head CROSS JOIN accepted_change AS change
    RETURNING id AS revision_id, row_version, deleted_at
)
SELECT revision_id, row_version, (deleted_at IS NOT NULL)::boolean AS retired, false::boolean AS unchanged FROM saved_revision
UNION ALL
SELECT revision_id, row_version, false::boolean, true::boolean FROM unchanged_head;

-- name: InsertAuthorSharedAudit :exec
INSERT INTO public.audit_events
    (id, actor_id, operation_code, action_code, target_type, target_author_id, command_id, request_id, metadata)
VALUES (sqlc.arg(audit_id)::uuid, sqlc.arg(actor_id)::uuid, 6, sqlc.arg(action_code)::smallint,
    3, sqlc.arg(author_id)::uuid, sqlc.arg(command_id)::uuid, sqlc.arg(request_id)::text, '{}'::jsonb);

-- name: CompleteAuthorShared :execrows
UPDATE public.idempotency_keys
SET command_state = 2, completed_at = clock_timestamp(), result_author_id = sqlc.arg(author_id)::uuid,
    result_author_global_revision_id = sqlc.arg(revision_id)::uuid, author_shared_unchanged = sqlc.arg(unchanged)::boolean
WHERE actor_id = sqlc.arg(actor_id)::uuid AND operation_code = 6
    AND command_id = sqlc.arg(command_id)::uuid AND command_state = 1;
