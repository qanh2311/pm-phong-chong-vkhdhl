-- +goose Up

-- UC20: Quản lý vai trò, chọn các quyền cho vai trò

-- Danh mục quyền (hệ thống seed, ví dụ: wmd_group.view, wmd_group.create ...)
CREATE TABLE permissions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    code VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    module VARCHAR(50) NOT NULL,
    description TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_permissions_code
        CHECK (LENGTH(TRIM(code)) >= 2)
);

CREATE INDEX ix_permissions_module
ON permissions (module);


CREATE TABLE roles (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    code VARCHAR(50) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Vai trò hệ thống (không cho xóa / sửa mã)
    is_system BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_roles_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_roles_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

CREATE UNIQUE INDEX uq_roles_code
ON roles (code)
WHERE deleted_at IS NULL;


-- Vai trò <-> Quyền (n-n)
CREATE TABLE role_permissions (
    role_id BIGINT NOT NULL
        REFERENCES roles(id) ON DELETE CASCADE,

    permission_id BIGINT NOT NULL
        REFERENCES permissions(id) ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (role_id, permission_id)
);

CREATE INDEX ix_role_permissions_permission
ON role_permissions (permission_id);

-- +goose Down

DROP TABLE role_permissions;
DROP TABLE roles;
DROP TABLE permissions;
