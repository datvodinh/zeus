-- name: AddCheckpoint :one
INSERT INTO checkpoints (id, thread_id, run_id, machine_id, size, meta) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: LatestCheckpoint :one
SELECT * FROM checkpoints WHERE thread_id = $1 ORDER BY created_at DESC, id DESC LIMIT 1;

-- name: ListCheckpoints :many
SELECT * FROM checkpoints WHERE thread_id = $1 ORDER BY created_at DESC, id DESC;

-- name: DeleteCheckpoint :exec
DELETE FROM checkpoints WHERE id = $1;

-- name: ExpiredCheckpoints :many
-- Checkpoints of threads resolved before the cutoff.
SELECT c.* FROM checkpoints c JOIN threads t ON t.id = c.thread_id
WHERE t.state = 'done' AND t.updated_at < sqlc.arg(cutoff)::timestamptz;
