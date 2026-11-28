-- +goose Up
-- One folder per project, shared by every thread: each file's latest version, sealed in the blob store. Deleting moves
-- a file under .trash/. memory/ and README.md are rendered, never stored.
CREATE TABLE project_files (
  project_id  text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  path        text NOT NULL,
  blob        text NOT NULL,
  sha256      text NOT NULL,
  size        bigint NOT NULL,
  version     int NOT NULL DEFAULT 1,
  -- who wrote this version: human | coordinator | thread
  actor       text NOT NULL,
  thread_id   text NOT NULL DEFAULT '',
  updated_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (project_id, path)
);

-- +goose Down
DROP TABLE project_files;
