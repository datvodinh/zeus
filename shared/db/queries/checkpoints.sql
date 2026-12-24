-- name: AddCheckpoint :one
INSERT INTO checkpoints (id, thread_id, run_id, machine_id, size, meta) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: LatestCheckpoint :one
-- The first of ListCheckpoints.
SELECT c.* FROM checkpoints c LEFT JOIN runs r ON r.id = c.run_id WHERE c.thread_id = $1
ORDER BY r.created_at DESC NULLS LAST, coalesce((c.meta->>'line')::bigint, 0) DESC, c.created_at DESC, c.id DESC LIMIT 1;

-- name: ListCheckpoints :many
-- The newest work first: that of the last run, after the last line of its agent's journal. A computer can send its work
-- long after another one has gone on.
SELECT c.* FROM checkpoints c LEFT JOIN runs r ON r.id = c.run_id WHERE c.thread_id = $1
ORDER BY r.created_at DESC NULLS LAST, coalesce((c.meta->>'line')::bigint, 0) DESC, c.created_at DESC, c.id DESC;

-- name: DeleteCheckpoint :exec
DELETE FROM checkpoints WHERE id = $1;

-- name: ExpiredCheckpoints :many
-- Checkpoints of threads resolved before the cutoff.
SELECT c.* FROM checkpoints c JOIN threads t ON t.id = c.thread_id
WHERE t.state = 'done' AND t.updated_at < sqlc.arg(cutoff)::timestamptz;
