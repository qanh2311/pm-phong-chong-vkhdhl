-- name: ListCountries :many
SELECT
    c.id,
    c.code,
    c.name,
    c.name_en,
    c.is_active,
    (
        (
            SELECT COUNT(*)
            FROM legal_document ld
            WHERE ld.country_id = c.id
              AND ld.deleted_at IS NULL
        )
        +
        (
            SELECT COUNT(*)
            FROM designated_entity de
            WHERE de.country_id = c.id
              AND de.deleted_at IS NULL
        )
        +
        (
            SELECT COUNT(*)
            FROM issuing_authority ia
            WHERE ia.country_id = c.id
              AND ia.deleted_at IS NULL
        )
    )::bigint AS reference_count
FROM country c
WHERE c.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR c.code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR c.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(c.name_en, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (
          sqlc.arg(status)::text = 'active'
          AND c.is_active = TRUE
      )
      OR (
          sqlc.arg(status)::text = 'inactive'
          AND c.is_active = FALSE
      )
  )
ORDER BY c.id DESC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountCountries :one
SELECT COUNT(*)::bigint
FROM country c
WHERE c.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR c.code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR c.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(c.name_en, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND c.is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND c.is_active = FALSE)
  );


-- name: GetCountryByID :one
SELECT
    c.id,
    c.code,
    c.name,
    c.name_en,
    c.is_active,
    (
        (
            SELECT COUNT(*)
            FROM legal_document ld
            WHERE ld.country_id = c.id
              AND ld.deleted_at IS NULL
        )
        +
        (
            SELECT COUNT(*)
            FROM designated_entity de
            WHERE de.country_id = c.id
              AND de.deleted_at IS NULL
        )
        +
        (
            SELECT COUNT(*)
            FROM issuing_authority ia
            WHERE ia.country_id = c.id
              AND ia.deleted_at IS NULL
        )
    )::bigint AS reference_count
FROM country c
WHERE c.id = sqlc.arg(id)::bigint
  AND c.deleted_at IS NULL
LIMIT 1;


-- name: GetCountryForUpdate :one
SELECT id
FROM country
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
FOR UPDATE;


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
    +
    (
        SELECT COUNT(*)
        FROM issuing_authority
        WHERE country_id = sqlc.arg(id)::bigint
          AND deleted_at IS NULL
    )
)::bigint AS reference_count;