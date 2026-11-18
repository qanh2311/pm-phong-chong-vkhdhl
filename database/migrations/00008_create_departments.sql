-- +goose Up

-- UC30: Quản lý đơn vị, bộ phận (cây đơn vị: parent_id)
CREATE TABLE departments (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    parent_id BIGINT
        REFERENCES departments(id) ON DELETE RESTRICT,

    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,

    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_departments_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_departments_name
        CHECK (LENGTH(TRIM(name)) >= 2),

    CONSTRAINT chk_departments_not_self_parent
        CHECK (parent_id IS NULL OR parent_id <> id)
);

-- Mã đơn vị không trùng khi chưa xóa mềm
CREATE UNIQUE INDEX uq_departments_code
ON departments (code)
WHERE deleted_at IS NULL;

CREATE INDEX ix_departments_parent
ON departments (parent_id);

-- +goose Down

DROP TABLE departments;
