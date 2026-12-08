-- name: CreateSetupCode :exec
INSERT INTO setup_codes (code_hash, name, role, env, expires_at, description) VALUES ($1, $2, $3, $4, $5, $6);

-- name: RedeemSetupCode :one
UPDATE setup_codes SET used_at = now() WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now() RETURNING *;

-- name: CreateMachine :one
INSERT INTO machines (id, name, role, env, os, arch, facts, public_key, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending') RETURNING *;

-- name: GetMachine :one
SELECT * FROM machines WHERE id = $1;

-- name: GetMachineByKey :one
SELECT * FROM machines WHERE public_key = $1;

-- name: ListMachines :many
SELECT * FROM machines WHERE status <> 'revoked' ORDER BY created_at;

-- name: SetMachineStatus :one
UPDATE machines SET status = $2 WHERE id = $1 RETURNING *;

-- name: TouchMachine :exec
UPDATE machines SET last_seen = now(), version = $2, facts = $3, os = $4, arch = $5 WHERE id = $1;

-- name: SeenMachine :exec
UPDATE machines SET last_seen = now() WHERE id = $1;

-- name: SetMachineScope :one
UPDATE machines SET env = $2, allowed = $3 WHERE id = $1 RETURNING *;

-- name: SetMachineRole :one
UPDATE machines SET role = $2 WHERE id = $1 RETURNING *;

-- name: PutProjectHome :exec
INSERT INTO project_homes (project_id, machine_id) VALUES ($1, $2)
ON CONFLICT (project_id) DO UPDATE SET machine_id = EXCLUDED.machine_id;

-- name: GetProjectHome :one
SELECT machine_id FROM project_homes WHERE project_id = $1;

-- name: ListProjectHomes :many
SELECT project_id, machine_id FROM project_homes ORDER BY created_at;

-- name: MergeMachineFacts :one
-- Sets only the facts keys in $2, so two writers of different keys never undo each other.
UPDATE machines SET facts = facts || sqlc.arg(patch)::jsonb WHERE id = sqlc.arg(id) RETURNING facts;
