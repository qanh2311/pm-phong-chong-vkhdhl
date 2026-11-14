
-- name: ListDocuments :many
SELECT id, document_type_id, title, description
FROM documents
ORDER BY id DESC;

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
