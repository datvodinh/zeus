-- name: NextSeq :one
INSERT INTO stream_heads (stream, seq) VALUES ($1, 1)
ON CONFLICT (stream) DO UPDATE SET seq = stream_heads.seq + 1 RETURNING seq;

-- name: InsertEvent :exec
INSERT INTO events (stream, seq, id, kind, ts, body) VALUES ($1, $2, $3, $4, $5, $6);

-- name: EventsSince :many
SELECT * FROM events WHERE stream = $1 AND seq > $2 ORDER BY seq LIMIT $3;

-- name: LastEvents :many
SELECT * FROM (SELECT * FROM events WHERE stream = $1 AND kind = ANY($2::text[]) ORDER BY seq DESC LIMIT $3) e ORDER BY seq;

-- name: StreamHead :one
SELECT coalesce((SELECT seq FROM stream_heads WHERE stream = $1), 0)::bigint;

-- name: StepEvents :many
-- A thread's steps in order; step n is the nth (steps are never compacted: each has its own id).
SELECT * FROM events WHERE stream = $1 AND kind = 'step' ORDER BY seq OFFSET sqlc.arg(after)::int LIMIT sqlc.arg(lim)::int;

-- name: EventsByID :many
-- Every event with one merge key in a stream, in order: a message, its streamed appends and its later changes.
SELECT * FROM events WHERE stream = $1 AND id = $2 ORDER BY seq;
