
-- +goose Up

-- UC1: Nhóm phân loại VKHDHL
CREATE TABLE wmd_group (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,

    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_wmd_group_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_wmd_group_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

-- Không cho trùng mã nhóm chưa bị xóa mềm
CREATE UNIQUE INDEX uq_wmd_group_code
ON wmd_group(code)
WHERE deleted_at IS NULL;

-- +goose Down

DROP TABLE wmd_group;
