-- name: SetScheduleFile :exec
UPDATE schedules SET path = $2, mirrored = $3 WHERE id = $1;

-- name: SetPolicyFrom :exec
UPDATE projects SET policy_from = $2 WHERE id = $1;

-- name: SetScheduleRendered :exec
UPDATE schedules SET path = $2, mirrored = $3, rendered = $4 WHERE id = $1;

-- name: GetPolicyFile :one
SELECT * FROM policy_files WHERE project_id = $1;

-- name: SetPolicyTrust :exec
INSERT INTO policy_files (project_id, written_from, sha, body) VALUES ($1, $2, $3, $4)
ON CONFLICT (project_id) DO UPDATE SET written_from = EXCLUDED.written_from, sha = EXCLUDED.sha, body = EXCLUDED.body;

-- name: TrustPolicy :exec
UPDATE policy_files SET sha = $2, body = $3 WHERE project_id = $1;

-- name: LatestApprovalByPattern :one
SELECT id, status FROM approvals WHERE pattern = $1 ORDER BY created_at DESC LIMIT 1;
