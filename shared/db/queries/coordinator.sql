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
-- One running wake per project: take the project's oldest queued wake while nothing of it runs.
UPDATE wakes SET state = 'running', started_at = now(), attempts = attempts + 1
WHERE id = (
  SELECT w.id FROM wakes w
  WHERE w.project_id = $1 AND w.state = 'queued'
    AND NOT EXISTS (SELECT 1 FROM wakes r WHERE r.project_id = w.project_id AND r.state = 'running')
  ORDER BY w.created_at
  LIMIT 1
  FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: FinishWake :exec
UPDATE wakes SET state = $2, done_at = now() WHERE id = $1;

-- name: RequeueWake :exec
UPDATE wakes SET state = 'queued' WHERE id = $1 AND state = 'running';

-- name: RunningWakes :many
SELECT id FROM wakes WHERE state = 'running';

-- name: RequeueRunningWakes :exec
UPDATE wakes SET state = 'queued' WHERE state = 'running';

-- name: GetWake :one
SELECT * FROM wakes WHERE id = $1;

-- name: GetCoordinatorState :one
SELECT * FROM coordinator_state WHERE project_id = $1;

-- name: UpsertCoordinatorState :exec
INSERT INTO coordinator_state (project_id, host_index, host_session, switched_until) VALUES ($1, $2, $3, $4)
ON CONFLICT (project_id) DO UPDATE SET host_index = $2, host_session = $3, switched_until = $4;

-- name: GetSetting :one
SELECT value FROM settings WHERE key = $1;

-- name: PutSetting :exec
INSERT INTO settings (key, value) VALUES ($1, $2) ON CONFLICT (key) DO UPDATE SET value = $2;

-- name: Audit :exec
INSERT INTO audit (actor, action, detail) VALUES ($1, $2, $3);
