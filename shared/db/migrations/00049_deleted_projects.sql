-- +goose Up
-- A deleted project's tombstone, kept for good: a computer that comes back with rows of it is told to delete them,
-- and nothing of it is listed again (contract v1.71).
CREATE TABLE deleted_projects (
  id         text PRIMARY KEY,
  name       text NOT NULL DEFAULT '',
  deleted_at timestamptz NOT NULL DEFAULT now()
);

-- What a computer that was away still has to remove of a deleted project: its records (what = 'records', the
-- computer that held it) or its folders, clone and standby copy (what = 'files', every computer).
CREATE TABLE project_drops (
  project_id text NOT NULL,
  machine_id text NOT NULL,
  what       text NOT NULL CHECK (what IN ('records', 'files')),
  PRIMARY KEY (project_id, machine_id, what)
);
CREATE INDEX project_drops_machine ON project_drops (machine_id);

-- +goose Down
DROP TABLE project_drops;
DROP TABLE deleted_projects;
