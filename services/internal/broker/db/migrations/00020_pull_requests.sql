-- +goose Up
-- The pull requests a project's chat and threads name (contract 20), as GitHub last said. body is the PullRequest the
-- apps get; what a pull request changes is read from GitHub when you open it and never kept here.
CREATE TABLE pull_requests (
  project_id  text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  repo        text NOT NULL,
  number      int NOT NULL,
  -- the thread that opened it, if one did
  thread_id   text NOT NULL DEFAULT '',
  state       text NOT NULL DEFAULT '',
  body        jsonb NOT NULL DEFAULT '{}',
  checked_at  timestamptz,
  PRIMARY KEY (project_id, repo, number)
);

-- The chat and thread streams that name a pull request: each gets pr.changed.
CREATE TABLE pull_request_streams (
  project_id  text NOT NULL,
  repo        text NOT NULL,
  number      int NOT NULL,
  stream      text NOT NULL,
  PRIMARY KEY (project_id, repo, number, stream),
  FOREIGN KEY (project_id, repo, number) REFERENCES pull_requests(project_id, repo, number) ON DELETE CASCADE
);

-- How much the thread's work changes, as of its last saved turn (the changes chip).
ALTER TABLE threads ADD COLUMN changes jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE threads DROP COLUMN changes;
DROP TABLE pull_request_streams;
DROP TABLE pull_requests;
