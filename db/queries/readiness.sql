-- name: SchemaReady :one
SELECT coalesce(
    max(version) = sqlc.arg(expected_version)::varchar AND
    bool_and(applied = total AND coalesce(error, '') = ''),
    false
)::boolean AS ready
FROM atlas_schema_revisions.atlas_schema_revisions;
