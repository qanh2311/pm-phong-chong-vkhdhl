
-- ==========================================
-- LEGAL DOCUMENT TYPES
-- ==========================================

-- name: ListLegalDocTypes :many
SELECT
    id,
    code,
    name,
    description,
    is_active,
    created_at,
    updated_at
FROM legal_doc_type
WHERE deleted_at IS NULL
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND is_active = FALSE)
  )
  AND (
      sqlc.arg(search)::text = ''
      OR code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY name ASC, id ASC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountLegalDocTypes :one
SELECT COUNT(*)::bigint
FROM legal_doc_type
WHERE deleted_at IS NULL
  AND (
      sqlc.arg(status)::text = 'all'
      OR (sqlc.arg(status)::text = 'active' AND is_active = TRUE)
      OR (sqlc.arg(status)::text = 'inactive' AND is_active = FALSE)
  )
  AND (
      sqlc.arg(search)::text = ''
      OR code ILIKE '%' || sqlc.arg(search)::text || '%'
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  );


-- name: GetLegalDocType :one
SELECT
    id,
    code,
    name,
    description,
    is_active,
    created_at,
    updated_at
FROM legal_doc_type
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL;


-- name: CreateLegalDocType :one
INSERT INTO legal_doc_type (
    code,
    name,
    description,
    is_active
)
VALUES (
    sqlc.arg(code),
    sqlc.arg(name),
    sqlc.narg(description),
    sqlc.arg(is_active)
)
RETURNING
    id,
    code,
    name,
    description,
    is_active,
    created_at,
    updated_at;


-- name: UpdateLegalDocType :one
UPDATE legal_doc_type
SET
    code = sqlc.arg(code),
    name = sqlc.arg(name),
    description = sqlc.narg(description),
    is_active = sqlc.arg(is_active),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING
    id,
    code,
    name,
    description,
    is_active,
    created_at,
    updated_at;


-- name: GetLegalDocTypeForUpdate :one
SELECT id
FROM legal_doc_type
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL
FOR UPDATE;


-- name: CountActiveLegalDocumentsByType :one
SELECT COUNT(*)::bigint
FROM legal_document
WHERE legal_doc_type_id = sqlc.arg(id)
  AND deleted_at IS NULL;


-- name: SoftDeleteLegalDocType :execrows
UPDATE legal_doc_type
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL;
