-- +goose Up

-- UC21-26: Người dùng, đăng nhập/đăng xuất, đặt lại & đổi mật khẩu, thông tin cá nhân
CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Đơn vị / bộ phận của người dùng
    department_id BIGINT
        REFERENCES departments(id) ON DELETE RESTRICT,

    -- Tài khoản
    username VARCHAR(100) NOT NULL,
    password_hash TEXT NOT NULL,

    -- Thông tin cá nhân
    full_name VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    phone VARCHAR(30),
    job_title VARCHAR(255),

    -- Trạng thái tài khoản: bị khóa thì không cho đăng nhập (UC23)
    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'locked')),
    locked_at TIMESTAMPTZ,
    failed_login_count INT NOT NULL DEFAULT 0,

    -- Mật khẩu tạm / buộc đổi ở lần đăng nhập kế tiếp (UC22)
    must_change_password BOOLEAN NOT NULL DEFAULT TRUE,
    password_changed_at TIMESTAMPTZ,

    last_login_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_users_username
        CHECK (LENGTH(TRIM(username)) >= 3),

    CONSTRAINT chk_users_full_name
        CHECK (LENGTH(TRIM(full_name)) >= 2)
);

-- Tên đăng nhập / email không trùng (không phân biệt hoa thường) khi chưa xóa mềm
CREATE UNIQUE INDEX uq_users_username
ON users (LOWER(username))
WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX uq_users_email
ON users (LOWER(email))
WHERE deleted_at IS NULL AND email IS NOT NULL;

CREATE INDEX ix_users_department
ON users (department_id);


-- Người dùng <-> Vai trò (n-n)
CREATE TABLE user_roles (
    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    role_id BIGINT NOT NULL
        REFERENCES roles(id) ON DELETE RESTRICT,

    assigned_by BIGINT
        REFERENCES users(id) ON DELETE SET NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX ix_user_roles_role
ON user_roles (role_id);


-- Phiên đăng nhập (UC23 đăng nhập, UC24 đăng xuất = revoked_at)
CREATE TABLE user_sessions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,

    -- Chỉ lưu hash của refresh token
    refresh_token_hash VARCHAR(128) NOT NULL UNIQUE,

    ip_address INET,
    user_agent VARCHAR(500),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,

    CONSTRAINT chk_user_sessions_expires
        CHECK (expires_at > created_at)
);

CREATE INDEX ix_user_sessions_user
ON user_sessions (user_id);

-- +goose Down

DROP TABLE user_sessions;
DROP TABLE user_roles;
DROP TABLE users;
