
-- name: ListDualUseGoods :many
SELECT
    g.id,
    g.group_id,
    gr.name AS group_name,
    g.code,
    g.name,
    g.other_names,
    g.hs_code,
    g.description,
    g.specifications,
    g.is_active,
    g.created_at,
    g.updated_at
FROM dual_use_good AS g
JOIN dual_use_group AS gr
    ON g.group_id = gr.id
WHERE g.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR g.code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR g.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(g.other_names, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(g.hs_code, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(group_id)::bigint = 0
      OR g.group_id = sqlc.arg(group_id)::bigint
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND g.is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND g.is_active = FALSE)
  )
ORDER BY g.id ASC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountDualUseGoods :one
SELECT COUNT(*)::bigint
FROM dual_use_good AS g
JOIN dual_use_group AS gr ON g.group_id = gr.id
WHERE g.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR g.code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR g.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(g.other_names, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(g.hs_code, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(group_id)::bigint = 0
      OR g.group_id = sqlc.arg(group_id)::bigint
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND g.is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND g.is_active = FALSE)
  );

-- name: CountDualUseGoodStatuses :one
SELECT
    COUNT(*) FILTER (WHERE is_active)::bigint AS active_count,
    COUNT(*) FILTER (WHERE NOT is_active)::bigint AS inactive_count
FROM dual_use_good
WHERE deleted_at IS NULL;


-- name: CreateDualUseGood :one
INSERT INTO dual_use_good (
    group_id,
    code,
    name,
    other_names,
    hs_code,
    description,
    specifications,
    is_active
)
VALUES (
    $1, $2, $3, $4,
    $5, $6, $7, $8
)
RETURNING *;

-- name: GetDualUseGoodForUpdate :one
SELECT id, group_id, is_active
FROM dual_use_good
WHERE id = $1
  AND deleted_at IS NULL
FOR UPDATE;

-- name: UpdateDualUseGood :one
UPDATE dual_use_good
SET
    group_id = $2,
    code = $3,
    name = $4,
    other_names = $5,
    hs_code = $6,
    description = $7,
    specifications = $8,
    is_active = $9,
    updated_at = NOW()
WHERE id = $1
  AND deleted_at IS NULL
RETURNING *;



-- name: DeleteDualUseGood :execrows
UPDATE dual_use_good
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND deleted_at IS NULL;
