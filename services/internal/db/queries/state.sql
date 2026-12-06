-- name: PutStateChange :exec
INSERT INTO state_changes (project_id, path, body, deleted, message) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (project_id, path) DO UPDATE SET body = excluded.body, deleted = excluded.deleted, message = excluded.message,
    version = state_changes.version + 1, created_at = now();

-- name: PendingStateChanges :many
SELECT * FROM state_changes WHERE project_id = $1 ORDER BY id;

-- name: PendingStateChange :one
SELECT * FROM state_changes WHERE project_id = $1 AND path = $2;

-- name: StateChangeProjects :many
SELECT DISTINCT project_id FROM state_changes ORDER BY project_id;

-- name: CountStateChanges :one
SELECT count(*) FROM state_changes WHERE project_id = $1;

-- name: DoneStateChange :exec
DELETE FROM state_changes WHERE id = $1 AND version = $2;

-- name: SetProjectInstructions :exec
UPDATE projects SET instructions = $2 WHERE id = $1;
