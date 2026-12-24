-- name: CreateApproval :one
INSERT INTO approvals (id, run_id, thread_id, project_id, pattern, body, expires_at, calls)
VALUES ($1, $2, $3, $4, $5, $6, $7, coalesce(sqlc.arg(calls)::text[], '{}')) RETURNING *;

-- name: JoinApproval :exec
-- A question waits on a card, with those that wait on it already.
UPDATE approvals SET body = sqlc.arg(body), calls = calls || sqlc.arg(calls)::text[] WHERE id = sqlc.arg(id);

-- name: ApprovalOfCall :one
-- The card that a question waited on when it was asked before.
SELECT * FROM approvals WHERE sqlc.arg(call)::text = ANY(calls) ORDER BY created_at DESC LIMIT 1;

-- name: GetApproval :one
SELECT * FROM approvals WHERE id = $1;

-- name: PendingApprovals :many
SELECT * FROM approvals WHERE status = 'pending' ORDER BY created_at;

-- name: PendingByPattern :many
SELECT * FROM approvals WHERE status = 'pending' AND pattern = $1 ORDER BY created_at;

-- name: DecideApproval :one
UPDATE approvals SET status = $2, decided_by = $3, decided_at = now() WHERE id = $1 AND status = 'pending' RETURNING *;

-- name: ExpireApprovals :many
UPDATE approvals SET status = 'expired', decided_at = now() WHERE status = 'pending' AND expires_at < now() RETURNING *;

-- name: ApprovalsOfProject :many
SELECT * FROM approvals WHERE project_id = $1 ORDER BY created_at;
