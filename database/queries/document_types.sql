
-- name: ListDocumentTypes :many
SELECT id, name, description, created_at
FROM document_types
WHERE deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY name ASC, id ASC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountDocumentTypes :one
SELECT COUNT(*)::bigint
FROM document_types
WHERE deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  );

-- name: CreateDocumentType :one
INSERT INTO document_types (name, description)
VALUES ($1, $2)
RETURNING id, name, description, created_at;

-- name: UpdateDocumentType :one
UPDATE document_types
SET
    name = sqlc.arg(name),
    description = sqlc.narg(description)
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL
RETURNING
    id,
    name,
    description,
    created_at;

-- name: GetDocumentTypeForUpdate :one
SELECT id
FROM document_types
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL
FOR UPDATE;

-- name: CountActiveDocumentsByType :one
SELECT count(*)::bigint
FROM documents
WHERE document_type_id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: SoftDeleteDocumentType :execrows
UPDATE document_types
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL;

