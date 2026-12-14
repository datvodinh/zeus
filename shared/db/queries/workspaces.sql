-- name: CreateWorkspace :exec
INSERT INTO workspaces (id, name, schema_name, dir, setup_hash) VALUES ($1, $2, $3, $4, $5);

-- name: GetWorkspace :one
SELECT * FROM workspaces WHERE id = $1;

-- name: ListWorkspaces :many
SELECT * FROM workspaces ORDER BY created_at, id;

-- name: SetWorkspaceSetup :exec
UPDATE workspaces SET setup_hash = $2 WHERE id = $1;

-- name: UnclaimedWorkspace :one
-- The workspace a setup link claims: one that nobody signs in to yet.
SELECT w.id FROM workspaces w
WHERE w.setup_hash = $1 AND NOT EXISTS (SELECT 1 FROM users u WHERE u.workspace_id = w.id);

-- name: AdoptUsers :exec
UPDATE users SET workspace_id = $1 WHERE workspace_id = '';

-- name: WorkspaceOwner :one
SELECT id FROM users WHERE workspace_id = $1 ORDER BY created_at, id LIMIT 1;

-- name: FirstRun :one
-- How far the first run of a workspace kept in the public schema got: when each step was first done, if it was.
SELECT
  w.created_at AS started_at,
  (SELECT min(u.created_at) FROM users u WHERE u.workspace_id = w.id)::timestamptz AS claimed_at,
  (SELECT count(*) FROM passkeys p JOIN users u ON u.id = p.user_id WHERE u.workspace_id = w.id) AS passkeys,
  (SELECT min(m.created_at) FROM machines m WHERE m.status = 'approved')::timestamptz AS paired_at,
  coalesce((SELECT m.name FROM machines m WHERE m.status = 'approved' ORDER BY m.created_at, m.id LIMIT 1), '')::text AS paired_name,
  (SELECT min(h.created_at) FROM project_homes h)::timestamptz AS project_at
FROM workspaces w WHERE w.id = $1;
