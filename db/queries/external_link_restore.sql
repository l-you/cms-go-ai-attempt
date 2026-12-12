-- name: RestoreExternalLinkShared :one
-- The caller holds the owning link lock through commit.
WITH changed_head AS (
    UPDATE public.external_links AS head
    SET target_url = source.target_url,
        deleted_at = CASE WHEN source.deleted_at IS NOT NULL
            THEN coalesce(head.deleted_at, statement_timestamp()) ELSE NULL END,
        updated_at = statement_timestamp(), row_version = head.row_version + 1,
        current_revision_id = sqlc.arg(revision_id)::uuid
    FROM public.external_link_revisions AS source
    WHERE head.id = sqlc.arg(link_id)::uuid
        AND head.current_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND head.row_version = sqlc.arg(expected_version)::bigint
        AND source.external_link_id = head.id AND source.id = sqlc.arg(source_revision_id)::uuid
        AND source.row_version <= head.row_version
    RETURNING head.id, head.target_url, head.deleted_at, head.row_version, head.current_revision_id,
        source.change_id AS source_change_id
), accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 3, 3, 1,
        sqlc.arg(command_id)::uuid, head.source_change_id
    FROM changed_head AS head RETURNING id
)
INSERT INTO public.external_link_revisions (id, external_link_id, row_version, change_id, target_url, deleted_at)
SELECT head.current_revision_id, head.id, head.row_version, change.id, head.target_url, head.deleted_at
FROM changed_head AS head CROSS JOIN accepted_change AS change
RETURNING id, row_version, target_url::text AS target_url, deleted_at;

-- name: RestoreExternalLinkTranslation :one
-- The caller holds the owning link lock before checking retirement or the exact locale.
WITH changed_head AS (
    UPDATE public.external_link_translations AS head
    SET title = source.title, origin = 1, row_version = head.row_version + 1,
        current_revision_id = sqlc.arg(revision_id)::uuid
    FROM public.external_link_translation_revisions AS source
    JOIN public.external_links AS link ON link.id = source.external_link_id
    WHERE head.external_link_id = sqlc.arg(link_id)::uuid AND head.locale = sqlc.arg(locale)::text
        AND head.current_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND head.row_version = sqlc.arg(expected_version)::bigint AND link.deleted_at IS NULL
        AND source.external_link_id = head.external_link_id AND source.locale = head.locale
        AND source.id = sqlc.arg(source_revision_id)::uuid AND source.row_version <= head.row_version
    RETURNING head.external_link_id, head.locale, head.title, head.row_version, head.current_revision_id,
        source.change_id AS source_change_id
), accepted_change AS (
    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 3, 3, 1,
        sqlc.arg(command_id)::uuid, head.source_change_id
    FROM changed_head AS head RETURNING id
)
INSERT INTO public.external_link_translation_revisions (id, external_link_id, locale, row_version, change_id, title)
SELECT head.current_revision_id, head.external_link_id, head.locale, head.row_version, change.id, head.title
FROM changed_head AS head CROSS JOIN accepted_change AS change
RETURNING id, row_version, title;
