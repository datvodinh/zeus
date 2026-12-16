-- name: KnownStateFiles :many
SELECT path, sha FROM state_files WHERE project_id = $1 ORDER BY path;

-- name: KnownStateFile :one
SELECT sha FROM state_files WHERE project_id = $1 AND path = $2;

-- name: SetKnownStateFile :exec
INSERT INTO state_files (project_id, path, sha) VALUES ($1, $2, $3)
ON CONFLICT (project_id, path) DO UPDATE SET sha = EXCLUDED.sha;

-- name: ForgetKnownStateFile :exec
DELETE FROM state_files WHERE project_id = $1 AND path = $2;

-- name: ForgetKnownStateFiles :exec
DELETE FROM state_files WHERE project_id = $1;

-- name: GetStateHead :one
SELECT * FROM state_heads WHERE project_id = $1;

-- name: SetStateHead :exec
INSERT INTO state_heads (project_id, repository) VALUES ($1, $2)
ON CONFLICT (project_id) DO UPDATE SET repository = EXCLUDED.repository, adopted_at = now();

-- name: OpenStateHolds :many
-- Every hold not yet done: waiting for a person, or decided and waiting for the writer.
SELECT * FROM state_holds WHERE project_id = $1 AND status IN ('open', 'keep', 'put') ORDER BY created_at, path;

-- name: DecidedHoldProjects :many
SELECT DISTINCT project_id FROM state_holds WHERE status IN ('keep', 'put') ORDER BY project_id;

-- name: DropStateHolds :exec
-- Holds of a repository the project no longer has: nobody decides them any more.
UPDATE state_holds SET status = 'dropped' WHERE project_id = $1 AND status IN ('open', 'keep', 'put');

-- name: FinishStateHold :exec
UPDATE state_holds SET status = $2 WHERE id = $1;

-- name: SetStatePushing :exec
UPDATE state_changes SET pushing = $2 WHERE id = $1;

-- name: InsertStateHold :one
-- One open hold a path: a second is not made while the first waits.
INSERT INTO state_holds (id, project_id, path, head_sha, known_sha) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT DO NOTHING RETURNING *;

-- name: SetStateHoldsApproval :exec
UPDATE state_holds SET approval_id = sqlc.arg(approval_id)::text WHERE id = ANY(sqlc.arg(ids)::text[]);

-- name: HoldsOfApproval :many
SELECT * FROM state_holds WHERE approval_id = $1 AND status = 'open' ORDER BY path;

-- name: DecideStateHold :one
UPDATE state_holds SET status = $2, decided_by = $3, decided_at = now() WHERE id = $1 AND status = 'open' RETURNING *;

-- name: DropStateChange :exec
DELETE FROM state_changes WHERE project_id = $1 AND path = $2;

-- name: OpenFileProposal :one
SELECT * FROM file_proposals WHERE project_id = $1 AND thread_id = $2 AND path = $3 AND status = 'proposed';

-- name: InsertFileProposal :one
INSERT INTO file_proposals (id, project_id, thread_id, run_id, machine_id, path, deleted, base_version, base_sha256,
    blob, sha256, size)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING *;

-- name: ReplaceFileProposal :one
UPDATE file_proposals SET run_id = $2, machine_id = $3, deleted = $4, blob = $5, sha256 = $6, size = $7,
    created_at = now()
WHERE id = $1 AND status = 'proposed' RETURNING *;

-- name: GetFileProposal :one
SELECT * FROM file_proposals WHERE id = $1;

-- name: FileProposals :many
SELECT * FROM file_proposals WHERE project_id = $1 AND status = 'proposed' ORDER BY created_at, id;

-- name: DecideFileProposal :one
UPDATE file_proposals SET status = $2, note = $3, decided_at = now() WHERE id = $1 AND status = 'proposed' RETURNING *;
