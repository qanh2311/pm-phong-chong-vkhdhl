
-- ==========================================
-- LEGAL DOCUMENT FILES
-- Quản lý tệp đính kèm văn bản pháp luật
-- ==========================================

-- name: ListLegalDocumentFiles :many
SELECT
    id,
    legal_document_id,
    original_name,
    mime_type,
    size_bytes,
    status,
    replaces_file_id,
    uploaded_by,
    created_at
FROM legal_document_file
WHERE legal_document_id = sqlc.arg(legal_document_id)::bigint
  AND status = 'active'
ORDER BY id DESC;

-- name: GetLegalDocumentForFile :one
SELECT id
FROM legal_document
WHERE id = sqlc.arg(legal_document_id)::bigint
  AND deleted_at IS NULL;

-- name: CreateLegalDocumentFile :one
INSERT INTO legal_document_file (
    legal_document_id,
    original_name,
    storage_path,
    mime_type,
    size_bytes,
    uploaded_by
)
VALUES (
    sqlc.arg(legal_document_id)::bigint,
    sqlc.arg(original_name)::varchar,
    sqlc.arg(storage_path)::text,
    sqlc.arg(mime_type)::varchar,
    sqlc.arg(size_bytes)::bigint,
    sqlc.narg(uploaded_by)::bigint
)
RETURNING
    id,
    legal_document_id,
    original_name,
    mime_type,
    size_bytes,
    status,
    replaces_file_id,
    uploaded_by,
    created_at;

-- name: GetLegalDocumentFileByID :one
SELECT
    id,
    legal_document_id,
    original_name,
    storage_path,
    mime_type,
    size_bytes,
    status,
    replaces_file_id,
    uploaded_by,
    created_at
FROM legal_document_file
WHERE id = sqlc.arg(id)::bigint
  AND status = 'active';

-- name: DeleteLegalDocumentFile :execrows
UPDATE legal_document_file
SET status = 'deleted'
WHERE id = sqlc.arg(id)::bigint
  AND status = 'active';

-- name: MarkLegalDocumentFileReplaced :execrows
UPDATE legal_document_file
SET status = 'replaced'
WHERE id = sqlc.arg(id)::bigint
  AND status = 'active';
