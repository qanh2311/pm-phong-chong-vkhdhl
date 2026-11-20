
-- ==========================================
-- UC2: LẤY DANH SÁCH CÁC LOẠI VKHDHL
-- ==========================================

-- name: ListWMDTypes :many
SELECT
    wt.id,
    wt.group_id,
    wg.name AS group_name,
    wt.code,
    wt.name,
    wt.other_names,
    wt.info,
    wt.characteristics,
    wt.is_active,
    wt.created_at,
    wt.updated_at,
    wt.deleted_at
FROM wmd_type AS wt
JOIN wmd_group AS wg
    ON wt.group_id = wg.id
WHERE wt.deleted_at IS NULL
ORDER BY wt.id ASC;


-- ==========================================
-- UC2: THÊM LOẠI VKHDHL
-- ==========================================

-- name: CreateWMDType :one
INSERT INTO wmd_type (
    group_id,
    code,
    name,
    other_names,
    info,
    characteristics,
    is_active
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
)
RETURNING *;

-- name: GetWMDTypeForUpdate :one
SELECT id, group_id, is_active
FROM wmd_type
WHERE id = $1
  AND deleted_at IS NULL
FOR UPDATE;

-- name: CountWMDTypeReferences :one
SELECT (
    (SELECT count(*) FROM document_wmd_type AS dwt WHERE dwt.wmd_type_id = $1) +
    (SELECT count(*) FROM dual_use_good_wmd_type AS duw WHERE duw.wmd_type_id = $1)
)::bigint;

-- name: DeleteWMDType :execrows
DELETE FROM wmd_type
WHERE id = $1
  AND deleted_at IS NULL;

-- ==========================================
-- UC2: CẬP NHẬT LOẠI VKHDHL
-- ==========================================

-- name: UpdateWMDType :one
UPDATE wmd_type
SET
    group_id = $2,
    code = $3,
    name = $4,
    other_names = $5,
    info = $6,
    characteristics = $7,
    is_active = $8,
    updated_at = NOW()
WHERE id = $1
  AND deleted_at IS NULL
RETURNING *;