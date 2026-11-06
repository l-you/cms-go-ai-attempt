-- name: CreateAuthorWithInitialTranslation :one
WITH accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
    VALUES (sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 1, 1, 1, sqlc.arg(command_id)::uuid)
    RETURNING id, origin
), shared_head AS (
    INSERT INTO public.authors (id, slug, user_id, avatar_id, row_version, current_revision_id)
    VALUES (sqlc.arg(author_id)::uuid, sqlc.arg(slug)::text, sqlc.arg(user_id)::uuid,
        sqlc.narg(avatar_id)::uuid, 1, sqlc.arg(global_revision_id)::uuid)
    RETURNING id, slug, user_id, avatar_id, row_version, current_revision_id
), shared_revision AS (
    INSERT INTO public.author_revisions (id, author_id, row_version, change_id, slug, user_id, avatar_id)
    SELECT head.current_revision_id, head.id, head.row_version, change.id, head.slug, head.user_id, head.avatar_id
    FROM shared_head AS head CROSS JOIN accepted_change AS change
    RETURNING id
), locale_head AS (
    INSERT INTO public.author_translations (author_id, locale, name, bio, origin, row_version, current_revision_id)
    SELECT head.id, sqlc.arg(locale)::text, sqlc.arg(name)::text, sqlc.narg(bio)::text,
        change.origin, 1, sqlc.arg(locale_revision_id)::uuid
    FROM shared_head AS head CROSS JOIN accepted_change AS change
    RETURNING author_id, locale, name, bio, row_version, current_revision_id
), locale_revision AS (
    INSERT INTO public.author_translation_revisions (id, author_id, locale, row_version, change_id, name, bio)
    SELECT head.current_revision_id, head.author_id, head.locale, head.row_version, change.id, head.name, head.bio
    FROM locale_head AS head CROSS JOIN accepted_change AS change
    RETURNING id
)
SELECT head.id AS author_id, shared.id AS global_revision_id, localized.id AS locale_revision_id
FROM shared_head AS head CROSS JOIN shared_revision AS shared CROSS JOIN locale_revision AS localized;

-- name: SaveAuthorTranslationRevision :one
WITH selected_fields AS (
    SELECT sqlc.arg(name)::text AS name, sqlc.narg(bio)::text AS bio
    WHERE sqlc.narg(source_change_id)::uuid IS NULL
    UNION ALL
    SELECT name, bio FROM public.author_translation_revisions
    WHERE author_id = sqlc.arg(author_id)::uuid AND locale = sqlc.arg(locale)::text
        AND change_id = sqlc.narg(source_change_id)::uuid
), unchanged_head AS (
    SELECT head.current_revision_id AS revision_id, head.row_version
    FROM public.author_translations AS head CROSS JOIN selected_fields AS selected
    WHERE head.author_id = sqlc.arg(author_id)::uuid AND head.locale = sqlc.arg(locale)::text
        AND head.row_version = sqlc.arg(expected_version)::bigint AND head.row_version > 0
        AND sqlc.narg(source_change_id)::uuid IS NULL
        AND head.name = selected.name AND head.bio IS NOT DISTINCT FROM selected.bio
), updated_head AS (
    UPDATE public.author_translations AS head
    SET name = selected.name, bio = selected.bio, origin = 1,
        row_version = head.row_version + 1, current_revision_id = sqlc.arg(revision_id)::uuid
    FROM selected_fields AS selected
    WHERE head.author_id = sqlc.arg(author_id)::uuid AND head.locale = sqlc.arg(locale)::text
        AND head.row_version = sqlc.arg(expected_version)::bigint AND head.row_version > 0
        AND NOT EXISTS (SELECT 1 FROM unchanged_head)
    RETURNING head.author_id, head.locale, head.name, head.bio, head.row_version, head.current_revision_id
), added_head AS (
    INSERT INTO public.author_translations (author_id, locale, name, bio, origin, row_version, current_revision_id)
    SELECT author.id, sqlc.arg(locale)::text, selected.name, selected.bio, 1, 1, sqlc.arg(revision_id)::uuid
    FROM selected_fields AS selected CROSS JOIN public.authors AS author
    WHERE author.id = sqlc.arg(author_id)::uuid AND author.deleted_at IS NULL
        AND sqlc.arg(expected_version)::bigint = 0 AND sqlc.narg(source_change_id)::uuid IS NULL
    ON CONFLICT (author_id, locale) DO NOTHING
    RETURNING author_id, locale, name, bio, row_version, current_revision_id
), locale_head AS (
    SELECT * FROM updated_head
    UNION ALL
    SELECT * FROM added_head
), accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 1,
        CASE WHEN sqlc.narg(source_change_id)::uuid IS NULL THEN 2 ELSE 3 END,
        1, sqlc.arg(command_id)::uuid, sqlc.narg(source_change_id)::uuid
    FROM locale_head
    RETURNING id
), saved_revision AS (
    INSERT INTO public.author_translation_revisions (id, author_id, locale, row_version, change_id, name, bio)
    SELECT head.current_revision_id, head.author_id, head.locale, head.row_version, change.id, head.name, head.bio
    FROM locale_head AS head CROSS JOIN accepted_change AS change
    RETURNING id AS revision_id, row_version
)
SELECT revision_id, row_version, false::boolean AS unchanged FROM saved_revision
UNION ALL
SELECT revision_id, row_version, true::boolean AS unchanged FROM unchanged_head;

