-- +goose Up
-- The computer that runs a project's coordinator (ADR 0007). Empty until the first wake picks one.
ALTER TABLE projects ADD COLUMN coordinator_machine text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE projects DROP COLUMN coordinator_machine;
