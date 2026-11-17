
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
