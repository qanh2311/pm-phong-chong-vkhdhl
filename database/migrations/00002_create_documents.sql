
-- +goose Up

CREATE TABLE documents (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    document_type_id BIGINT NOT NULL,

    title VARCHAR(255) NOT NULL,
    description TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_document_type
        FOREIGN KEY (document_type_id)
        REFERENCES document_types(id)
        ON DELETE RESTRICT,

    CONSTRAINT chk_document_title
        CHECK (LENGTH(TRIM(title)) >= 2)
);

-- +goose Down

DROP TABLE documents;
