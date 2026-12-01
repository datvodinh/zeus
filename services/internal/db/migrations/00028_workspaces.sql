-- +goose Up
-- A broker serves several workspaces (ADR 0007). Each has its own schema in this database and its own data folder,
-- so its rows, keys and files are apart from every other's by construction; what is kept here, in the broker's
-- own schema, is who signs in and which workspace is theirs. The first workspace keeps the schema and the folder
-- the broker had before there were several. setup_hash is the hash of the one-time link that claims the workspace.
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
