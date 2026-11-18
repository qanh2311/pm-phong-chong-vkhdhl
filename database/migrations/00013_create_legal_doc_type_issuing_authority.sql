-- +goose Up

-- UC14: Quản lý loại văn bản, cơ quan ban hành

-- Loại văn bản (Luật, Nghị định, Thông tư, Điều ước quốc tế, Nghị quyết ...)
CREATE TABLE legal_doc_type (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_legal_doc_type_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_legal_doc_type_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

CREATE UNIQUE INDEX uq_legal_doc_type_code
ON legal_doc_type (code)
WHERE deleted_at IS NULL;


-- Cơ quan ban hành (Quốc hội, Chính phủ, HĐBA LHQ ...)
CREATE TABLE issuing_authority (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Quốc gia của cơ quan; NULL nếu là tổ chức quốc tế (LHQ, IAEA ...)
    country_id BIGINT
        REFERENCES country(id) ON DELETE RESTRICT,

    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_issuing_authority_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_issuing_authority_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

CREATE UNIQUE INDEX uq_issuing_authority_code
ON issuing_authority (code)
WHERE deleted_at IS NULL;

CREATE INDEX ix_issuing_authority_country
ON issuing_authority (country_id);

-- +goose Down

DROP TABLE issuing_authority;
DROP TABLE legal_doc_type;
