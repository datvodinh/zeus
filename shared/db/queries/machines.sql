-- name: CreateSetupCode :exec
INSERT INTO setup_codes (code_hash, name, role, expires_at, description, id) VALUES ($1, $2, $3, $4, $5, $6);

-- name: RedeemSetupCode :one
UPDATE setup_codes SET used_at = now() WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now() RETURNING *;

-- name: CreateMachine :one
INSERT INTO machines (id, name, role, os, arch, facts, public_key, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending') RETURNING *;

-- name: GetMachine :one
SELECT * FROM machines WHERE id = $1;

-- name: GetMachineByKey :one
SELECT * FROM machines WHERE public_key = $1;

-- name: ListMachines :many
SELECT * FROM machines WHERE status <> 'revoked' ORDER BY created_at;

-- name: SetMachineStatus :one
UPDATE machines SET status = $2 WHERE id = $1 RETURNING *;

-- name: TouchMachine :exec
-- What you chose on the computer's page stays as it is now: it may have changed since these facts were read.
UPDATE machines SET last_seen = now(), version = sqlc.arg(version),
  facts = (sqlc.arg(facts)::jsonb - 'settings')
    || CASE WHEN facts ? 'settings' THEN jsonb_build_object('settings', facts->'settings') ELSE '{}'::jsonb END,
  os = sqlc.arg(os), arch = sqlc.arg(arch)
WHERE id = sqlc.arg(id);

-- name: SeenMachine :exec
UPDATE machines SET last_seen = now() WHERE id = $1;

-- name: SetMachineScope :one
UPDATE machines SET allowed = $2 WHERE id = $1 RETURNING *;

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

-- name: SetMachineName :one
UPDATE machines SET name = $2 WHERE id = $1 RETURNING *;

-- name: CountMachinesNamed :one
SELECT count(*) FROM machines WHERE name = $1 AND status <> 'revoked';

-- name: RenameInCredentialScopes :exec
-- A connection kept to computers by name follows a renamed one; keep_old leaves the old name for another computer
-- that still has it.
UPDATE credentials SET machines = CASE
  WHEN sqlc.arg(new_name)::text = ANY(machines) THEN
    CASE WHEN sqlc.arg(keep_old)::bool THEN machines ELSE array_remove(machines, sqlc.arg(old_name)::text) END
  WHEN sqlc.arg(keep_old)::bool THEN array_append(machines, sqlc.arg(new_name)::text)
  ELSE array_replace(machines, sqlc.arg(old_name)::text, sqlc.arg(new_name)::text)
END
WHERE sqlc.arg(old_name)::text = ANY(machines);
