-- +goose Up
-- An agent of the durable core (docs/projects/durable-core) has a journal, which its computer writes. The project's copy
-- has n lines, and only the run that was given the agent last adds to it. ended is the line of the last turn's end,
-- waits the calls whose results the agent still wanted then, and idle says that it has nothing left to do.
CREATE TABLE agent_journals (
  agent text PRIMARY KEY,
  project_id text NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  run text NOT NULL DEFAULT '',
  n bigint NOT NULL DEFAULT 0,
  ended bigint NOT NULL DEFAULT 0,
  waits text[] NOT NULL DEFAULT '{}',
  idle boolean NOT NULL DEFAULT true
);
CREATE INDEX agent_journals_project ON agent_journals(project_id);

CREATE TABLE agent_lines (
  agent text NOT NULL REFERENCES agent_journals(agent) ON DELETE CASCADE,
  n bigint NOT NULL,
  run text NOT NULL,
  line bytea NOT NULL,
  PRIMARY KEY (agent, n)
);

-- What was said to an agent and is in no line of its journal yet, in the order of n.
CREATE TABLE agent_mail (
  agent text NOT NULL REFERENCES agent_journals(agent) ON DELETE CASCADE,
  n bigint NOT NULL,
  id text NOT NULL,
  item jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (agent, id)
);

-- The calls of our tools in the journal, so that one that is sent again is not carried out again. got: a line has the
-- answer.
CREATE TABLE agent_calls (
  agent text NOT NULL REFERENCES agent_journals(agent) ON DELETE CASCADE,
  id text NOT NULL,
  line bigint NOT NULL,
  answer jsonb,
  got boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (agent, id)
);

-- +goose Down
DROP TABLE agent_calls, agent_mail, agent_lines, agent_journals;
