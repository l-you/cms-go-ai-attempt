-- name: AppendPostTranslationDraft :one
WITH live_post AS MATERIALIZED (
    SELECT id FROM public.posts
    WHERE id = sqlc.arg(post_id)::uuid AND deleted_at IS NULL
    FOR UPDATE
), advanced AS (
    UPDATE public.post_translations AS head
    SET draft_revision_id = sqlc.arg(revision_id)::uuid, draft_sequence = head.draft_sequence + 1
    FROM live_post
    WHERE head.post_id = live_post.id AND head.locale = sqlc.arg(locale)::text
        AND head.draft_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND EXISTS (SELECT 1 FROM public.locales WHERE code = head.locale AND enabled)
        AND cardinality(sqlc.arg(target_post_ids)::uuid[]) = cardinality(sqlc.arg(external_link_ids)::uuid[])
    RETURNING head.post_id, head.locale, head.draft_sequence, head.draft_revision_id
), change AS (
    INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
    SELECT sqlc.arg(change_id)::uuid, post_id, sqlc.arg(actor_id)::uuid, sqlc.arg(command_id)::uuid,
        sqlc.arg(origin)::smallint, sqlc.arg(save_kind)::smallint
    FROM advanced
    RETURNING id, post_id
), revision AS (
    INSERT INTO public.post_translation_revisions (
        id, post_id, locale, change_id, sequence, title, content, slug,
        seo_title, seo_description, seo_media_id, reference_count
    )
    SELECT advanced.draft_revision_id, advanced.post_id, advanced.locale, change.id, advanced.draft_sequence,
        sqlc.arg(title)::text, sqlc.arg(content)::text, sqlc.arg(slug)::text,
        sqlc.narg(seo_title)::text, sqlc.narg(seo_description)::text, sqlc.narg(seo_media_id)::uuid,
        cardinality(sqlc.arg(target_post_ids)::uuid[])
    FROM advanced JOIN change USING (post_id)
    RETURNING id, post_id, sequence, reference_count
), links AS (
    INSERT INTO public.translation_revision_links (
        revision_id, position, reference_count, target_post_id, external_link_id
    )
    SELECT revision.id, (occurrence.ordinality - 1)::integer, revision.reference_count,
        occurrence.target_post_id, occurrence.external_link_id
    FROM revision CROSS JOIN ROWS FROM (
        unnest(sqlc.arg(target_post_ids)::uuid[]), unnest(sqlc.arg(external_link_ids)::uuid[])
    ) WITH ORDINALITY AS occurrence(target_post_id, external_link_id, ordinality)
), touched AS (
    UPDATE public.posts AS post
    SET updated_at = GREATEST(post.updated_at, statement_timestamp())
    FROM revision WHERE post.id = revision.post_id
)
SELECT id, sequence FROM revision;

-- name: ReadLivePostDraftHead :one
SELECT head.draft_revision_id FROM public.post_translations AS head
JOIN public.posts AS post ON post.id = head.post_id AND post.deleted_at IS NULL
JOIN public.locales AS locale ON locale.code = head.locale AND locale.enabled
WHERE head.post_id = $1 AND head.locale = $2;
