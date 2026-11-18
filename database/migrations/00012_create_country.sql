-- +goose Up

-- UC13: Quản lý danh mục quốc gia
CREATE TABLE country (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Mã ISO 3166-1 alpha-3 (VNM, USA, PRK ...)
    code VARCHAR(3) NOT NULL,
    name VARCHAR(255) NOT NULL,
    name_en VARCHAR(255),

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT chk_country_code
        CHECK (LENGTH(TRIM(code)) >= 2),

    CONSTRAINT chk_country_name
        CHECK (LENGTH(TRIM(name)) >= 2)
);

CREATE UNIQUE INDEX uq_country_code
ON country (UPPER(code))
WHERE deleted_at IS NULL;

-- +goose Down

DROP TABLE country;
