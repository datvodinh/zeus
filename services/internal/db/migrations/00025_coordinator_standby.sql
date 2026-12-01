-- +goose Up
-- The standby computer of a project (ADR 0007): it holds a copy and takes over when the coordinator's computer
-- stays away. standby_for is the computer the project returns to while it runs on its standby.
ALTER TABLE projects ADD COLUMN coordinator_standby text NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN standby_for text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE projects DROP COLUMN standby_for;
ALTER TABLE projects DROP COLUMN coordinator_standby;
