-- name: InsertMediaTranslationCommand :execrows
INSERT INTO public.media_translation_command_receipts (
    actor_id, command_id, media_id, locale, expected_version, action, alt_text, description,
    caption, source_revision_id, request_id, expected_revision_id
) VALUES (
    sqlc.arg(actor_id), sqlc.arg(command_id), sqlc.arg(media_id), sqlc.arg(locale), sqlc.arg(expected_version),
    sqlc.arg(action), sqlc.narg(alt_text), sqlc.narg(description), sqlc.narg(caption),
    sqlc.narg(source_revision_id), sqlc.arg(request_id), sqlc.narg(expected_revision_id)
)
ON CONFLICT (actor_id, command_id) DO NOTHING;

-- name: ReadMediaTranslationCommand :one
SELECT receipt.result_revision_id, receipt.result_version, receipt.unchanged, receipt.request_id,
    (receipt.media_id = sqlc.arg(media_id)::uuid
        AND receipt.locale = sqlc.arg(locale)::text
        AND receipt.expected_version = sqlc.arg(expected_version)::bigint
        AND receipt.action = sqlc.arg(action)::smallint
        AND receipt.alt_text IS NOT DISTINCT FROM sqlc.narg(alt_text)::text
        AND receipt.description IS NOT DISTINCT FROM sqlc.narg(description)::text
        AND receipt.caption IS NOT DISTINCT FROM sqlc.narg(caption)::text
        AND receipt.expected_revision_id IS NOT DISTINCT FROM sqlc.narg(expected_revision_id)::uuid
        AND receipt.source_revision_id IS NOT DISTINCT FROM sqlc.narg(source_revision_id)::uuid)::boolean AS matches
FROM public.media_translation_command_receipts AS receipt
WHERE receipt.actor_id = sqlc.arg(actor_id) AND receipt.command_id = sqlc.arg(command_id)
    AND receipt.result_revision_id IS NOT NULL;
