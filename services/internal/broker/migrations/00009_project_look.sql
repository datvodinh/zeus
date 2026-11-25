-- +goose Up
-- A project's icon and color: keys from design/icons.json, empty until the user picks (clients derive one from the id).
ALTER TABLE projects ADD COLUMN icon text NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN color text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE projects DROP COLUMN color;
ALTER TABLE projects DROP COLUMN icon;
