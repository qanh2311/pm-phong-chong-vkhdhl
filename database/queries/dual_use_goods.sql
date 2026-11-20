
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
ORDER BY g.id ASC;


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

-- name: CountDualUseGoodWMDTypes :one
SELECT count(*)::bigint
FROM dual_use_good_wmd_type
WHERE dual_use_good_id = $1;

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
DELETE FROM dual_use_good AS g
WHERE g.id = $1
  AND g.deleted_at IS NULL;
