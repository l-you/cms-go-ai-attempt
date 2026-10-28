-- name: FindUserByIdentity :one
SELECT id, ory_identity_id, email, user_role, active
FROM public.cms_users
WHERE ory_identity_id = $1;
