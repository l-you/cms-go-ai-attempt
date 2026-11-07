-- name: SaveTagTranslationRevision :one
-- Caller holds the owning tag lock across all localized and shared writes.
WITH current_tag AS (
    SELECT id FROM public.tags WHERE id = sqlc.arg(tag_id)::uuid AND deleted_at IS NULL
), selected_fields AS (
    SELECT sqlc.arg(title)::text AS title, NULL::uuid AS source_change_id
    FROM current_tag WHERE sqlc.narg(source_revision_id)::uuid IS NULL
    UNION ALL
    SELECT source.title, source.change_id FROM public.tag_translation_revisions AS source
    JOIN current_tag ON current_tag.id = source.tag_id
    WHERE source.locale = sqlc.arg(locale)::text AND source.id = sqlc.narg(source_revision_id)::uuid
), unchanged_head AS (
    SELECT head.current_revision_id AS revision_id, head.row_version
    FROM public.tag_translations AS head CROSS JOIN selected_fields AS selected
    WHERE head.tag_id = sqlc.arg(tag_id)::uuid AND head.locale = sqlc.arg(locale)::text
        AND head.current_revision_id = sqlc.narg(expected_revision_id)::uuid
        AND head.row_version = sqlc.arg(expected_version)::bigint AND head.row_version > 0
        AND sqlc.narg(source_revision_id)::uuid IS NULL AND head.title = selected.title
), updated_head AS (
    UPDATE public.tag_translations AS head
    SET title = selected.title, origin = 1,
        row_version = head.row_version + 1, current_revision_id = sqlc.arg(revision_id)::uuid
    FROM selected_fields AS selected
    WHERE head.tag_id = sqlc.arg(tag_id)::uuid AND head.locale = sqlc.arg(locale)::text
        AND head.current_revision_id = sqlc.narg(expected_revision_id)::uuid
        AND head.row_version = sqlc.arg(expected_version)::bigint AND head.row_version > 0
        AND NOT EXISTS (SELECT 1 FROM unchanged_head)
    RETURNING head.tag_id, head.locale, head.title, head.row_version, head.current_revision_id, selected.source_change_id
), added_head AS (
    INSERT INTO public.tag_translations (tag_id, locale, title, origin, row_version, current_revision_id)
    SELECT tag.id, sqlc.arg(locale)::text, selected.title, 1, 1, sqlc.arg(revision_id)::uuid
    FROM selected_fields AS selected CROSS JOIN current_tag AS tag
    WHERE sqlc.arg(expected_version)::bigint = 0 AND sqlc.narg(expected_revision_id)::uuid IS NULL
        AND sqlc.narg(source_revision_id)::uuid IS NULL
    ON CONFLICT (tag_id, locale) DO NOTHING
    RETURNING tag_id, locale, title, row_version, current_revision_id, NULL::uuid AS source_change_id
), locale_head AS (
    SELECT * FROM updated_head
    UNION ALL
    SELECT * FROM added_head
), accepted_change AS (
    INSERT INTO public.metadata_changes
        (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id, command_scope)
    SELECT sqlc.arg(change_id)::uuid, sqlc.arg(actor_id)::uuid, 2,
        CASE WHEN head.source_change_id IS NULL THEN 2 ELSE 3 END,
        1, sqlc.arg(command_id)::uuid, head.source_change_id, 3
    FROM locale_head AS head
    RETURNING id
), saved_revision AS (
    INSERT INTO public.tag_translation_revisions (id, tag_id, locale, row_version, change_id, title)
    SELECT head.current_revision_id, head.tag_id, head.locale, head.row_version, change.id, head.title
    FROM locale_head AS head CROSS JOIN accepted_change AS change
    RETURNING id AS revision_id, row_version
)
SELECT revision_id, row_version, false::boolean AS unchanged FROM saved_revision
UNION ALL
SELECT revision_id, row_version, true::boolean AS unchanged FROM unchanged_head;
