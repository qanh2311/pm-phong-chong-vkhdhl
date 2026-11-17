
-- +goose Up

-- ==========================================
-- UC2: QUẢN LÝ CÁC LOẠI VKHDHL
-- ==========================================

CREATE TABLE wmd_type (

    -- 1. Khóa chính
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- 2. Khóa ngoại liên kết với UC1
    group_id BIGINT NOT NULL
        REFERENCES wmd_group(id) ON DELETE RESTRICT,

    -- 3. Thông tin cơ bản
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    other_names VARCHAR(500),

    -- 4. Thông tin mô tả
    info TEXT,
    characteristics TEXT,

    -- 5. Trạng thái sử dụng
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    -- 6. Thời gian tạo, sửa, xóa mềm
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    -- 7. Ràng buộc dữ liệu
    CONSTRAINT chk_wmd_type_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_wmd_type_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

-- 8. Mã loại không trùng trong các bản ghi chưa xóa
CREATE UNIQUE INDEX uq_wmd_type_code
ON wmd_type(code)
WHERE deleted_at IS NULL;

-- 9. Index giúp tra cứu theo nhóm
CREATE INDEX ix_wmd_type_group
ON wmd_type(group_id);


-- +goose Down

DROP TABLE wmd_type;
