-- name: AuthorsGetBySlug
SELECT
  a.id,
  a.slug,
  COALESCE(
    (SELECT al1.name FROM authors_locales al1 WHERE al1._parent_id = a.id AND al1._locale = 'en-US' LIMIT 1),
    (SELECT al2.name FROM authors_locales al2 WHERE al2._parent_id = a.id ORDER BY al2.id LIMIT 1),
    ''
  ) AS name
FROM authors a
WHERE a.slug = ?
LIMIT 1;
