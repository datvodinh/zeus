-- +goose Up
-- An artifact of a project, as its live version has it: what a worker thread published for people to look at. Only
-- the thread that made it publishes its next version; a change to its folder on the branch that a person kept is a
-- version too, made by that person.
CREATE TABLE artifacts (
  project_id text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
  name       text NOT NULL,
  kind       text NOT NULL,
  title      text NOT NULL,
  thread_id  text NOT NULL DEFAULT '',
  version    integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (project_id, name)
);

-- One version of an artifact, never changed. files lists its files (path, sha256, size, mime), each the project's
-- sealed blob art-<sha256>; excerpt is a doc's first lines for its card.
CREATE TABLE artifact_versions (
  project_id text NOT NULL,
  name       text NOT NULL,
  version    integer NOT NULL,
  kind       text NOT NULL,
  title      text NOT NULL,
  note       text NOT NULL DEFAULT '',
  entry      text NOT NULL,
  files      jsonb NOT NULL,
  size       bigint NOT NULL DEFAULT 0,
  excerpt    text NOT NULL DEFAULT '',
  thread_id  text NOT NULL DEFAULT '',
  run_id     text NOT NULL DEFAULT '',
  actor      text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (project_id, name, version),
  FOREIGN KEY (project_id, name) REFERENCES artifacts (project_id, name) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE artifact_versions;
DROP TABLE artifacts;
