-- +goose Up

-- UC17: Quản lý danh sách cá nhân, tổ chức bị chỉ định
-- liên quan đến phổ biến và tài trợ phổ biến VKHDHL
CREATE TABLE designated_entity (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    entity_type VARCHAR(20) NOT NULL
        CHECK (entity_type IN ('individual', 'organization')),

    -- Liên quan đến: phổ biến / tài trợ phổ biến / cả hai
    activity_type VARCHAR(20) NOT NULL
        CHECK (activity_type IN ('proliferation', 'financing', 'both')),

    name VARCHAR(255) NOT NULL,

    -- Quốc tịch (cá nhân) / quốc gia đăng ký (tổ chức)
    country_id BIGINT
        REFERENCES country(id) ON DELETE RESTRICT,

    -- Căn cứ chỉ định: văn bản pháp luật / Nghị quyết HĐBA LHQ
    legal_document_id BIGINT
        REFERENCES legal_document(id) ON DELETE RESTRICT,

    -- Thông tin nhận dạng
    date_of_birth DATE,                 -- cá nhân
    place_of_birth VARCHAR(255),        -- cá nhân
    identification_no VARCHAR(100),     -- hộ chiếu / CCCD / số đăng ký kinh doanh
    address TEXT,

    -- Thông tin chỉ định
    reason TEXT,
    designated_date DATE,
    delisted_date DATE,

    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'delisted')),

    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    updated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_designated_entity_name
        CHECK (LENGTH(TRIM(name)) >= 2),

    CONSTRAINT chk_designated_entity_delisted
        CHECK (delisted_date IS NULL OR designated_date IS NULL OR delisted_date >= designated_date)
);

CREATE INDEX ix_designated_entity_name
ON designated_entity (LOWER(name));

CREATE INDEX ix_designated_entity_country
ON designated_entity (country_id);

CREATE INDEX ix_designated_entity_legal_document
ON designated_entity (legal_document_id);

CREATE INDEX ix_designated_entity_identification
ON designated_entity (identification_no)
WHERE identification_no IS NOT NULL;


-- Bí danh / tên gọi khác (một đối tượng có thể có nhiều bí danh)
CREATE TABLE designated_entity_alias (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    designated_entity_id BIGINT NOT NULL
        REFERENCES designated_entity(id) ON DELETE CASCADE,

    alias VARCHAR(255) NOT NULL,

    CONSTRAINT chk_designated_entity_alias
        CHECK (LENGTH(TRIM(alias)) >= 1)
);

CREATE INDEX ix_designated_entity_alias_entity
ON designated_entity_alias (designated_entity_id);

CREATE INDEX ix_designated_entity_alias_alias
ON designated_entity_alias (LOWER(alias));

-- +goose Down

DROP TABLE designated_entity_alias;
DROP TABLE designated_entity;
