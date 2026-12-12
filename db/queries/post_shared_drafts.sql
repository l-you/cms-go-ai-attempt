-- name: AppendPostSharedDraft :one
WITH advanced AS (
    UPDATE public.posts AS post
    SET draft_global_revision_id = sqlc.arg(revision_id)::uuid,
        draft_global_sequence = post.draft_global_sequence + 1,
        updated_at = GREATEST(post.updated_at, statement_timestamp())
    WHERE post.id = sqlc.arg(post_id)::uuid AND post.deleted_at IS NULL
        AND post.draft_global_revision_id = sqlc.arg(expected_revision_id)::uuid
        AND cardinality(sqlc.arg(author_ids)::uuid[]) > 0
        AND cardinality(sqlc.arg(tag_ids)::uuid[]) >= 0
    RETURNING post.id, post.draft_global_revision_id, post.draft_global_sequence
), change AS (
    INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
    SELECT sqlc.arg(change_id)::uuid, id, sqlc.arg(actor_id)::uuid, sqlc.arg(command_id)::uuid, 1, 2 FROM advanced
    RETURNING id, post_id
), snapshot AS (
    INSERT INTO public.post_global_revisions (id, post_id, change_id, sequence, attachment_id, author_count, tag_count)
    SELECT advanced.draft_global_revision_id, advanced.id, change.id, advanced.draft_global_sequence,
        sqlc.narg(attachment_id)::uuid, cardinality(sqlc.arg(author_ids)::uuid[]), cardinality(sqlc.arg(tag_ids)::uuid[])
    FROM advanced JOIN change ON change.post_id = advanced.id
    RETURNING id, sequence, author_count, tag_count
), authors AS (
    INSERT INTO public.post_global_revision_authors (revision_id, author_id, position, relation_count)
    SELECT snapshot.id, member.id, (member.ordinality - 1)::integer, snapshot.author_count
    FROM snapshot CROSS JOIN unnest(sqlc.arg(author_ids)::uuid[]) WITH ORDINALITY AS member(id, ordinality)
), tags AS (
    INSERT INTO public.post_global_revision_tags (revision_id, tag_id, position, relation_count)
    SELECT snapshot.id, member.id, (member.ordinality - 1)::integer, snapshot.tag_count
    FROM snapshot CROSS JOIN unnest(sqlc.arg(tag_ids)::uuid[]) WITH ORDINALITY AS member(id, ordinality)
)
SELECT id, sequence FROM snapshot;

-- name: ReadLivePostSharedHead :one
SELECT draft_global_revision_id FROM public.posts
WHERE id = $1 AND deleted_at IS NULL AND draft_global_revision_id IS NOT NULL;
