
-- name: ListDocuments :many
SELECT id, document_type_id, title, description
FROM documents
WHERE deleted_at IS NULL
AND (
    sqlc.arg(search)::text = ''
    OR title ILIKE '%' || sqlc.arg(search)::text || '%'
    OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
)
AND (
    sqlc.arg(document_type_id)::bigint = 0
    OR document_type_id = sqlc.arg(document_type_id)::bigint
)
ORDER BY id DESC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountDocuments :one
SELECT COUNT(*)::bigint
FROM documents
WHERE deleted_at IS NULL
AND (
    sqlc.arg(search)::text = ''
    OR title ILIKE '%' || sqlc.arg(search)::text || '%'
    OR COALESCE(description, '') ILIKE '%' || sqlc.arg(search)::text || '%'
)
AND (
    sqlc.arg(document_type_id)::bigint = 0
    OR document_type_id = sqlc.arg(document_type_id)::bigint
);

-- name: SoftDeleteDocument :execrows
UPDATE documents
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
  AND deleted_at IS NULL;

-- name: CreateDocument :one
INSERT INTO documents (
    document_type_id,
    title,
    description
)
VALUES (
    sqlc.arg(document_type_id),
    sqlc.arg(title),
    sqlc.narg(description)
)
RETURNING id, document_type_id, title, description;
