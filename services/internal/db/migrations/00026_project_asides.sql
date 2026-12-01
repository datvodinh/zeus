-- +goose Up
-- A project its standby took over (ADR 0007): the computer that held it before sets its own rows of it aside when it
-- next connects, before its project side is routed anything.
CREATE TABLE project_asides (
  project_id text NOT NULL,
  machine_id text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (project_id, machine_id)
);

-- +goose Down
DROP TABLE project_asides;
