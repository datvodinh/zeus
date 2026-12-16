-- +goose Up
-- A person's comment on an artifact, or the agent's answer to one (reply_to). A comment keeps the version it was
-- made on and what it is pinned to (anchor), which it follows into newer versions; to_agent sent it to the thread
-- that made the artifact, and answered_in is the version that addressed it.
CREATE TABLE artifact_comments (
  id          text PRIMARY KEY,
  project_id  text NOT NULL,
  name        text NOT NULL,
  version     integer NOT NULL,
  anchor      text NOT NULL DEFAULT '',
  label       text NOT NULL DEFAULT '',
  body        text NOT NULL,
  author      text NOT NULL,
  author_name text NOT NULL DEFAULT '',
  reply_to    text NOT NULL DEFAULT '',
  thread_id   text NOT NULL DEFAULT '',
  to_agent    boolean NOT NULL DEFAULT false,
  answered    boolean NOT NULL DEFAULT false,
  answered_in integer NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (project_id, name) REFERENCES artifacts (project_id, name) ON DELETE CASCADE
);

CREATE INDEX artifact_comments_by_artifact ON artifact_comments (project_id, name, created_at);

-- A version of an artifact that another thread than its own published, its files sealed like a version's, kept
-- until the coordinator's artifact_review accepts it as the next version or rejects it.
CREATE TABLE artifact_proposals (
  id         text PRIMARY KEY,
  project_id text NOT NULL,
  name       text NOT NULL,
  base       integer NOT NULL,
  kind       text NOT NULL,
  title      text NOT NULL,
  note       text NOT NULL DEFAULT '',
  entry      text NOT NULL,
  files      jsonb NOT NULL,
  size       bigint NOT NULL DEFAULT 0,
  excerpt    text NOT NULL DEFAULT '',
  thread_id  text NOT NULL,
  run_id     text NOT NULL DEFAULT '',
  actor      text NOT NULL DEFAULT '',
  state      text NOT NULL DEFAULT 'pending',
  reason     text NOT NULL DEFAULT '',
  version    integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  decided_at timestamptz,
  FOREIGN KEY (project_id, name) REFERENCES artifacts (project_id, name) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE artifact_proposals;
DROP TABLE artifact_comments;
