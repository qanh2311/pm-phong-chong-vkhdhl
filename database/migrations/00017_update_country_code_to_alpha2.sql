-- +goose Up

-- Đổi mã quốc gia sang ISO alpha-2
ALTER TABLE country
    DROP CONSTRAINT IF EXISTS chk_country_code;

ALTER TABLE country
    ALTER COLUMN code TYPE VARCHAR(2);

ALTER TABLE country
    ADD CONSTRAINT chk_country_code
    CHECK (code ~ '^[A-Z]{2}$');


-- +goose Down

ALTER TABLE country
    DROP CONSTRAINT IF EXISTS chk_country_code;

ALTER TABLE country
    ALTER COLUMN code TYPE VARCHAR(3);

ALTER TABLE country
    ADD CONSTRAINT chk_country_code
    CHECK (LENGTH(TRIM(code)) >= 2);


    ALTER TABLE country
    DROP CONSTRAINT IF EXISTS chk_country_code;

ALTER TABLE country
    ALTER COLUMN code TYPE VARCHAR(3);

ALTER TABLE country
    ADD CONSTRAINT chk_country_code
    CHECK (LENGTH(TRIM(code)) >= 2);