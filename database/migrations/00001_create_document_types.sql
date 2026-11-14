
-- +goose Up

CREATE TABLE document_types (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(150) NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_document_type_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

-- +goose Down
-- name: CreateDocumentType :one
INSERT INTO document_types (name, description)
VALUES ($1, $2)
RETURNING id, name, description, created_at;


DROP TABLE document_types;
