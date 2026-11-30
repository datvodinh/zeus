-- +goose Up
-- A project whose records are on one of your computers (ADR 0007): the broker keeps which computer, to route the
-- project's requests there, and the project's row as that computer last sent it, to show the project in the list
-- while the computer is off. A project with no row here still has its records in this database.
CREATE TABLE project_homes (
  project_id text PRIMARY KEY,
  machine_id text NOT NULL,
  -- the Project message (protobuf) as its computer last sent it
  project bytea,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX project_homes_machine ON project_homes(machine_id);

-- +goose Down
DROP TABLE project_homes;
