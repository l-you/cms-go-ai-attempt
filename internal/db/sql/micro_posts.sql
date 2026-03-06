-- name: MicroPostsGetBySlug
SELECT
  mp.id,
  mp.slug,
  COALESCE(mpl.title, '') AS title,
  COALESCE(mpl.content, '') AS content,
  CAST(mp._status AS text) AS status
FROM micro_posts mp
JOIN micro_posts_locales mpl
  ON mpl._parent_id = mp.id
 AND mpl._locale = ?
WHERE mp.slug = ?
LIMIT 1;
