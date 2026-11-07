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
