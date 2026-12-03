
-- ==========================================
-- UC10 - DESIGNATED ENTITIES
-- ==========================================

-- name: ListDesignatedEntities :many
SELECT
    de.id,
    de.entity_type,
    de.activity_type,
    de.name,
    de.country_id,
    c.name AS country_name,
    de.legal_document_id,
    ld.title AS legal_document_title,
    de.date_of_birth,
    de.place_of_birth,
    de.identification_type,
    de.identification_no,
    de.address,
    de.reason,
    de.designated_date,
    de.delisted_date,
    de.status,
    de.created_by,
    de.updated_by,
    de.created_at,
    de.updated_at
FROM designated_entity de
LEFT JOIN country c
    ON c.id = de.country_id
   AND c.deleted_at IS NULL
LEFT JOIN legal_document ld
    ON ld.id = de.legal_document_id
   AND ld.deleted_at IS NULL
WHERE de.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR de.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(de.identification_no, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR EXISTS (
          SELECT 1
          FROM designated_entity_alias dea
          WHERE dea.designated_entity_id = de.id
            AND dea.alias ILIKE '%' || sqlc.arg(search)::text || '%'
      )
  )
  AND (
      sqlc.arg(entity_type)::text = 'all'
      OR de.entity_type = sqlc.arg(entity_type)::text
  )
  AND (
      sqlc.arg(activity_type)::text = 'all'
      OR de.activity_type = sqlc.arg(activity_type)::text
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR de.status = sqlc.arg(status)::text
  )
  AND (
      sqlc.arg(country_id)::bigint = 0
      OR de.country_id = sqlc.arg(country_id)::bigint
  )
ORDER BY de.created_at DESC, de.id DESC
LIMIT sqlc.arg(page_size)::int
OFFSET sqlc.arg(row_offset)::int;


-- name: CountDesignatedEntities :one
SELECT COUNT(*)::bigint
FROM designated_entity de
WHERE de.deleted_at IS NULL
  AND (
      sqlc.arg(search)::text = ''
      OR de.name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR COALESCE(de.identification_no, '') ILIKE '%' || sqlc.arg(search)::text || '%'
      OR EXISTS (
          SELECT 1
          FROM designated_entity_alias dea
          WHERE dea.designated_entity_id = de.id
            AND dea.alias ILIKE '%' || sqlc.arg(search)::text || '%'
      )
  )
  AND (
      sqlc.arg(entity_type)::text = 'all'
      OR de.entity_type = sqlc.arg(entity_type)::text
  )
  AND (
      sqlc.arg(activity_type)::text = 'all'
      OR de.activity_type = sqlc.arg(activity_type)::text
  )
  AND (
      sqlc.arg(status)::text = 'all'
      OR de.status = sqlc.arg(status)::text
  )
  AND (
      sqlc.arg(country_id)::bigint = 0
      OR de.country_id = sqlc.arg(country_id)::bigint
  );


-- name: GetDesignatedEntityByID :one
SELECT
    de.*,
    c.name AS country_name,
    ld.title AS legal_document_title
FROM designated_entity de
LEFT JOIN country c
    ON c.id = de.country_id
   AND c.deleted_at IS NULL
LEFT JOIN legal_document ld
    ON ld.id = de.legal_document_id
   AND ld.deleted_at IS NULL
WHERE de.id = sqlc.arg(id)::bigint
  AND de.deleted_at IS NULL;


-- name: GetDesignatedEntityForUpdate :one
SELECT id
FROM designated_entity
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
FOR UPDATE;


-- name: GetDesignatedEntityCountryForShare :one
SELECT id
FROM country
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
FOR SHARE;


-- name: GetDesignatedEntityLegalDocumentForShare :one
SELECT id, status, effective_date, expiry_date
FROM legal_document
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
FOR SHARE;


-- name: HasDuplicateDesignatedEntityIdentification :one
SELECT EXISTS (
    SELECT 1
    FROM designated_entity
    WHERE deleted_at IS NULL
      AND LOWER(identification_type) = LOWER(sqlc.arg(identification_type)::text)
      AND UPPER(REGEXP_REPLACE(identification_no, '[[:space:]]+', '', 'g'))
          = sqlc.arg(normalized_identification_no)::text
      AND id <> sqlc.arg(exclude_id)::bigint
);


