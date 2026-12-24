-- name: EnqueueWake :one
INSERT INTO wakes (id, project_id, kind, envelope) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: WaitingProjects :many
-- Projects with a queued wake and nothing running, the longest waiting first.
SELECT w.project_id FROM wakes w
WHERE w.state = 'queued'
  AND NOT EXISTS (SELECT 1 FROM wakes r WHERE r.project_id = w.project_id AND r.state = 'running')
GROUP BY w.project_id
ORDER BY min(w.created_at);

-- name: ClaimWakeOf :one
-- One running wake per project: take the project's next queued wake while nothing of it runs. A person's words come
-- before any news, and then the oldest.
UPDATE wakes SET state = 'running', started_at = now(), attempts = attempts + 1
WHERE id = (
  SELECT w.id FROM wakes w
  WHERE w.project_id = $1 AND w.state = 'queued'
    AND NOT EXISTS (SELECT 1 FROM wakes r WHERE r.project_id = w.project_id AND r.state = 'running')
  ORDER BY w.kind IN ('chat.message', 'decision.answered', 'message.edited', 'message.deleted') DESC, w.created_at
  LIMIT 1
  FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: NextWakeOf :one
-- The one that ClaimWakeOf would take.
SELECT w.* FROM wakes w
WHERE w.project_id = $1 AND w.state = 'queued'
  AND NOT EXISTS (SELECT 1 FROM wakes r WHERE r.project_id = w.project_id AND r.state = 'running')
ORDER BY w.kind IN ('chat.message', 'decision.answered', 'message.edited', 'message.deleted') DESC, w.created_at
LIMIT 1;

-- name: BeginWake :execrows
UPDATE wakes SET state = 'running', started_at = now(), attempts = attempts + 1 WHERE id = $1 AND state = 'queued';

-- name: TryWakeAgain :exec
-- The one that has it goes on with it.
UPDATE wakes SET attempts = attempts + 1 WHERE id = $1;

-- name: FinishWake :exec
UPDATE wakes SET state = $2, done_at = now() WHERE id = $1;

-- name: RequeueWake :exec
UPDATE wakes SET state = 'queued' WHERE id = $1 AND state = 'running';

-- name: RunningWakes :many
SELECT id FROM wakes WHERE state = 'running' AND id <> ALL(sqlc.arg(held)::text[]);

-- name: RequeueRunningWakes :exec
-- But those that go on by themselves.
UPDATE wakes SET state = 'queued' WHERE state = 'running' AND id <> ALL(sqlc.arg(held)::text[]);

-- name: HeldWakes :many
-- The wakes of coordinators with a journal: those go on with them, whatever stops in between.
SELECT wake FROM coordinator_agents WHERE wake <> '';

-- name: GetCoordinatorAgent :one
SELECT * FROM coordinator_agents WHERE project_id = $1;

-- name: CoordinatorAgentsOn :many
-- Those that have a stay on a computer.
SELECT * FROM coordinator_agents WHERE machine_id = $1 AND stay <> '';

-- name: WorkingCoordinators :many
SELECT a.project_id FROM coordinator_agents a JOIN wakes w ON w.id = a.wake WHERE w.state = 'running';

-- name: GiveCoordinatorWake :exec
-- The next wake for the project's coordinator, which has nothing else to do: in this stay, and with this journal.
INSERT INTO coordinator_agents (project_id, agent, stay, machine_id, harness, model, session, wake, since)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (project_id) DO UPDATE SET agent = EXCLUDED.agent, stay = EXCLUDED.stay, machine_id = EXCLUDED.machine_id,
  harness = EXCLUDED.harness, model = EXCLUDED.model, session = EXCLUDED.session, wake = EXCLUDED.wake, since = EXCLUDED.since,
  reads = 0, reply = 0;

-- name: MoveCoordinator :exec
-- It goes on in another stay.
UPDATE coordinator_agents SET stay = $2, machine_id = $3, harness = $4, model = $5 WHERE project_id = $1;

-- name: EndCoordinatorStay :exec
-- It is in no stay for now.
UPDATE coordinator_agents SET stay = '' WHERE project_id = $1 AND stay = $2;

-- name: TryCoordinatorAgain :exec
-- It has another try at its wake, from this line of the journal on.
UPDATE coordinator_agents SET since = $2, reads = 0 WHERE project_id = $1;

-- name: SetCoordinatorSession :exec
UPDATE coordinator_agents SET session = $3 WHERE project_id = $1 AND stay = $2;

-- name: ForgetCoordinator :exec
-- The project's coordinator is in no journal any more.
WITH gone AS (DELETE FROM coordinator_agents c WHERE c.project_id = $1 RETURNING c.agent)
DELETE FROM agent_journals j USING gone WHERE j.agent = gone.agent;

-- name: CountCoordinatorRead :one
-- No row when it looked at as many things as it may for this wake.
UPDATE coordinator_agents SET reads = reads + 1 WHERE project_id = $1 AND wake = $2 AND reads < sqlc.arg(most)::int RETURNING reads;

-- name: SetCoordinatorReply :exec
UPDATE coordinator_agents SET reply = greatest(reply, sqlc.arg(reply)::int) WHERE project_id = $1 AND wake = $2;

-- name: DropJournal :exec
DELETE FROM agent_journals WHERE agent = $1;

-- name: GetWake :one
SELECT * FROM wakes WHERE id = $1;

-- name: GetCoordinatorState :one
SELECT * FROM coordinator_state WHERE project_id = $1;

-- name: UpsertCoordinatorState :exec
INSERT INTO coordinator_state (project_id, host_index, host_session, switched_until) VALUES ($1, $2, $3, $4)
ON CONFLICT (project_id) DO UPDATE SET host_index = $2, host_session = $3, switched_until = $4;

-- name: SetHostSession :exec
INSERT INTO coordinator_state (project_id, host_session) VALUES ($1, $2) ON CONFLICT (project_id) DO UPDATE SET host_session = $2;

-- name: GetSetting :one
SELECT value FROM settings WHERE key = $1;

-- name: PutSetting :exec
INSERT INTO settings (key, value) VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = $2;

-- name: Audit :exec
INSERT INTO audit (actor, action, detail) VALUES ($1, $2, $3);
