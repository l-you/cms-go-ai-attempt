-- name: TagsListAvailableByPostType
SELECT DISTINCT
  t.id,
  t.name,
  tl.title
FROM tags t
JOIN tags_locales tl
  ON tl._parent_id = t.id
 AND tl._locale = ?
JOIN micro_posts_rels mpr
  ON mpr.tags_id = t.id
JOIN micro_posts mp
  ON mp.id = mpr.parent_id
JOIN micro_posts_locales mpl
  ON mpl._parent_id = mp.id
 AND mpl._locale = ?
WHERE mp._status = 'published'
  AND (? = '' OR CAST(mpl.post_type AS text) = ?)
ORDER BY tl.title ASC;
