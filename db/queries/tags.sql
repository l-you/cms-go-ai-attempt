-- name: FindPublicTag :one
SELECT tag.id, tag.identifier, localized.title
FROM public.tags AS tag
JOIN public.tag_translations AS localized ON localized.tag_id = tag.id
JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
WHERE tag.identifier = sqlc.arg(identifier)::text AND localized.locale = sqlc.arg(locale)::text
    AND tag.deleted_at IS NULL;

-- name: FindAdminTag :one
SELECT tag.identifier, tag.deleted_at, tag.row_version, tag.current_revision_id,
    localized.title, localized.row_version AS locale_version, localized.current_revision_id AS locale_revision_id
FROM public.tags AS tag
LEFT JOIN public.tag_translations AS localized
    ON localized.tag_id = tag.id AND localized.locale = sqlc.arg(locale)::text
WHERE tag.id = sqlc.arg(id)::uuid;

-- name: ListAdminTags :many
SELECT tag.id, tag.identifier, tag.deleted_at, localized.title
FROM public.tags AS tag
LEFT JOIN public.tag_translations AS localized
    ON localized.tag_id = tag.id AND localized.locale = sqlc.arg(locale)::text
WHERE tag.id > COALESCE(sqlc.narg(after_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
ORDER BY tag.id
LIMIT sqlc.arg(page_size)::integer;

-- name: ListTagHistory :many
WITH shared AS (
    SELECT revision.id, revision.row_version, revision.created_at, change.action
    FROM public.tag_revisions AS revision
    JOIN public.metadata_changes AS change ON change.id = revision.change_id
    WHERE revision.tag_id = sqlc.arg(tag_id)::uuid AND sqlc.narg(locale)::text IS NULL
        AND (revision.row_version, revision.id) <
            (COALESCE(sqlc.narg(before_version)::bigint, 9223372036854775807),
             COALESCE(sqlc.narg(before_id)::uuid, 'ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid))
    ORDER BY revision.row_version DESC, revision.id DESC
    LIMIT sqlc.arg(page_size)::integer
), localized AS (
    SELECT revision.id, revision.row_version, revision.created_at, change.action
    FROM public.tag_translation_revisions AS revision
    JOIN public.metadata_changes AS change ON change.id = revision.change_id
    WHERE revision.tag_id = sqlc.arg(tag_id)::uuid AND revision.locale = sqlc.narg(locale)::text
        AND (revision.row_version, revision.id) <
            (COALESCE(sqlc.narg(before_version)::bigint, 9223372036854775807),
             COALESCE(sqlc.narg(before_id)::uuid, 'ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid))
    ORDER BY revision.row_version DESC, revision.id DESC
    LIMIT sqlc.arg(page_size)::integer
)
SELECT * FROM shared
UNION ALL
SELECT * FROM localized
ORDER BY row_version DESC, id DESC
LIMIT sqlc.arg(page_size)::integer;

-- name: FindSharedTagRevision :one
SELECT revision.id, revision.row_version, revision.created_at, change.action,
    revision.identifier, revision.deleted_at,
    source.id AS source_id, source.row_version AS source_version
FROM public.tag_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
LEFT JOIN public.tag_revisions AS source ON source.tag_id = revision.tag_id
    AND source.change_id = change.restored_from_change_id
WHERE revision.tag_id = sqlc.arg(tag_id)::uuid AND revision.id = sqlc.arg(revision_id)::uuid;

-- name: FindLocalizedTagRevision :one
SELECT revision.id, revision.row_version, revision.created_at, change.action,
    revision.title, source.id AS source_id, source.row_version AS source_version
FROM public.tag_translation_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
LEFT JOIN public.tag_translation_revisions AS source ON source.tag_id = revision.tag_id
    AND source.change_id = change.restored_from_change_id AND source.locale = revision.locale
WHERE revision.tag_id = sqlc.arg(tag_id)::uuid AND revision.id = sqlc.arg(revision_id)::uuid
    AND revision.locale = sqlc.arg(locale)::text;
