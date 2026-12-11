-- +goose Up
-- A message for a run that cannot take it yet: its computer is away, or the run has not reached it. Kept in the
-- records so a restart of the project side does not lose it, and carried with the project. n is its place in line.
CREATE TABLE held_inputs (
  run_id     text NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  n          integer NOT NULL,
  text       text NOT NULL,
  trust      text NOT NULL DEFAULT '',
  steer      boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (run_id, n)
);

-- A message from this project's coordinator to another project whose computer is away, on the sender's records
-- until it goes. n is its place in line among the sender's messages.
CREATE TABLE project_outbox (
  project_id text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  n          integer NOT NULL,
  to_project text NOT NULL,
  text       text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (project_id, n)
);

-- +goose Down
DROP TABLE project_outbox;
DROP TABLE held_inputs;
