-- +goose Up
-- Scaffold: an empty first migration so goose and sqlc have a schema to read.
CREATE TABLE IF NOT EXISTS schema_info (id int PRIMARY KEY, note text NOT NULL);

-- +goose Down
DROP TABLE IF EXISTS schema_info;
