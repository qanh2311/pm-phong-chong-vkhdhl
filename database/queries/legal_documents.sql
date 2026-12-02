
-- ==========================================
-- LEGAL DOCUMENTS
-- UC09 - QUẢN LÝ VĂN BẢN PHÁP LUẬT
-- ==========================================

-- name: ListLegalDocuments :many
SELECT
    ld.id,
    ld.scope,
    ld.legal_doc_type_id,
    ldt.name AS legal_doc_type_name,
    ld.issuing_authority_id,
    ia.name AS issuing_authority_name,
    ld.country_id,
    c.name AS country_name,
    ld.document_number,
    ld.title,
    ld.summary,
    ld.issued_date,
    ld.effective_date,
    ld.expiry_date,
    ld.status,
    ld.created_at,
    ld.updated_at
FROM legal_document ld
JOIN legal_doc_type ldt
    ON ldt.id = ld.legal_doc_type_id
   AND ldt.deleted_at IS NULL
LEFT JOIN issuing_authority ia
    ON ia.id = ld.issuing_authority_id
   AND ia.deleted_at IS NULL
LEFT JOIN country c
    ON c.id = ld.country_id
   AND c.deleted_at IS NULL
WHERE ld.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR COALESCE(ld.document_number, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR ld.title ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(ld.summary, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR ldt.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(ia.name, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(c.name, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(scope)::text = 'all'
      OR ld.scope = sqlc.arg(scope)::text
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR ld.status = sqlc.arg(status)::text
  )
  AND (
      sqlc.arg(legal_doc_type_id)::bigint = 0
      OR ld.legal_doc_type_id = sqlc.arg(legal_doc_type_id)::bigint
  )
  AND (
      sqlc.arg(issuing_authority_id)::bigint = 0
      OR ld.issuing_authority_id = sqlc.arg(issuing_authority_id)::bigint
  )
  AND (
      sqlc.arg(country_id)::bigint = 0
      OR ld.country_id = sqlc.arg(country_id)::bigint
  )
ORDER BY ld.issued_date DESC NULLS LAST, ld.id DESC
LIMIT NULLIF(sqlc.arg(page_size)::int, 0)
OFFSET sqlc.arg(row_offset)::int;

-- name: CountLegalDocuments :one
SELECT COUNT(*)::bigint
FROM legal_document ld
JOIN legal_doc_type ldt
    ON ldt.id = ld.legal_doc_type_id
   AND ldt.deleted_at IS NULL
LEFT JOIN issuing_authority ia
    ON ia.id = ld.issuing_authority_id
   AND ia.deleted_at IS NULL
LEFT JOIN country c
    ON c.id = ld.country_id
   AND c.deleted_at IS NULL
WHERE ld.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR COALESCE(ld.document_number, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR ld.title ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(ld.summary, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR ldt.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(ia.name, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(c.name, '') ILIKE '%' || sqlc.arg(search)::text || '%'
  )
  AND (
      sqlc.arg(scope)::text = 'all'
      OR ld.scope = sqlc.arg(scope)::text
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR ld.status = sqlc.arg(status)::text
  )
  AND (
      sqlc.arg(legal_doc_type_id)::bigint = 0
      OR ld.legal_doc_type_id = sqlc.arg(legal_doc_type_id)::bigint
  )
  AND (
      sqlc.arg(issuing_authority_id)::bigint = 0
      OR ld.issuing_authority_id = sqlc.arg(issuing_authority_id)::bigint
  )
  AND (
      sqlc.arg(country_id)::bigint = 0
      OR ld.country_id = sqlc.arg(country_id)::bigint
  );


-- name: GetLegalDocumentByID :one
SELECT
    ld.id,
    ld.scope,
    ld.legal_doc_type_id,
    ldt.name AS legal_doc_type_name,
    ld.issuing_authority_id,
    ia.name AS issuing_authority_name,
    ld.country_id,
    c.name AS country_name,
    ld.document_number,
    ld.title,
    ld.summary,
    ld.issued_date,
    ld.effective_date,
    ld.expiry_date,
    ld.status,
    ld.created_at,
    ld.updated_at
FROM legal_document ld
JOIN legal_doc_type ldt
    ON ldt.id = ld.legal_doc_type_id
   AND ldt.deleted_at IS NULL
LEFT JOIN issuing_authority ia
    ON ia.id = ld.issuing_authority_id
   AND ia.deleted_at IS NULL
LEFT JOIN country c
    ON c.id = ld.country_id
   AND c.deleted_at IS NULL
WHERE ld.id = sqlc.arg(id)::bigint
  AND ld.deleted_at IS NULL;


-- name: GetLegalDocumentForUpdate :one
SELECT id
FROM legal_document
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
FOR UPDATE;


-- name: LockLegalDocTypeForDocument :one
SELECT id
FROM legal_doc_type
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
FOR SHARE;


-- name: LockIssuingAuthorityForDocument :one
SELECT id
FROM issuing_authority
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
FOR SHARE;


-- name: LockCountryForLegalDocument :one
SELECT id
FROM country
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
FOR SHARE;


-- name: CreateLegalDocument :one
INSERT INTO legal_document (
    scope,
    legal_doc_type_id,
    issuing_authority_id,
    country_id,
    document_number,
    title,
    summary,
    issued_date,
    effective_date,
    expiry_date,
    status,
    created_by
)
VALUES (
    sqlc.arg(scope)::text,
    sqlc.arg(legal_doc_type_id)::bigint,
    sqlc.narg(issuing_authority_id)::bigint,
    sqlc.narg(country_id)::bigint,
    sqlc.narg(document_number)::text,
    sqlc.arg(title)::text,
    sqlc.narg(summary)::text,
    sqlc.narg(issued_date)::date,
    sqlc.narg(effective_date)::date,
    sqlc.narg(expiry_date)::date,
    sqlc.arg(status)::text,
    sqlc.narg(created_by)::bigint
)
RETURNING id;


-- name: UpdateLegalDocument :one
UPDATE legal_document
SET
    scope = sqlc.arg(scope)::text,
    legal_doc_type_id = sqlc.arg(legal_doc_type_id)::bigint,
    issuing_authority_id = sqlc.narg(issuing_authority_id)::bigint,
    country_id = sqlc.narg(country_id)::bigint,
    document_number = sqlc.narg(document_number)::text,
    title = sqlc.arg(title)::text,
    summary = sqlc.narg(summary)::text,
    issued_date = sqlc.narg(issued_date)::date,
    effective_date = sqlc.narg(effective_date)::date,
    expiry_date = sqlc.narg(expiry_date)::date,
    status = sqlc.arg(status)::text,
    updated_by = sqlc.narg(updated_by)::bigint,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
RETURNING id;


-- name: SoftDeleteLegalDocument :execrows
UPDATE legal_document
SET
    deleted_at = NOW(),
    updated_at = NOW(),
    updated_by = sqlc.narg(updated_by)::bigint
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL;
