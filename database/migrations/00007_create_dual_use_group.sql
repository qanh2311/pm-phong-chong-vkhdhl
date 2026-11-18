-- +goose Up

-- UC5: Quản lý nhóm hàng hóa lưỡng dụng
CREATE TABLE dual_use_group (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Thông tin nhóm
    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Trạng thái
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    -- Thời gian
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    -- Kiểm tra dữ liệu
    CONSTRAINT chk_dual_use_group_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_dual_use_group_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

-- Mã nhóm không được trùng khi chưa xóa mềm
CREATE UNIQUE INDEX uq_dual_use_group_code
ON dual_use_group (code)
WHERE deleted_at IS NULL;


-- +goose Down

DROP TABLE dual_use_group;