-- name: AddPullRequest :exec
INSERT INTO pull_requests (project_id, repo, number, thread_id) VALUES ($1, $2, $3, $4)
ON CONFLICT (project_id, repo, number) DO UPDATE SET thread_id = CASE WHEN excluded.thread_id = '' THEN pull_requests.thread_id ELSE excluded.thread_id END;

-- name: GetPullRequest :one
SELECT * FROM pull_requests WHERE project_id = $1 AND repo = $2 AND number = $3;

-- name: SavePullRequest :exec
UPDATE pull_requests SET state = $4, body = $5, checked_at = now() WHERE project_id = $1 AND repo = $2 AND number = $3;

-- name: TouchPullRequest :exec
UPDATE pull_requests SET checked_at = now() WHERE project_id = $1 AND repo = $2 AND number = $3;

-- name: DuePullRequests :many
-- Pull requests that can still change and were last asked about before the cutoff, longest ago first.
SELECT * FROM pull_requests WHERE state IN ('', 'open', 'draft') AND (checked_at IS NULL OR checked_at < sqlc.arg(cutoff)::timestamptz)
ORDER BY checked_at NULLS FIRST LIMIT sqlc.arg(lim);

-- name: AddPullRequestStream :execrows
INSERT INTO pull_request_streams (project_id, repo, number, stream) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING;

-- name: PullRequestStreams :many
SELECT stream FROM pull_request_streams WHERE project_id = $1 AND repo = $2 AND number = $3 ORDER BY stream;

-- name: SetThreadChanges :one
UPDATE threads SET changes = $2 WHERE id = $1 RETURNING *;