-- name: GetDesignatedEntitySoftDuplicates :many
SELECT id, name
FROM designated_entity
WHERE deleted_at IS NULL
  AND id <> sqlc.arg(exclude_id)::bigint
  AND LOWER(REGEXP_REPLACE(TRIM(name), '[[:space:]]+', ' ', 'g'))
      = LOWER(sqlc.arg(normalized_name)::text)
  AND (
      (
          sqlc.arg(entity_type)::text = 'individual'
          AND entity_type = 'individual'
          AND date_of_birth = sqlc.narg(date_of_birth)::date
      )
      OR (
          sqlc.arg(entity_type)::text = 'organization'
          AND entity_type = 'organization'
          AND country_id = sqlc.narg(country_id)::bigint
      )
  )
ORDER BY id
LIMIT 10;


-- name: CreateDesignatedEntity :one
INSERT INTO designated_entity (
    entity_type,
    activity_type,
    name,
    country_id,
    legal_document_id,
    date_of_birth,
    place_of_birth,
    identification_type,
    identification_no,
    address,
    reason,
    designated_date,
    delisted_date,
    status,
    created_by
)
VALUES (
    sqlc.arg(entity_type)::varchar,
    sqlc.arg(activity_type)::varchar,
    sqlc.arg(name)::varchar,
    sqlc.narg(country_id)::bigint,
    sqlc.narg(legal_document_id)::bigint,
    sqlc.narg(date_of_birth)::date,
    sqlc.narg(place_of_birth)::varchar,
    sqlc.narg(identification_type)::varchar,
    sqlc.narg(identification_no)::varchar,
    sqlc.narg(address)::text,
    sqlc.narg(reason)::text,
    sqlc.narg(designated_date)::date,
    sqlc.narg(delisted_date)::date,
    sqlc.arg(status)::varchar,
    sqlc.narg(created_by)::bigint
)
RETURNING *;


-- name: UpdateDesignatedEntity :one
UPDATE designated_entity
SET
    entity_type = sqlc.arg(entity_type)::varchar,
    activity_type = sqlc.arg(activity_type)::varchar,
    name = sqlc.arg(name)::varchar,
    country_id = sqlc.narg(country_id)::bigint,
    legal_document_id = sqlc.narg(legal_document_id)::bigint,
    date_of_birth = sqlc.narg(date_of_birth)::date,
    place_of_birth = sqlc.narg(place_of_birth)::varchar,
    identification_type = sqlc.narg(identification_type)::varchar,
    identification_no = sqlc.narg(identification_no)::varchar,
    address = sqlc.narg(address)::text,
    reason = sqlc.narg(reason)::text,
    designated_date = sqlc.narg(designated_date)::date,
    delisted_date = sqlc.narg(delisted_date)::date,
    status = sqlc.arg(status)::varchar,
    updated_by = sqlc.narg(updated_by)::bigint,
    updated_at = NOW()
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL
RETURNING *;


-- name: SoftDeleteDesignatedEntity :execrows
UPDATE designated_entity
SET
    deleted_at = NOW(),
    updated_at = NOW(),
    updated_by = sqlc.narg(updated_by)::bigint
WHERE id = sqlc.arg(id)::bigint
  AND deleted_at IS NULL;


-- ==========================================
-- DESIGNATED ENTITY ALIASES
-- ==========================================

-- name: ListDesignatedEntityAliases :many
SELECT *
FROM designated_entity_alias
WHERE designated_entity_id = sqlc.arg(designated_entity_id)::bigint
ORDER BY id ASC;


-- name: CreateDesignatedEntityAlias :one
INSERT INTO designated_entity_alias (
    designated_entity_id,
    alias
)
VALUES (
    sqlc.arg(designated_entity_id)::bigint,
    sqlc.arg(alias)::varchar
)
RETURNING *;


-- name: DeleteDesignatedEntityAliases :exec
DELETE FROM designated_entity_alias
WHERE designated_entity_id = sqlc.arg(designated_entity_id)::bigint;
