
-- ==========================================
-- UC1: LẤY DANH SÁCH NHÓM PHÂN LOẠI VKHDHL
-- ==========================================

-- name: ListWMDGroups :many
SELECT
    id,
    code,
    name,
    description,
    sort_order,
    is_active,
    created_at,
    updated_at,
    deleted_at
FROM wmd_group
WHERE deleted_at IS NULL
ORDER BY sort_order ASC, id ASC;

-- name: GetWMDGroupForUpdate :one
SELECT
    id,
    code,
    name,
    description,
    sort_order,
    is_active,
    created_at,
    updated_at,
    deleted_at
FROM wmd_group
WHERE id = $1
  AND deleted_at IS NULL
FOR UPDATE;

-- name: CountActiveWMDTypes :one
SELECT count(*)::bigint
FROM wmd_type
WHERE group_id = $1
  AND is_active = TRUE
  AND deleted_at IS NULL;

-- name: CountWMDTypes :one
SELECT count(*)::bigint
FROM wmd_type
WHERE group_id = $1;

-- ==========================================
-- UC1: THÊM NHÓM PHÂN LOẠI VKHDHL
-- ==========================================

-- name: CreateWMDGroup :one
INSERT INTO wmd_group (
    code,
    name,
    description,
    sort_order,
    is_active
)
VALUES (
    sqlc.arg(code),
    sqlc.arg(name),
    sqlc.narg(description),
    sqlc.arg(sort_order),
    sqlc.arg(is_active)
)
RETURNING
    id,
    code,
    name,
    description,
    sort_order,
    is_active,
    created_at,
    updated_at,
    deleted_at;

-- name: DeleteWMDGroup :execrows
DELETE FROM wmd_group
WHERE id = $1
  AND deleted_at IS NULL;


-- ==========================================
-- UC1: CẬP NHẬT NHÓM PHÂN LOẠI VKHDHL
-- ==========================================

-- name: UpdateWMDGroup :one
UPDATE wmd_group
SET
    code = sqlc.arg(code),
    name = sqlc.arg(name),
    description = sqlc.narg(description),
    sort_order = sqlc.arg(sort_order),
    is_active = sqlc.arg(is_active),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING
    id,
    code,
    name,
    description,
    sort_order,
    is_active,
    created_at,
    updated_at,
    deleted_at;


