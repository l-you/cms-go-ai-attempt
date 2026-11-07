-- name: SaveTagSharedRevision :one
-- The caller already holds the tag row lock shared by all scopes.
WITH current_head AS (
    SELECT id, identifier, deleted_at, row_version, current_revision_id
    FROM public.tags
    WHERE id = sqlc.arg(tag_id)::uuid AND current_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND row_version = sqlc.arg(expected_version)::bigint
), desired AS (
    SELECT sqlc.arg(identifier)::text AS identifier, false AS retired, NULL::uuid AS source_change_id
    FROM current_head WHERE sqlc.arg(action_code)::smallint = 2 AND deleted_at IS NULL
    UNION ALL
    SELECT source.identifier, source.deleted_at IS NOT NULL, source.change_id
    FROM current_head JOIN public.tag_revisions AS source ON source.tag_id = current_head.id
    WHERE sqlc.arg(action_code)::smallint = 3 AND source.id = sqlc.narg(source_revision_id)::uuid
    UNION ALL
    SELECT identifier, true, NULL::uuid
    FROM current_head WHERE sqlc.arg(action_code)::smallint = 4 AND deleted_at IS NULL
), unchanged_head AS (
    SELECT current_head.current_revision_id AS revision_id, current_head.row_version
    FROM current_head CROSS JOIN desired
    WHERE sqlc.arg(action_code)::smallint = 2 AND desired.identifier = current_head.identifier
), changed_head AS (
    UPDATE public.tags AS head SET identifier = desired.identifier,
        deleted_at = CASE WHEN desired.retired THEN coalesce(head.deleted_at, statement_timestamp()) ELSE NULL END,
        updated_at = statement_timestamp(), row_version = head.row_version + 1,
        current_revision_id = sqlc.arg(revision_id)::uuid
    FROM current_head CROSS JOIN desired
    WHERE head.id = current_head.id AND head.current_revision_id = current_head.current_revision_id
        AND NOT EXISTS (SELECT 1 FROM unchanged_head)
    RETURNING head.id, head.identifier, head.deleted_at, head.row_version,
        head.current_revision_id, desired.source_change_id
), accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id,
        restored_from_change_id, command_scope)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 2, sqlc.arg(action_code)::smallint, 1,
        sqlc.arg(command_id)::uuid, changed_head.source_change_id, 3
    FROM changed_head
    RETURNING id
), saved_revision AS (
    INSERT INTO public.tag_revisions (id, tag_id, row_version, change_id, identifier, deleted_at)
    SELECT head.current_revision_id, head.id, head.row_version, change.id, head.identifier,
        head.deleted_at
    FROM changed_head AS head CROSS JOIN accepted_change AS change
    RETURNING id AS revision_id, row_version, deleted_at
)
SELECT revision_id, row_version, (deleted_at IS NOT NULL)::boolean AS retired, false::boolean AS unchanged FROM saved_revision
UNION ALL
SELECT revision_id, row_version, false::boolean, true::boolean FROM unchanged_head;
