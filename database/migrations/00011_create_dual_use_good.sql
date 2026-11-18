-- +goose Up

-- UC6: Quản lý, tra cứu hàng hóa lưỡng dụng
CREATE TABLE dual_use_good (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Khóa ngoại liên kết với UC5
    group_id BIGINT NOT NULL
        REFERENCES dual_use_group(id) ON DELETE RESTRICT,

    -- Thông tin cơ bản
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    other_names VARCHAR(500),
    hs_code VARCHAR(20),

    -- Thông tin mô tả
    description TEXT,
    specifications TEXT,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    updated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_dual_use_good_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_dual_use_good_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

CREATE UNIQUE INDEX uq_dual_use_good_code
ON dual_use_good (code)
WHERE deleted_at IS NULL;

CREATE INDEX ix_dual_use_good_group
ON dual_use_good (group_id);

-- Tra cứu theo mã HS
CREATE INDEX ix_dual_use_good_hs_code
ON dual_use_good (hs_code)
WHERE deleted_at IS NULL;


-- Hàng hóa lưỡng dụng <-> Loại VKHDHL có thể liên quan (n-n)
CREATE TABLE dual_use_good_wmd_type (
    dual_use_good_id BIGINT NOT NULL
        REFERENCES dual_use_good(id) ON DELETE CASCADE,

    wmd_type_id BIGINT NOT NULL
        REFERENCES wmd_type(id) ON DELETE RESTRICT,

    PRIMARY KEY (dual_use_good_id, wmd_type_id)
);

CREATE INDEX ix_dual_use_good_wmd_type_wmd
ON dual_use_good_wmd_type (wmd_type_id);

-- +goose Down

DROP TABLE dual_use_good_wmd_type;
DROP TABLE dual_use_good;
