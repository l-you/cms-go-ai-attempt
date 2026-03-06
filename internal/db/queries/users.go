package queries

// Code generated placeholder. Replace with humming-cms staticql output.
const UsersGetByID = `
SELECT id, email, name
FROM users
WHERE id = $1
LIMIT 1;
`
