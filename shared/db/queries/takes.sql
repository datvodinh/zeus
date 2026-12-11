-- name: AddProjectTake :exec
INSERT INTO project_takes (project_id, from_machine, taken_at, heads) VALUES ($1, $2, $3, $4);

-- name: LatestProjectTake :one
-- The last take of a project from a computer: its late records are compared with that copy.
SELECT * FROM project_takes WHERE project_id = $1 AND from_machine = $2 ORDER BY taken_at DESC LIMIT 1;

-- name: GetProjectTake :one
SELECT * FROM project_takes WHERE project_id = $1 AND from_machine = $2 AND taken_at = $3 FOR UPDATE;

-- name: SetTakeReported :exec
UPDATE project_takes SET reported_thread = $4 WHERE project_id = $1 AND from_machine = $2 AND taken_at = $3;
