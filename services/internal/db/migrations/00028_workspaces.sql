-- +goose Up
-- A broker serves several workspaces, each with its own schema and data folder, so they are apart by construction;
-- the broker's own schema keeps only who signs in and which workspace is theirs. The first workspace keeps what the
-- broker had before. setup_hash is the hash of the one-time link that claims a workspace.
CREATE TABLE workspaces (
  id text PRIMARY KEY,
  name text NOT NULL DEFAULT '',
  schema_name text NOT NULL,
  dir text NOT NULL,
  setup_hash bytea,
  created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE users ADD COLUMN workspace_id text NOT NULL DEFAULT '';
CREATE INDEX users_workspace ON users(workspace_id);

-- +goose Down
DROP INDEX users_workspace;
ALTER TABLE users DROP COLUMN workspace_id;
DROP TABLE workspaces;
