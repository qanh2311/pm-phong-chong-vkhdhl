
-- name: ListDocumentTypes :many
SELECT id, name, description, created_at
FROM document_types
WHERE deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY name ASC, id ASC;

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

