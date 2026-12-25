-- +goose Up
-- The cards in a project's chat the person closed (Project.closed): none is shown again.
ALTER TABLE projects ADD COLUMN closed text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE projects DROP COLUMN closed;
