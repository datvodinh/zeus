-- +goose Up
-- Every agent has a journal. What runs and coordinators without one kept goes, and what they left open goes on with one:
-- a thread in a turn is given another run, which is told all that was said and done there.
UPDATE runs r SET state = CASE WHEN t.in_turn THEN 'failed' ELSE 'finished' END, ended_at = now()
FROM threads t WHERE t.id = r.thread_id AND r.core = 0 AND r.state IN ('queued', 'starting', 'running', 'handing_off');

-- A thread that works has something to do from its start on, which it says itself now. One that was resolved before it
-- ever ran has not.
UPDATE threads t SET in_turn = true WHERE t.state = 'working' AND NOT EXISTS (SELECT 1 FROM runs r WHERE r.thread_id = t.id)
  AND NOT EXISTS (SELECT 1 FROM events e WHERE e.stream = 'thread:' || t.id AND e.body->'threadState'->'thread'->>'state' = 'done');

-- A message that waited for a run waits for the agent now, after what does already.
INSERT INTO agent_journals (agent, project_id)
SELECT DISTINCT t.id, t.project_id FROM held_inputs h JOIN runs r ON r.id = h.run_id JOIN threads t ON t.id = r.thread_id
WHERE t.harness <> 'script'
ON CONFLICT DO NOTHING;
INSERT INTO agent_mail (agent, n, id, item)
SELECT t.id, coalesce((SELECT max(m.n) FROM agent_mail m WHERE m.agent = t.id), 0) + row_number() OVER (PARTITION BY t.id ORDER BY r.created_at, h.n),
  'held:' || h.run_id || ':' || h.n,
  jsonb_build_object('id', 'held:' || h.run_id || ':' || h.n, 'from', CASE WHEN h.trust IN ('human', 'coordinator', 'peer') THEN h.trust ELSE 'system' END,
    'text', h.text, 'now', h.steer)
FROM held_inputs h JOIN runs r ON r.id = h.run_id JOIN threads t ON t.id = r.thread_id
WHERE t.harness <> 'script';
DROP TABLE held_inputs;

UPDATE wakes w SET state = 'queued' WHERE w.state = 'running' AND NOT EXISTS (SELECT 1 FROM coordinator_agents a WHERE a.wake = w.id);

-- Only the session of a run without a journal knows what no journal says.
UPDATE runs SET native_session = '' WHERE core = 1;
ALTER TABLE runs DROP COLUMN core, DROP COLUMN prompt, DROP COLUMN last_dseq;
ALTER TABLE projects DROP COLUMN core;

-- +goose Down
ALTER TABLE projects ADD COLUMN core integer NOT NULL DEFAULT 0;
UPDATE projects SET core = 1;
ALTER TABLE runs ADD COLUMN core integer NOT NULL DEFAULT 0, ADD COLUMN prompt text NOT NULL DEFAULT '', ADD COLUMN last_dseq bigint NOT NULL DEFAULT 0;
UPDATE runs SET core = 1 WHERE native_session = '';
CREATE TABLE held_inputs (
  run_id     text NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  n          integer NOT NULL,
  text       text NOT NULL,
  trust      text NOT NULL DEFAULT '',
  steer      boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (run_id, n)
);
