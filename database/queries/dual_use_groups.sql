-- name: ListDualUseGroups :many
SELECT * FROM dual_use_group
WHERE deleted_at IS NULL
ORDER BY id ASC;


-- name: GetDualUseGroup :one
SELECT * FROM dual_use_group
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetDualUseGroupForUpdate :one
SELECT * FROM dual_use_group
WHERE id = $1 AND deleted_at IS NULL
FOR UPDATE;

-- name: CountDualUseGoods :one
SELECT count(*)::bigint
FROM dual_use_good
WHERE group_id = $1;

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
DELETE FROM dual_use_group AS g
WHERE g.id = $1
  AND g.deleted_at IS NULL;