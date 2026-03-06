-- name: UsersGetByID
SELECT id, email, name
FROM users
WHERE id = ?
LIMIT 1;
