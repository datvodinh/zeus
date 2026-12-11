-- name: HoldInput :execrows
-- Puts a message at the end of a run's line; no row when another took that place first, and the caller tries again.
INSERT INTO held_inputs (run_id, n, text, trust, steer)
SELECT sqlc.arg(run_id)::text, coalesce(max(h.n), 0) + 1, sqlc.arg(text)::text, sqlc.arg(trust)::text, sqlc.arg(steer)::boolean
FROM held_inputs h WHERE h.run_id = sqlc.arg(run_id)::text
ON CONFLICT DO NOTHING;

-- name: TakeHeldInputs :many
-- Each held message is taken once: a second taker waits for the first and finds nothing.
DELETE FROM held_inputs WHERE run_id = $1 RETURNING *;
