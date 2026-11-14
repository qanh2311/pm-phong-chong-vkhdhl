
-- +goose Up

CREATE TABLE audit_logs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Người thực hiện
    actor_user_id BIGINT,

    -- Hành động: CREATE, VIEW, UPDATE, DELETE...
    action VARCHAR(40) NOT NULL,

    -- Đối tượng: document hoặc document_file
    target_type VARCHAR(40) NOT NULL,
    target_id BIGINT NOT NULL,

    -- Chi tiết thay đổi dạng JSON
    details JSONB NOT NULL DEFAULT '{}'::jsonb,

    -- Thời gian thực hiện
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_created_at
ON audit_logs (created_at DESC);

CREATE INDEX idx_audit_logs_target
ON audit_logs (target_type, target_id);

-- +goose Down

DROP TABLE audit_logs;
