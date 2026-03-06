-- name: UsersGetByID
SELECT id, email, name
FROM users
WHERE id = $1
LIMIT 1;
