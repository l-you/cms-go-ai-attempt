-- name: UnpublishAllPostLocales :many
-- Take the locale fence and the owning post lock in earlier statements in the same transaction.
WITH observed AS MATERIALIZED (
    SELECT expected.code, (sqlc.arg(expected_locale_revision_ids)::uuid[])[expected.ordinality::integer] AS revision_id
    FROM unnest(sqlc.arg(expected_locales)::text[]) WITH ORDINALITY AS expected(code, ordinality)
), published_heads AS MATERIALIZED (
    SELECT head.locale, head.published_revision_id, revision.slug
    FROM public.post_translations AS head
    JOIN public.post_translation_revisions AS revision ON revision.id = head.published_revision_id
    WHERE head.post_id = sqlc.arg(post_id)::uuid
), matched_post AS MATERIALIZED (
    SELECT post.id, pg_catalog.uuidv7() AS withdrawal_id
    FROM public.posts AS post
    WHERE post.id = sqlc.arg(post_id)::uuid AND post.deleted_at IS NULL
        AND post.published_global_revision_id = sqlc.arg(expected_shared_revision_id)::uuid
        AND post.first_published_at IS NOT NULL
        AND cardinality(sqlc.arg(expected_locales)::text[]) BETWEEN 1 AND 8
        AND cardinality(sqlc.arg(expected_locales)::text[]) = cardinality(sqlc.arg(expected_locale_revision_ids)::uuid[])
        AND (SELECT count(*) FROM published_heads) = (SELECT count(*) FROM observed)
        AND NOT EXISTS (
            SELECT 1 FROM published_heads AS head
            WHERE NOT EXISTS (
                SELECT 1 FROM observed AS expected
                WHERE expected.code = head.locale AND expected.revision_id = head.published_revision_id
            ) OR NOT EXISTS (
                SELECT 1 FROM public.post_slugs AS route
                WHERE route.post_id = post.id AND route.locale = head.locale
                    AND route.is_published AND route.normalized_slug = head.slug
            )
        )
), withdrawn AS (
    UPDATE public.post_translations AS translation
    SET published_revision_id = NULL, withdrawn_revision_id = head.published_revision_id,
        withdrawal_id = matched_post.withdrawal_id, wide_withdrawal_id = matched_post.withdrawal_id
    FROM matched_post, published_heads AS head
    WHERE translation.post_id = matched_post.id AND translation.locale = head.locale
        AND translation.published_revision_id = head.published_revision_id
    RETURNING translation.post_id, translation.locale, translation.withdrawn_revision_id,
        translation.withdrawal_id, head.slug
), retained AS (
    UPDATE public.post_slugs AS route
    SET is_published = false, is_retained = true
    FROM withdrawn
    WHERE route.post_id = withdrawn.post_id AND route.locale = withdrawn.locale AND route.normalized_slug = withdrawn.slug
    RETURNING route.post_id, route.locale
), removed_search AS (
    DELETE FROM public.search_documents AS document USING matched_post
    WHERE document.subject_kind = 1 AND document.subject_id = matched_post.id
), updated_post AS (
    UPDATE public.posts AS post
    SET updated_at = GREATEST(post.updated_at, statement_timestamp())
    FROM matched_post WHERE post.id = matched_post.id
    RETURNING post.id, post.first_published_at
)
SELECT withdrawn.locale, withdrawn.withdrawn_revision_id, withdrawn.withdrawal_id, updated_post.first_published_at
FROM withdrawn JOIN retained USING (post_id, locale) JOIN updated_post ON updated_post.id = withdrawn.post_id
ORDER BY withdrawn.locale COLLATE "C";

-- name: LockLivePostForEditorialWrite :one
SELECT id FROM public.posts WHERE id = sqlc.arg(post_id) AND deleted_at IS NULL FOR UPDATE;

-- name: InsertPostWideUnpublishReceipt :exec
INSERT INTO public.post_wide_unpublish_receipts (
    post_id, withdrawal_id, actor_id, command_id, request_hash, shared_revision_id, first_published_at,
    locale_count, request_id
) VALUES (
    sqlc.arg(post_id), sqlc.arg(withdrawal_id), sqlc.arg(actor_id), sqlc.arg(command_id), sqlc.arg(request_hash),
        sqlc.arg(shared_revision_id), sqlc.arg(first_published_at),
    (SELECT count(*)::smallint FROM public.post_translations AS head
     WHERE head.post_id = sqlc.arg(post_id) AND head.wide_withdrawal_id = sqlc.arg(withdrawal_id)),
    sqlc.arg(request_id)
);

-- name: InsertPostWideUnpublishReceiptLocales :execrows
INSERT INTO public.post_wide_unpublish_receipt_locales (post_id, withdrawal_id, locale, locale_revision_id)
SELECT head.post_id, head.wide_withdrawal_id, head.locale, head.withdrawn_revision_id
FROM public.post_translations AS head
WHERE head.post_id = sqlc.arg(post_id)::uuid AND head.wide_withdrawal_id = sqlc.arg(withdrawal_id)::uuid;

-- name: ReadPostWideUnpublishReceipt :many
SELECT receipt.post_id, receipt.shared_revision_id, receipt.first_published_at, receipt.locale_count,
    receipt.request_hash, item.locale, item.locale_revision_id
FROM public.post_wide_unpublish_receipts AS receipt
JOIN public.post_wide_unpublish_receipt_locales AS item USING (post_id, withdrawal_id)
WHERE receipt.actor_id = sqlc.arg(actor_id) AND receipt.command_id = sqlc.arg(command_id)
ORDER BY item.locale COLLATE "C";

-- name: ReadPostPublication :many
SELECT post.published_global_revision_id AS shared_revision_id, head.locale,
    head.published_revision_id AS locale_revision_id, registry.enabled
FROM public.posts AS post
JOIN public.post_translations AS head ON head.post_id = post.id
JOIN public.locales AS registry ON registry.code = head.locale
WHERE post.id = sqlc.arg(post_id) AND post.deleted_at IS NULL
    AND post.published_global_revision_id IS NOT NULL AND head.published_revision_id IS NOT NULL
ORDER BY head.locale COLLATE "C";
