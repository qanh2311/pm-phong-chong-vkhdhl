-- name: CreateUserSession :one
INSERT INTO user_sessions (
    user_id,
    refresh_token_hash,
    expires_at
)
SELECT
    u.id,
    sqlc.arg(refresh_token_hash)::varchar,
    sqlc.arg(expires_at)::timestamptz
FROM users AS u
WHERE u.id = sqlc.arg(user_id)
  AND u.status = 'active'
  AND u.deleted_at IS NULL
RETURNING
    id,
    user_id,
    created_at,
    expires_at;