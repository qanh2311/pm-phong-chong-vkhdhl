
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