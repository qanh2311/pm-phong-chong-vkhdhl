-- +goose Up

-- UC15: Quản lý, tra cứu văn bản pháp luật
CREATE TABLE legal_document (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Phạm vi văn bản:
    --   domestic        : văn bản pháp luật trong nước
    --   international   : điều ước, văn bản pháp luật quốc tế
    --   unsc_resolution : Nghị quyết của Hội đồng Bảo an Liên hợp quốc
    --   foreign         : văn bản pháp luật của quốc gia khác
    scope VARCHAR(20) NOT NULL
        CHECK (scope IN ('domestic', 'international', 'unsc_resolution', 'foreign')),

    legal_doc_type_id BIGINT NOT NULL
        REFERENCES legal_doc_type(id) ON DELETE RESTRICT,

    issuing_authority_id BIGINT
        REFERENCES issuing_authority(id) ON DELETE RESTRICT,

    -- Bắt buộc khi scope = 'foreign'
    country_id BIGINT
        REFERENCES country(id) ON DELETE RESTRICT,

    -- Thông tin văn bản
    document_number VARCHAR(100),
    title VARCHAR(500) NOT NULL,
    summary TEXT,

    issued_date DATE,
    effective_date DATE,
    expiry_date DATE,

    status VARCHAR(20) NOT NULL DEFAULT 'effective'
        CHECK (status IN ('effective', 'expired', 'repealed')),

    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    updated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_legal_document_title
        CHECK (LENGTH(TRIM(title)) >= 2),

    CONSTRAINT chk_legal_document_foreign_country
        CHECK (scope <> 'foreign' OR country_id IS NOT NULL),

    CONSTRAINT chk_legal_document_dates
        CHECK (expiry_date IS NULL OR effective_date IS NULL OR expiry_date >= effective_date)
);

-- Không trùng số hiệu trong cùng loại văn bản + cơ quan ban hành
CREATE UNIQUE INDEX uq_legal_document_number
ON legal_document (legal_doc_type_id, COALESCE(issuing_authority_id, 0), document_number)
WHERE deleted_at IS NULL AND document_number IS NOT NULL;

-- Các index phục vụ tra cứu
CREATE INDEX ix_legal_document_scope
ON legal_document (scope)
WHERE deleted_at IS NULL;

CREATE INDEX ix_legal_document_type
ON legal_document (legal_doc_type_id);

CREATE INDEX ix_legal_document_authority
ON legal_document (issuing_authority_id);

CREATE INDEX ix_legal_document_country
ON legal_document (country_id);

CREATE INDEX ix_legal_document_issued_date
ON legal_document (issued_date DESC);


-- Tệp đính kèm của văn bản (cùng mô hình với document_files)
CREATE TABLE legal_document_file (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    legal_document_id BIGINT NOT NULL
        REFERENCES legal_document(id),

    original_name VARCHAR(255) NOT NULL,
    storage_path TEXT NOT NULL UNIQUE,
    mime_type VARCHAR(100) NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),

    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'replaced', 'deleted')),

    replaces_file_id BIGINT
        REFERENCES legal_document_file(id),

    uploaded_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX ix_legal_document_file_document
ON legal_document_file (legal_document_id);

-- +goose Down

DROP TABLE legal_document_file;
DROP TABLE legal_document;
