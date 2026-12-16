-- +goose Up
-- What the state writer last committed or accepted at each path of a project's .zeus/: the blob every change it
-- commits names as its base. Another version on the integration branch is a commit the writer did not make.
CREATE TABLE state_files (
  project_id text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
  path       text NOT NULL,
  sha        text NOT NULL,
  PRIMARY KEY (project_id, path)
);

-- The repository whose .zeus/ the writer took as it was, once: state_files describes that repository's branch.
CREATE TABLE state_heads (
  project_id text PRIMARY KEY REFERENCES projects (id) ON DELETE CASCADE,
  repository text NOT NULL,
  adopted_at timestamptz NOT NULL DEFAULT now()
);

-- The blob a waiting change was last sent as: a commit whose answer never came is still the writer's own.
ALTER TABLE state_changes ADD COLUMN pushing text NOT NULL DEFAULT '';

-- A change to .zeus/ on the integration branch the writer did not make, held for a person: open until they decide,
-- keep or put until the writer has done it, then kept or put_back (dropped when the project changed its repository).
-- Kept, it is taken into the records; put back, the writer restores known_sha. An empty SHA is no file.
CREATE TABLE state_holds (
  id          text PRIMARY KEY,
  project_id  text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
  path        text NOT NULL,
  head_sha    text NOT NULL DEFAULT '',
  known_sha   text NOT NULL DEFAULT '',
  approval_id text NOT NULL DEFAULT '',
  status      text NOT NULL DEFAULT 'open',
  decided_by  text NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL DEFAULT now(),
  decided_at  timestamptz
);
CREATE UNIQUE INDEX state_holds_open ON state_holds (project_id, path) WHERE status IN ('open', 'keep', 'put');
CREATE INDEX state_holds_approval ON state_holds (approval_id);

-- A file a thread's run offers for the project's files: its bytes in a sealed blob, the version it was made from and
-- that version's content (base_sha256 empty: no file, or one the project had moved on from). The coordinator decides
-- it; the thread's later offer for the same path replaces an open one and keeps its base.
CREATE TABLE file_proposals (
  id           text PRIMARY KEY,
  project_id   text NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
  thread_id    text NOT NULL DEFAULT '',
  run_id       text NOT NULL DEFAULT '',
  machine_id   text NOT NULL DEFAULT '',
  path         text NOT NULL,
  deleted      boolean NOT NULL DEFAULT false,
  base_version integer NOT NULL DEFAULT 0,
  base_sha256  text NOT NULL DEFAULT '',
  blob         text NOT NULL DEFAULT '',
  sha256       text NOT NULL DEFAULT '',
  size         bigint NOT NULL DEFAULT 0,
  status       text NOT NULL DEFAULT 'proposed',
  note         text NOT NULL DEFAULT '',
  created_at   timestamptz NOT NULL DEFAULT now(),
  decided_at   timestamptz
);
CREATE UNIQUE INDEX file_proposals_open ON file_proposals (project_id, thread_id, path) WHERE status = 'proposed';

-- +goose Down
ALTER TABLE state_changes DROP COLUMN pushing;
DROP TABLE file_proposals;
DROP TABLE state_holds;
DROP TABLE state_heads;
DROP TABLE state_files;
