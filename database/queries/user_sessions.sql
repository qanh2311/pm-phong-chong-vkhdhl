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


-- name: GetActiveUserSession :one
SELECT
    s.id AS session_id,
    s.user_id,
    u.must_change_password
FROM user_sessions AS s
JOIN users AS u
    ON u.id = s.user_id
WHERE s.id = sqlc.arg(session_id)
  AND s.user_id = sqlc.arg(user_id)
  AND s.revoked_at IS NULL
  AND s.expires_at > NOW()
  AND u.status = 'active'
  AND u.deleted_at IS NULL
LIMIT 1;

-- name: RotateUserSessionRefreshToken :one
UPDATE user_sessions AS s
SET refresh_token_hash = sqlc.arg(new_token_hash)::varchar
WHERE s.refresh_token_hash = sqlc.arg(old_token_hash)::varchar
  AND s.revoked_at IS NULL
  AND s.expires_at > NOW()
  AND EXISTS (
      SELECT 1
      FROM users AS u
      WHERE u.id = s.user_id
        AND u.status = 'active'
        AND u.deleted_at IS NULL
  )
RETURNING
    s.id,
    s.user_id,
    s.expires_at;


-- name: RevokeUserSessionByRefreshHash :execrows
UPDATE user_sessions
SET revoked_at = NOW()
WHERE refresh_token_hash = sqlc.arg(token_hash)::varchar
  AND revoked_at IS NULL;