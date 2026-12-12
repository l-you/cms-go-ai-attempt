-- name: FindPublicExternalLink :one
SELECT link.id, link.target_url::text AS target_url, localized.title
FROM public.external_links AS link
JOIN public.external_link_translations AS localized ON localized.external_link_id = link.id
JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
WHERE link.id = sqlc.arg(id)::uuid AND localized.locale = sqlc.arg(locale)::text
    AND link.deleted_at IS NULL;

-- name: FindAdminExternalLink :one
SELECT link.target_url::text AS target_url, link.deleted_at, link.row_version, link.current_revision_id,
    localized.title, localized.row_version AS locale_version, localized.current_revision_id AS locale_revision_id
FROM public.external_links AS link
LEFT JOIN public.external_link_translations AS localized
    ON localized.external_link_id = link.id AND localized.locale = sqlc.arg(locale)::text
WHERE link.id = sqlc.arg(id)::uuid;

-- name: ListAdminExternalLinks :many
SELECT link.id, link.target_url::text AS target_url, link.deleted_at, localized.title
FROM public.external_links AS link
LEFT JOIN public.external_link_translations AS localized
    ON localized.external_link_id = link.id AND localized.locale = sqlc.arg(locale)::text
WHERE link.id > COALESCE(sqlc.narg(after_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
ORDER BY link.id
LIMIT sqlc.arg(page_size)::integer;

-- name: ListExternalLinkHistory :many
WITH shared AS (
    SELECT revision.id, revision.row_version, revision.created_at, change.action
    FROM public.external_link_revisions AS revision
    JOIN public.metadata_changes AS change ON change.id = revision.change_id
    WHERE revision.external_link_id = sqlc.arg(link_id)::uuid AND sqlc.narg(locale)::text IS NULL
        AND (sqlc.narg(before_version)::bigint IS NULL OR revision.row_version < sqlc.narg(before_version)::bigint)
    ORDER BY revision.row_version DESC
    LIMIT sqlc.arg(page_size)::integer
), localized AS (
    SELECT revision.id, revision.row_version, revision.created_at, change.action
    FROM public.external_link_translation_revisions AS revision
    JOIN public.metadata_changes AS change ON change.id = revision.change_id
    WHERE revision.external_link_id = sqlc.arg(link_id)::uuid AND revision.locale = sqlc.narg(locale)::text
        AND (sqlc.narg(before_version)::bigint IS NULL OR revision.row_version < sqlc.narg(before_version)::bigint)
    ORDER BY revision.row_version DESC
    LIMIT sqlc.arg(page_size)::integer
)
SELECT * FROM shared
UNION ALL
SELECT * FROM localized
ORDER BY row_version DESC
LIMIT sqlc.arg(page_size)::integer;

-- name: FindExternalLinkRevision :one
SELECT revision.id, revision.row_version, revision.created_at, change.action,
    revision.target_url::text AS snapshot_value, (revision.deleted_at IS NOT NULL)::boolean AS retired,
    source.id AS source_id, source.row_version AS source_version
FROM public.external_link_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
LEFT JOIN public.external_link_revisions AS source ON source.external_link_id = revision.external_link_id
    AND source.change_id = change.restored_from_change_id
WHERE revision.external_link_id = sqlc.arg(link_id)::uuid AND revision.id = sqlc.arg(revision_id)::uuid
    AND sqlc.narg(locale)::text IS NULL
UNION ALL
SELECT revision.id, revision.row_version, revision.created_at, change.action,
    revision.title, false, source.id, source.row_version
FROM public.external_link_translation_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
LEFT JOIN public.external_link_translation_revisions AS source ON source.external_link_id = revision.external_link_id
    AND source.locale = revision.locale AND source.change_id = change.restored_from_change_id
WHERE revision.external_link_id = sqlc.arg(link_id)::uuid AND revision.id = sqlc.arg(revision_id)::uuid
    AND revision.locale = sqlc.narg(locale)::text;
