-- name: CreateProject :one
INSERT INTO projects (id, name, instructions) VALUES ($1, $2, $3) RETURNING *;

-- name: ListProjects :many
SELECT p.*, (SELECT count(*) FROM threads t WHERE t.project_id = p.id AND t.state = 'needs_you')::int AS needs_you
FROM projects p ORDER BY p.created_at;

-- name: GetProject :one
SELECT * FROM projects WHERE id = $1;

-- name: GetProjectMemory :one
SELECT memory FROM projects WHERE id = $1;

-- name: SetProjectMemory :exec
UPDATE projects SET memory = $2 WHERE id = $1;
