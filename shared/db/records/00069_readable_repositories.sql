-- +goose Up
-- Repositories beside its own that a project's agents may read and never push to.
ALTER TABLE projects ADD COLUMN readable text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE projects DROP COLUMN readable;
