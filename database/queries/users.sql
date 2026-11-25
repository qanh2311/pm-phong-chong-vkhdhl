-- name: GetUserByUsername :one
SELECT
    id,
    username,
    password_hash,
    full_name,
    status,
    failed_login_count,
    must_change_password
FROM users
WHERE LOWER(username) = LOWER(sqlc.arg(username))
  AND deleted_at IS NULL
LIMIT 1;

