-- name: ListCountries :many
SELECT
    id,
    code,
    name,
    name_en,
    is_active
FROM country
WHERE deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(name_en, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (
          sqlc.arg(status)::text = 'active'
          AND is_active = TRUE
      )
      OR (
          sqlc.arg(status)::text = 'inactive'
          AND is_active = FALSE
      )
  )
ORDER BY id DESC;


-- name: GetCountryByID :one
SELECT
    id,
    code,
    name,
    name_en,
    is_active
FROM country
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
LIMIT 1;