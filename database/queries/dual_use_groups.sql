-- name: ListDualUseGroups :many
SELECT * FROM dual_use_group
WHERE deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND is_active = FALSE)
  )
ORDER BY id ASC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountDualUseGroups :one
SELECT COUNT(*)::bigint
FROM dual_use_group
WHERE deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND is_active = FALSE)
  );


-- name: GetDualUseGroup :one
SELECT * FROM dual_use_group
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetDualUseGroupForUpdate :one
SELECT * FROM dual_use_group
WHERE id = $1 AND deleted_at IS NULL
FOR UPDATE;

-- name: CountActiveDualUseGoods :one
SELECT count(*)::bigint
FROM dual_use_good
WHERE group_id = $1
  AND is_active = TRUE
  AND deleted_at IS NULL;


-- name: CreateDualUseGroup :one
INSERT INTO dual_use_group (
    code, name, description, is_active
)
VALUES ($1, $2, $3, $4)
RETURNING *;


-- name: UpdateDualUseGroup :one
UPDATE dual_use_group
SET
    code = $2,
    name = $3,
    description = $4,
    is_active = $5,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- delete

-- name: DeleteDualUseGroup :execrows
UPDATE dual_use_group
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND deleted_at IS NULL;