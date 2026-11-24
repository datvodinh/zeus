-- name: AddCapabilityCall :exec
INSERT INTO capability_calls (id, machine_id, thread_id, command, call, write, status)
VALUES ($1, $2, $3, $4, $5, $6, 'running');

-- name: FinishCapabilityCall :exec
UPDATE capability_calls SET status = $2, rows = $3 WHERE id = $1;

-- name: RecentCapabilityCalls :many
SELECT c.*, coalesce(t.title, '')::text AS thread_title FROM capability_calls c
LEFT JOIN threads t ON t.id = c.thread_id
WHERE c.machine_id = $1 ORDER BY c.created_at DESC LIMIT 20;

-- name: CountThreadCallsSince :one
SELECT count(*) FROM capability_calls WHERE thread_id = $1 AND created_at > $2;

-- name: GetCapabilityCall :one
SELECT * FROM capability_calls WHERE id = $1;
