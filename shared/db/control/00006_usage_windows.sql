-- +goose Up
ALTER TABLE usage_meters ADD COLUMN windows jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE usage_meters DROP COLUMN windows;
