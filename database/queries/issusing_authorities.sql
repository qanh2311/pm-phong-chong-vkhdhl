
-- ==========================================
-- ISSUING AUTHORITIES
-- ==========================================

-- name: ListIssuingAuthorities :many
SELECT
    ia.id,
    ia.country_id,
    c.name AS country_name,
    ia.code,
    ia.name,
    ia.description,
    ia.is_active,
    ia.created_at,
    ia.updated_at
FROM issuing_authority ia
LEFT JOIN country c
    ON c.id = ia.country_id
   AND c.deleted_at IS NULL
WHERE ia.deleted_at IS NULL
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND ia.is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND ia.is_active = FALSE)
  )
  AND (
      sqlc.arg(search)::text = ''
      OR ia.code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR ia.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(ia.description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(c.name, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY ia.name ASC, ia.id ASC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountIssuingAuthorities :one
SELECT COUNT(*)::bigint
FROM issuing_authority ia
LEFT JOIN country c
    ON c.id = ia.country_id
   AND c.deleted_at IS NULL
WHERE ia.deleted_at IS NULL
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND ia.is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND ia.is_active = FALSE)
  )
  AND (
      sqlc.arg(search)::text = ''
      OR ia.code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR ia.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(ia.description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(c.name, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  );


-- name: GetIssuingAuthority :one
SELECT
    ia.id,
    ia.country_id,
    c.name AS country_name,
    ia.code,
    ia.name,
    ia.description,
    ia.is_active,
    ia.created_at,
    ia.updated_at
FROM issuing_authority ia
LEFT JOIN country c
    ON c.id = ia.country_id
   AND c.deleted_at IS NULL
WHERE ia.id = sqlc.arg(id)
  AND ia.deleted_at IS NULL;


-- name: CreateIssuingAuthority :one
INSERT INTO issuing_authority (
    country_id,
    code,
    name,
    description,
    is_active
)
VALUES (
    sqlc.narg(country_id),
    sqlc.arg(code),
    sqlc.arg(name),
    sqlc.narg(description),
    sqlc.arg(is_active)
)
RETURNING
    id,
    country_id,
    code,
    name,
    description,
    is_active,
    created_at,
    updated_at;


-- name: UpdateIssuingAuthority :one
UPDATE issuing_authority
SET
    country_id = sqlc.narg(country_id),
    code = sqlc.arg(code),
    name = sqlc.arg(name),
    description = sqlc.narg(description),
    is_active = sqlc.arg(is_active),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING
    id,
    country_id,
    code,
    name,
    description,
    is_active,
    created_at,
    updated_at;


-- name: GetIssuingAuthorityForUpdate :one
SELECT id
FROM issuing_authority
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL
FOR UPDATE;


-- name: CountActiveLegalDocumentsByAuthority :one
SELECT COUNT(*)::bigint
FROM legal_document
WHERE issuing_authority_id = sqlc.arg(id)
  AND deleted_at IS NULL;


-- name: SoftDeleteIssuingAuthority :execrows
UPDATE issuing_authority
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL;