-- name: FindPublicAuthor :one
SELECT author.id, author.slug, author.avatar_id, localized.name, localized.bio
FROM public.authors AS author
JOIN public.author_translations AS localized ON localized.author_id = author.id
JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
WHERE author.slug = sqlc.arg(slug)::text AND localized.locale = sqlc.arg(locale)::text
    AND author.deleted_at IS NULL;

-- name: FindAdminAuthor :one
SELECT author.slug, author.user_id, author.avatar_id, author.deleted_at,
    author.row_version, author.current_revision_id,
    localized.name, localized.bio, localized.row_version AS locale_version,
    localized.current_revision_id AS locale_revision_id
FROM public.authors AS author
LEFT JOIN public.author_translations AS localized
    ON localized.author_id = author.id AND localized.locale = sqlc.arg(locale)::text
WHERE author.id = sqlc.arg(id)::uuid;

-- name: ListSharedAuthorHistory :many
SELECT revision.id, revision.row_version, revision.created_at, change.action
FROM public.author_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
WHERE revision.author_id = sqlc.arg(author_id)::uuid
    AND (revision.row_version, revision.id) <
        (COALESCE(sqlc.narg(before_version)::bigint, 9223372036854775807),
         COALESCE(sqlc.narg(before_id)::uuid, 'ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid))
ORDER BY revision.row_version DESC, revision.id DESC
LIMIT sqlc.arg(page_size)::integer;

-- name: ListLocalizedAuthorHistory :many
SELECT revision.id, revision.row_version, revision.created_at, change.action
FROM public.author_translation_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
WHERE revision.author_id = sqlc.arg(author_id)::uuid AND revision.locale = sqlc.arg(locale)::text
    AND (revision.row_version, revision.id) <
        (COALESCE(sqlc.narg(before_version)::bigint, 9223372036854775807),
         COALESCE(sqlc.narg(before_id)::uuid, 'ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid))
ORDER BY revision.row_version DESC, revision.id DESC
LIMIT sqlc.arg(page_size)::integer;

-- name: FindSharedAuthorRevision :one
SELECT revision.id, revision.row_version, revision.created_at, change.action,
    revision.slug, revision.user_id, revision.avatar_id, revision.deleted_at,
    source.id AS source_id, source.row_version AS source_version
FROM public.author_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
LEFT JOIN public.author_revisions AS source ON source.author_id = revision.author_id
    AND source.change_id = change.restored_from_change_id
WHERE revision.author_id = sqlc.arg(author_id)::uuid
    AND revision.id = sqlc.arg(revision_id)::uuid;

-- name: FindLocalizedAuthorRevision :one
SELECT revision.id, revision.row_version, revision.created_at, change.action,
    revision.name, revision.bio,
    source.id AS source_id, source.row_version AS source_version
FROM public.author_translation_revisions AS revision
JOIN public.metadata_changes AS change ON change.id = revision.change_id
LEFT JOIN public.author_translation_revisions AS source ON source.author_id = revision.author_id
    AND source.change_id = change.restored_from_change_id AND source.locale = revision.locale
WHERE revision.author_id = sqlc.arg(author_id)::uuid AND revision.locale = sqlc.arg(locale)::text
    AND revision.id = sqlc.arg(revision_id)::uuid;

-- name: ListAdminAuthors :many
SELECT author.id, author.slug, author.deleted_at, localized.name
FROM public.authors AS author
LEFT JOIN public.author_translations AS localized
    ON localized.author_id = author.id AND localized.locale = sqlc.arg(locale)::text
WHERE author.id > COALESCE(sqlc.narg(after_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid)
ORDER BY author.id
LIMIT sqlc.arg(page_size)::integer;

-- name: LockAuthorForTranslationWrite :one
SELECT id FROM public.authors
WHERE id = sqlc.arg(author_id)::uuid AND deleted_at IS NULL
FOR NO KEY UPDATE;

-- name: ReadAuthorTranslationHead :one
SELECT current_revision_id, row_version
FROM public.author_translations
WHERE author_id = sqlc.arg(author_id)::uuid AND locale = sqlc.arg(locale)::text;

-- name: FindAuthorTranslationRestoreSource :one
SELECT change_id FROM public.author_translation_revisions
WHERE id = sqlc.arg(revision_id)::uuid AND author_id = sqlc.arg(author_id)::uuid
    AND locale = sqlc.arg(locale)::text;
