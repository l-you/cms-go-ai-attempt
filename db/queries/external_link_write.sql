-- name: EditExternalLinkTarget :one
-- The caller holds the owning link lock until commit.
WITH changed_head AS (
    UPDATE public.external_links AS head
    SET target_url = sqlc.arg(target_url)::text, updated_at = statement_timestamp(),
        row_version = head.row_version + 1, current_revision_id = sqlc.arg(revision_id)::uuid
    WHERE head.id = sqlc.arg(link_id)::uuid AND head.deleted_at IS NULL
        AND head.current_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND head.row_version = sqlc.arg(expected_version)::bigint
    RETURNING head.id, head.target_url, head.row_version, head.current_revision_id
), accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 3, 2, 1, sqlc.arg(command_id)::uuid
    FROM changed_head RETURNING id
)
INSERT INTO public.external_link_revisions (id, external_link_id, row_version, change_id, target_url)
SELECT head.current_revision_id, head.id, head.row_version, change.id, head.target_url
FROM changed_head AS head CROSS JOIN accepted_change AS change
RETURNING id, row_version, target_url::text AS target_url;

-- name: RetireExternalLink :one
-- The caller holds the owning link lock until commit.
WITH changed_head AS (
    UPDATE public.external_links AS head
    SET deleted_at = statement_timestamp(), updated_at = statement_timestamp(),
        row_version = head.row_version + 1, current_revision_id = sqlc.arg(revision_id)::uuid
    WHERE head.id = sqlc.arg(link_id)::uuid AND head.deleted_at IS NULL
        AND head.current_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND head.row_version = sqlc.arg(expected_version)::bigint
    RETURNING head.id, head.target_url, head.deleted_at, head.row_version, head.current_revision_id
), accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 3, 4, 1, sqlc.arg(command_id)::uuid
    FROM changed_head RETURNING id
)
INSERT INTO public.external_link_revisions (id, external_link_id, row_version, change_id, target_url, deleted_at)
SELECT head.current_revision_id, head.id, head.row_version, change.id, head.target_url, head.deleted_at
FROM changed_head AS head CROSS JOIN accepted_change AS change
RETURNING id, row_version;

-- name: SaveExternalLinkTitle :one
-- The caller holds the owning link and locale eligibility locks until commit.
WITH eligible AS (
    SELECT link.id, registry.code
    FROM public.external_links AS link
    JOIN public.locales AS registry ON registry.code = sqlc.arg(locale)::text AND registry.enabled
    WHERE link.id = sqlc.arg(link_id)::uuid AND link.deleted_at IS NULL
), updated_head AS (
    UPDATE public.external_link_translations AS head
    SET title = sqlc.arg(title)::text, origin = 1,
        row_version = head.row_version + 1, current_revision_id = sqlc.arg(revision_id)::uuid
    FROM eligible
    WHERE head.external_link_id = eligible.id AND head.locale = eligible.code
        AND head.current_revision_id = sqlc.narg(expected_revision_id)::uuid
        AND head.row_version = sqlc.arg(expected_version)::bigint
    RETURNING head.external_link_id, head.locale, head.title, head.row_version, head.current_revision_id
), added_head AS (
    INSERT INTO public.external_link_translations
        (external_link_id, locale, title, origin, row_version, current_revision_id)
    SELECT eligible.id, eligible.code, sqlc.arg(title)::text, 1, 1, sqlc.arg(revision_id)::uuid
    FROM eligible
    WHERE sqlc.arg(expected_version)::bigint = 0 AND sqlc.narg(expected_revision_id)::uuid IS NULL
    ON CONFLICT (external_link_id, locale) DO NOTHING
    RETURNING external_link_id, locale, title, row_version, current_revision_id
), changed_head AS (
    SELECT * FROM updated_head
    UNION ALL
    SELECT * FROM added_head
), accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 3, 2, 1, sqlc.arg(command_id)::uuid
    FROM changed_head RETURNING id
)
INSERT INTO public.external_link_translation_revisions (id, external_link_id, locale, row_version, change_id, title)
SELECT head.current_revision_id, head.external_link_id, head.locale, head.row_version, change.id, head.title
FROM changed_head AS head CROSS JOIN accepted_change AS change
RETURNING id, row_version, title;
