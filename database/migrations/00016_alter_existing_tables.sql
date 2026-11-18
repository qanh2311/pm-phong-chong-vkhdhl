-- +goose Up

-- ==========================================
-- Bổ sung cho các bảng đã có (00001 - 00004)
-- ==========================================

-- UC7: Quản lý loại tài liệu kỹ thuật -> cần xóa mềm, trạng thái sử dụng
ALTER TABLE document_types
    ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN deleted_at TIMESTAMPTZ;

-- UNIQUE(name) cũ sẽ chặn tạo lại tên đã xóa mềm -> đổi sang partial unique
ALTER TABLE document_types
    DROP CONSTRAINT document_types_name_key;

CREATE UNIQUE INDEX uq_document_types_name
ON document_types (name)
WHERE deleted_at IS NULL;


-- UC8: Quản lý, tra cứu tài liệu kỹ thuật -> người tạo/sửa, xóa mềm
ALTER TABLE documents
    ADD COLUMN created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN updated_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN deleted_at TIMESTAMPTZ;

CREATE INDEX ix_documents_type
ON documents (document_type_id);

CREATE INDEX ix_documents_created_at
ON documents (created_at DESC);


-- Tài liệu <-> Loại VKHDHL liên quan (n-n)
CREATE TABLE document_wmd_type (
    document_id BIGINT NOT NULL
        REFERENCES documents(id) ON DELETE CASCADE,

    wmd_type_id BIGINT NOT NULL
        REFERENCES wmd_type(id) ON DELETE RESTRICT,

    PRIMARY KEY (document_id, wmd_type_id)
);

CREATE INDEX ix_document_wmd_type_wmd
ON document_wmd_type (wmd_type_id);


-- Tệp đính kèm: người tải lên + index tra cứu theo tài liệu
ALTER TABLE document_files
    ADD COLUMN uploaded_by BIGINT REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX ix_document_files_document
ON document_files (document_id);


-- UC27, UC28: Nhật ký hệ thống -> khóa ngoại người thực hiện, IP, index lọc
ALTER TABLE audit_logs
    ADD COLUMN ip_address INET,
    ADD COLUMN user_agent VARCHAR(500);

ALTER TABLE audit_logs
    ADD CONSTRAINT fk_audit_logs_actor
        FOREIGN KEY (actor_user_id)
        REFERENCES users(id)
        ON DELETE RESTRICT;

CREATE INDEX idx_audit_logs_actor
ON audit_logs (actor_user_id, created_at DESC);

CREATE INDEX idx_audit_logs_action
ON audit_logs (action);

-- +goose Down

DROP INDEX idx_audit_logs_action;
DROP INDEX idx_audit_logs_actor;

ALTER TABLE audit_logs
    DROP CONSTRAINT fk_audit_logs_actor,
    DROP COLUMN user_agent,
    DROP COLUMN ip_address;

DROP INDEX ix_document_files_document;
ALTER TABLE document_files DROP COLUMN uploaded_by;

DROP TABLE document_wmd_type;

DROP INDEX ix_documents_created_at;
DROP INDEX ix_documents_type;
ALTER TABLE documents
    DROP COLUMN deleted_at,
    DROP COLUMN updated_by,
    DROP COLUMN created_by;

DROP INDEX uq_document_types_name;
ALTER TABLE document_types
    ADD CONSTRAINT document_types_name_key UNIQUE (name);
ALTER TABLE document_types
    DROP COLUMN deleted_at,
    DROP COLUMN updated_at,
    DROP COLUMN is_active;
