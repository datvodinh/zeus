-- +goose Up
-- Projects as a chat list (contract 18): the project's Mochi, pin, mute, archive, and the read mark in its chat.
ALTER TABLE projects
  ADD COLUMN avatar   text    NOT NULL DEFAULT '',
  ADD COLUMN pinned   boolean NOT NULL DEFAULT false,
  ADD COLUMN muted    boolean NOT NULL DEFAULT false,
  ADD COLUMN archived boolean NOT NULL DEFAULT false,
  ADD COLUMN read_seq bigint  NOT NULL DEFAULT 0;
CREATE INDEX questions_open_project ON questions(project_id) WHERE state = 'open';

-- +goose Down
DROP INDEX questions_open_project;
ALTER TABLE projects DROP COLUMN avatar, DROP COLUMN pinned, DROP COLUMN muted, DROP COLUMN archived, DROP COLUMN read_seq;
