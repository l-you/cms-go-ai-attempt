-- name: RefreshAuthorSearchDocument :execrows
-- Existing authors must be locked by the caller in a preceding statement. NULL refreshes all locales.
WITH eligible AS (
    SELECT author.id, localized.locale, author.row_version AS global_version, localized.row_version AS locale_version,
        author.current_revision_id AS global_revision_id, localized.current_revision_id AS locale_revision_id,
        localized.name, coalesce(localized.bio, '') AS body_text, registry.search_config,
        greatest(author.updated_at, revision.created_at) AS source_updated_at
    FROM public.authors AS author
    JOIN public.author_translations AS localized ON localized.author_id = author.id
    JOIN public.author_translation_revisions AS revision ON revision.id = localized.current_revision_id
    JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
    WHERE author.id = sqlc.arg(author_id)::uuid
        AND (sqlc.narg(locale)::text IS NULL OR localized.locale = sqlc.narg(locale)::text)
        AND author.deleted_at IS NULL
), removed AS (
    DELETE FROM public.search_documents AS document
    WHERE document.subject_kind = 2 AND document.subject_id = sqlc.arg(author_id)::uuid
        AND (sqlc.narg(locale)::text IS NULL OR document.locale = sqlc.narg(locale)::text)
        AND NOT EXISTS (SELECT 1 FROM eligible WHERE eligible.locale = document.locale)
)
INSERT INTO public.search_documents (
    subject_kind, subject_id, locale, author_id, author_global_version, author_locale_version,
    author_global_revision_id, author_locale_revision_id, display_title, body_text,
    search_config, subject_priority, source_updated_at
)
SELECT 2, id, locale, id, global_version, locale_version, global_revision_id, locale_revision_id,
    name, body_text, search_config, 20, source_updated_at
FROM eligible
ON CONFLICT (subject_kind, subject_id, locale) DO UPDATE SET
    author_global_version = excluded.author_global_version,
    author_locale_version = excluded.author_locale_version,
    author_global_revision_id = excluded.author_global_revision_id,
    author_locale_revision_id = excluded.author_locale_revision_id,
    display_title = excluded.display_title,
    body_text = excluded.body_text,
    search_config = excluded.search_config,
    source_updated_at = excluded.source_updated_at;

-- name: InsertInitialAuthorSearchDocument :exec
INSERT INTO public.search_documents (
    subject_kind, subject_id, locale, author_id, author_global_version, author_locale_version,
    author_global_revision_id, author_locale_revision_id, display_title, body_text,
    search_config, subject_priority, source_updated_at
)
SELECT 2, shared.author_id, localized.locale, shared.author_id, shared.row_version, localized.row_version,
    shared.id, localized.id, localized.name, coalesce(localized.bio, ''),
    registry.search_config, 20, greatest(shared.created_at, localized.created_at)
FROM public.author_revisions AS shared
JOIN public.author_translation_revisions AS localized
    ON localized.author_id = shared.author_id AND localized.change_id = shared.change_id
JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
WHERE shared.id = sqlc.arg(global_revision_id)::uuid AND localized.id = sqlc.arg(locale_revision_id)::uuid;

-- name: RefreshTagSearchDocuments :execrows
-- Existing tags must be locked by the caller in a preceding statement. NULL refreshes all locales.
WITH eligible AS (
    SELECT tag.id, localized.locale, tag.row_version AS global_version, localized.row_version AS locale_version,
        tag.current_revision_id AS global_revision_id, localized.current_revision_id AS locale_revision_id,
        localized.title, tag.identifier, registry.search_config,
        greatest(tag.updated_at, revision.created_at) AS source_updated_at
    FROM public.tags AS tag
    JOIN public.tag_translations AS localized ON localized.tag_id = tag.id
    JOIN public.tag_translation_revisions AS revision ON revision.id = localized.current_revision_id
    JOIN public.locales AS registry ON registry.code = localized.locale AND registry.enabled
    WHERE tag.id = sqlc.arg(tag_id)::uuid
        AND (sqlc.narg(locale)::text IS NULL OR localized.locale = sqlc.narg(locale)::text)
        AND tag.deleted_at IS NULL
), removed AS (
    DELETE FROM public.search_documents AS document
    WHERE document.subject_kind = 3 AND document.subject_id = sqlc.arg(tag_id)::uuid
        AND (sqlc.narg(locale)::text IS NULL OR document.locale = sqlc.narg(locale)::text)
        AND NOT EXISTS (SELECT 1 FROM eligible WHERE eligible.locale = document.locale)
)
INSERT INTO public.search_documents (
    subject_kind, subject_id, locale, tag_id, tag_global_version, tag_locale_version,
    tag_global_revision_id, tag_locale_revision_id, display_title, body_text,
    search_config, subject_priority, source_updated_at
)
SELECT 3, id, locale, id, global_version, locale_version, global_revision_id, locale_revision_id,
    title, identifier, search_config, 15, source_updated_at
FROM eligible
ON CONFLICT (subject_kind, subject_id, locale) DO UPDATE SET
    tag_global_version = excluded.tag_global_version,
    tag_locale_version = excluded.tag_locale_version,
    tag_global_revision_id = excluded.tag_global_revision_id,
    tag_locale_revision_id = excluded.tag_locale_revision_id,
    display_title = excluded.display_title,
    body_text = excluded.body_text,
    search_config = excluded.search_config,
    source_updated_at = excluded.source_updated_at;
