-- +goose Up
-- Files in the apps: conflict copies know their original, earlier versions are kept (10 per file, 30 days), and
-- uploads from the chat have an id the message refers to.
ALTER TABLE project_files ADD COLUMN conflict_of text NOT NULL DEFAULT '';

CREATE TABLE project_file_versions (
  project_id  text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  path        text NOT NULL,
  version     int NOT NULL,
  blob        text NOT NULL,
  sha256      text NOT NULL,
  size        bigint NOT NULL,
  actor       text NOT NULL,
  thread_id   text NOT NULL DEFAULT '',
  updated_at  timestamptz NOT NULL,
  PRIMARY KEY (project_id, path, version)
);

CREATE TABLE file_uploads (
  id          text PRIMARY KEY,
  project_id  text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  path        text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE file_uploads;
DROP TABLE project_file_versions;
ALTER TABLE project_files DROP COLUMN conflict_of;
