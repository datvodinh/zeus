-- +goose Up
-- A project's coordinator as an agent of the durable core (docs/projects/durable-core).
CREATE TABLE coordinator_agents (
  project_id text PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
  -- Whose journal is its.
  agent text NOT NULL UNIQUE,
  -- The one that has it, if any does. The id names the project.
  stay text NOT NULL DEFAULT '',
  machine_id text NOT NULL DEFAULT '',
  harness text NOT NULL DEFAULT '',
  model text NOT NULL DEFAULT '',
  -- The harness's own, as far as its computer said.
  session text NOT NULL DEFAULT '',
  -- The wake that it had last, with the length of its journal at that time and how many things it looked at since.
  wake text NOT NULL DEFAULT '',
  since bigint NOT NULL DEFAULT 0,
  reads integer NOT NULL DEFAULT 0,
  -- Its reply to that: 0 none, 1 posted, 2 what it writes from here on is no part of it.
  reply integer NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE coordinator_agents;
