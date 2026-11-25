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

-- name: CreateProjectScoped :one
INSERT INTO projects (id, name, instructions, repos, machines, env, session_visibility, icon, color) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING *;

-- name: CountActiveThreads :many
SELECT project_id, count(*)::int AS active FROM threads WHERE in_turn GROUP BY project_id;

-- name: CountOpenThreads :many
SELECT project_id, count(*)::int AS open FROM threads WHERE state NOT IN ('done', 'failed') AND parent_id IS NULL GROUP BY project_id;

-- name: ListProjectOutputs :many
SELECT e.body, e.ts, t.id AS thread_id, t.title AS thread_title
FROM events e JOIN threads t ON e.stream = 'thread:' || t.id
WHERE t.project_id = $1 AND e.id LIKE 'out:%'
ORDER BY e.ts DESC LIMIT 500;

-- name: UpdateProject :one
UPDATE projects SET name = $2, instructions = $3, repos = $4, machines = $5, env = $6, session_visibility = $7, icon = $8, color = $9
WHERE id = $1 RETURNING *;
