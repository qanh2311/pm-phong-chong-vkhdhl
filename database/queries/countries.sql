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


-- name: CreateCountry :one
INSERT INTO country (
    code,
    name,
    name_en,
    is_active
)
VALUES (
    UPPER(TRIM(sqlc.arg(code)::text)),
    TRIM(sqlc.arg(name)::text),
    NULLIF(TRIM(sqlc.narg(name_en)::text), ''),
    sqlc.arg(is_active)::boolean
)
RETURNING
    id,
    code,
    name,
    name_en,
    is_active;


-- name: UpdateCountry :one
UPDATE country
SET
    code = UPPER(TRIM(sqlc.arg(code)::text)),
    name = TRIM(sqlc.arg(name)::text),
    name_en = NULLIF(TRIM(sqlc.narg(name_en)::text), ''),
    is_active = sqlc.arg(is_active)::boolean,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
RETURNING
    id,
    code,
    name,
    name_en,
    is_active;


-- name: SoftDeleteCountry :execrows
UPDATE country
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL;


-- name: CountCountryReferences :one
SELECT (
    (
        SELECT COUNT(*)
        FROM legal_document
        WHERE country_id = sqlc.arg(id)::bigint
          AND deleted_at IS NULL
    )
    +
    (
        SELECT COUNT(*)
        FROM designated_entity
        WHERE country_id = sqlc.arg(id)::bigint
          AND deleted_at IS NULL
    )
)::bigint AS reference_count;