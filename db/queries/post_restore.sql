-- name: RestorePostTranslationDraft :one
-- The command caller holds the locale registry fence.
WITH live_post AS MATERIALIZED (
    SELECT id FROM public.posts
    WHERE id = sqlc.arg(post_id)::uuid AND deleted_at IS NULL
    FOR UPDATE
), source AS MATERIALIZED (
    SELECT snapshot.id, snapshot.post_id, snapshot.locale, snapshot.change_id, snapshot.sequence,
        snapshot.title, snapshot.content, snapshot.slug, snapshot.seo_title, snapshot.seo_description,
        snapshot.seo_media_id, snapshot.reference_count
    FROM live_post
    JOIN public.post_translation_revisions AS snapshot ON snapshot.post_id = live_post.id
    JOIN public.locales AS registry ON registry.code = snapshot.locale AND registry.enabled
    WHERE snapshot.locale = sqlc.arg(locale)::text AND snapshot.id = sqlc.arg(source_revision_id)::uuid
), advanced AS (
    UPDATE public.post_translations AS head
    SET draft_revision_id = sqlc.arg(revision_id)::uuid, draft_sequence = head.draft_sequence + 1
    FROM source
    WHERE head.post_id = source.post_id AND head.locale = source.locale
        AND head.draft_revision_id = sqlc.arg(expected_revision_id)::uuid
    RETURNING head.post_id, head.locale, head.draft_sequence, head.draft_revision_id
), change AS (
    INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind, source_change_id)
    SELECT sqlc.arg(change_id)::uuid, advanced.post_id, sqlc.arg(actor_id)::uuid, sqlc.arg(command_id)::uuid,
        1, 3, source.change_id
    FROM advanced JOIN source USING (post_id, locale)
    RETURNING id, post_id
), revision AS (
    INSERT INTO public.post_translation_revisions (
        id, post_id, locale, change_id, sequence, title, content, slug, seo_title, seo_description,
        seo_media_id, reference_count, source_revision_id, source_sequence
    )
    SELECT advanced.draft_revision_id, advanced.post_id, advanced.locale, change.id, advanced.draft_sequence,
        source.title, source.content, source.slug, source.seo_title, source.seo_description, source.seo_media_id,
        source.reference_count, source.id, source.sequence
    FROM advanced JOIN change USING (post_id) JOIN source USING (post_id, locale)
    RETURNING id, post_id, sequence, source_revision_id
), links AS (
    INSERT INTO public.translation_revision_links (revision_id, position, reference_count, target_post_id, external_link_id)
    SELECT revision.id, occurrence.position, occurrence.reference_count, occurrence.target_post_id, occurrence.external_link_id
    FROM revision
    JOIN public.translation_revision_links AS occurrence ON occurrence.revision_id = revision.source_revision_id
), touched AS (
    UPDATE public.posts AS post
    SET updated_at = GREATEST(post.updated_at, statement_timestamp())
    FROM revision WHERE post.id = revision.post_id
)
SELECT id, sequence FROM revision;

-- name: RestorePostSharedDraft :one
-- Copy the historical shared snapshot without changing the linked authors and tags.
WITH advanced AS (
    UPDATE public.posts AS post
    SET draft_global_revision_id = sqlc.arg(revision_id)::uuid,
        draft_global_sequence = post.draft_global_sequence + 1,
        updated_at = GREATEST(post.updated_at, statement_timestamp())
    FROM public.post_global_revisions AS source
    WHERE post.id = sqlc.arg(post_id)::uuid AND post.deleted_at IS NULL
        AND post.draft_global_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND source.post_id = post.id AND source.id = sqlc.arg(source_revision_id)::uuid
    RETURNING post.id, post.draft_global_revision_id, post.draft_global_sequence,
        source.change_id AS source_change_id, source.attachment_id, source.author_count, source.tag_count
), change AS (
    INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind, source_change_id)
    SELECT sqlc.arg(change_id)::uuid, advanced.id, sqlc.arg(actor_id)::uuid, sqlc.arg(command_id)::uuid,
        1, 3, advanced.source_change_id
    FROM advanced
    RETURNING id, post_id
), revision AS (
    INSERT INTO public.post_global_revisions (id, post_id, change_id, sequence, attachment_id, author_count, tag_count)
    SELECT advanced.draft_global_revision_id, advanced.id, change.id, advanced.draft_global_sequence,
        advanced.attachment_id, advanced.author_count, advanced.tag_count
    FROM advanced JOIN change ON change.post_id = advanced.id
    RETURNING id, sequence
), authors AS (
    INSERT INTO public.post_global_revision_authors (revision_id, author_id, position, relation_count)
    SELECT revision.id, member.author_id, member.position, member.relation_count
    FROM revision JOIN public.post_global_revision_authors AS member
        ON member.revision_id = sqlc.arg(source_revision_id)::uuid
), tags AS (
    INSERT INTO public.post_global_revision_tags (revision_id, tag_id, position, relation_count)
    SELECT revision.id, member.tag_id, member.position, member.relation_count
    FROM revision JOIN public.post_global_revision_tags AS member
        ON member.revision_id = sqlc.arg(source_revision_id)::uuid
)
SELECT id, sequence FROM revision;
