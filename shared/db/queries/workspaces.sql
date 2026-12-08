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
