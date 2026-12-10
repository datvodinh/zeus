-- name: GetSetupCodeByHash :one
SELECT * FROM setup_codes WHERE code_hash = $1;

-- name: SetupCodeOfMachine :one
-- The newest code the computer joined with.
SELECT * FROM setup_codes WHERE machine_id = $1 AND id IS NOT NULL ORDER BY used_at DESC NULLS LAST LIMIT 1;

-- name: ExpiredSetupCodes :many
SELECT * FROM setup_codes WHERE state = 'waiting' AND used_at IS NULL AND expires_at <= now() AND id IS NOT NULL;

-- name: MoveSetupCode :one
-- Only from the state the caller read, so two steps at once never undo each other.
UPDATE setup_codes SET state = sqlc.arg(state), failure = sqlc.arg(failure), machine_id = sqlc.narg(machine_id)
WHERE id = sqlc.arg(id) AND state = sqlc.arg(was) RETURNING *;

-- name: EndMachinePairing :one
UPDATE machines SET status = 'expired' WHERE id = $1 AND status = 'pending' RETURNING *;

-- name: ReopenMachinePairing :one
UPDATE machines SET status = 'pending' WHERE id = $1 AND status = 'expired' RETURNING *;

-- name: ApproveMachine :one
UPDATE machines SET status = 'approved' WHERE id = $1 AND status IN ('pending', 'approved') RETURNING *;

-- name: GetSetupCode :one
SELECT * FROM setup_codes WHERE id = $1;
