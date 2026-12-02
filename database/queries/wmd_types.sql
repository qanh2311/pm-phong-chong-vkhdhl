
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
  AND (
      sqlc.arg(search)::text = ''
      OR wt.code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR wt.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(wt.other_names, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR wg.name ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(group_id)::bigint = 0
      OR wt.group_id = sqlc.arg(group_id)::bigint
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND wt.is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND wt.is_active = FALSE)
  )
ORDER BY wt.id ASC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountWMDTypes :one
SELECT COUNT(*)::bigint
FROM wmd_type AS wt
JOIN wmd_group AS wg ON wt.group_id = wg.id
WHERE wt.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR wt.code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR wt.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(wt.other_names, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR wg.name ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(group_id)::bigint = 0
      OR wt.group_id = sqlc.arg(group_id)::bigint
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND wt.is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND wt.is_active = FALSE)
  );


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
    (
        SELECT count(*)
        FROM document_wmd_type AS dwt
        JOIN documents AS d ON d.id = dwt.document_id
        WHERE dwt.wmd_type_id = $1
          AND d.deleted_at IS NULL
    ) +
    (
        SELECT count(*)
        FROM dual_use_good_wmd_type AS duw
        JOIN dual_use_good AS g ON g.id = duw.dual_use_good_id
        WHERE duw.wmd_type_id = $1
          AND g.is_active = TRUE
          AND g.deleted_at IS NULL
    )
)::bigint;

-- name: DeleteWMDType :execrows
UPDATE wmd_type
SET
    deleted_at = NOW(),
    updated_at = NOW()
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