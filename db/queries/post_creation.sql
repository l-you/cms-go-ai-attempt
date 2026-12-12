-- name: CreatePostInitial :one
WITH post AS (
    INSERT INTO public.posts (id, draft_global_revision_id, draft_global_sequence)
    SELECT sqlc.arg(post_id)::uuid, sqlc.arg(global_revision_id)::uuid, 1
    FROM public.locales WHERE code = sqlc.arg(locale)::text AND enabled
        AND cardinality(sqlc.arg(author_ids)::uuid[]) > 0
        AND cardinality(sqlc.arg(tag_ids)::uuid[]) >= 0
        AND cardinality(sqlc.arg(target_post_ids)::uuid[]) = cardinality(sqlc.arg(external_link_ids)::uuid[])
    RETURNING id, draft_global_revision_id
), change AS (
    INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
    SELECT sqlc.arg(change_id)::uuid, post.id, sqlc.arg(actor_id)::uuid, sqlc.arg(command_id)::uuid, 1, 2 FROM post
    RETURNING id, post_id
), shared AS (
    INSERT INTO public.post_global_revisions (id, post_id, change_id, sequence, attachment_id, author_count, tag_count)
    SELECT post.draft_global_revision_id, post.id, change.id, 1, sqlc.narg(attachment_id)::uuid,
        cardinality(sqlc.arg(author_ids)::uuid[]), cardinality(sqlc.arg(tag_ids)::uuid[])
    FROM post JOIN change ON change.post_id = post.id
    RETURNING id, author_count, tag_count
), authors AS (
    INSERT INTO public.post_global_revision_authors (revision_id, author_id, position, relation_count)
    SELECT shared.id, member.id, (member.ordinality - 1)::integer, shared.author_count
    FROM shared CROSS JOIN unnest(sqlc.arg(author_ids)::uuid[]) WITH ORDINALITY AS member(id, ordinality)
), tags AS (
    INSERT INTO public.post_global_revision_tags (revision_id, tag_id, position, relation_count)
    SELECT shared.id, member.id, (member.ordinality - 1)::integer, shared.tag_count
    FROM shared CROSS JOIN unnest(sqlc.arg(tag_ids)::uuid[]) WITH ORDINALITY AS member(id, ordinality)
), localized AS (
    INSERT INTO public.post_translation_revisions (
        id, post_id, locale, change_id, sequence, title, content, slug,
        seo_title, seo_description, seo_media_id, reference_count
    )
    SELECT sqlc.arg(revision_id)::uuid, change.post_id, sqlc.arg(locale)::text, change.id, 1,
        sqlc.arg(title)::text, sqlc.arg(content)::text, sqlc.arg(slug)::text,
        sqlc.narg(seo_title)::text, sqlc.narg(seo_description)::text, sqlc.narg(seo_media_id)::uuid,
        cardinality(sqlc.arg(target_post_ids)::uuid[])
    FROM change RETURNING id, post_id, locale, reference_count
), links AS (
    INSERT INTO public.translation_revision_links (
        revision_id, position, reference_count, target_post_id, external_link_id
    )
    SELECT localized.id, (occurrence.ordinality - 1)::integer, localized.reference_count,
        occurrence.target_post_id, occurrence.external_link_id
    FROM localized CROSS JOIN ROWS FROM (
        unnest(sqlc.arg(target_post_ids)::uuid[]), unnest(sqlc.arg(external_link_ids)::uuid[])
    ) WITH ORDINALITY AS occurrence(target_post_id, external_link_id, ordinality)
)
INSERT INTO public.post_translations (post_id, locale, draft_sequence, draft_revision_id)
SELECT post_id, locale, 1, id FROM localized
RETURNING post_id;
