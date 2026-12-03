-- +goose Up
ALTER TABLE designated_entity
ADD COLUMN identification_type VARCHAR(50);

-- +goose Down
ALTER TABLE designated_entity
DROP COLUMN identification_type;