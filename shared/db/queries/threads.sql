-- name: CreateThread :one
INSERT INTO threads (id, project_id, parent_id, title, goal, state, needs, harness, provider, model, schedule_label)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING *;

-- name: GetThread :one
SELECT * FROM threads WHERE id = $1;

-- name: ListThreads :many
SELECT * FROM threads WHERE project_id = $1 AND ($2::text = '' OR state = $2) AND harness <> 'script' ORDER BY updated_at DESC;

-- name: ListThreadsByState :many
SELECT * FROM threads WHERE state = ANY($1::text[]) ORDER BY created_at;

-- name: ThreadsWithEvent :many
-- A project's threads whose stream holds an event with this id and this part in its body: the threads started for a
-- chat message (their origin names it) and the threads that hold a forwarded copy of one.
SELECT t.* FROM threads t WHERE t.project_id = sqlc.arg(project)
  AND EXISTS (SELECT 1 FROM events e WHERE e.stream = 'thread:' || t.id AND e.id = sqlc.arg(event) AND e.body @> sqlc.arg(part)::jsonb)
ORDER BY t.created_at, t.id;

-- name: SetThreadState :one
UPDATE threads SET state = $2, reason = $3, fix = $4, sign_in = '', in_turn = coalesce(sqlc.narg(in_turn), in_turn), updated_at = now()
WHERE id = $1 RETURNING *;

-- name: MoveThread :one
-- What comes of a thread's agent. No row comes back for a thread that was paused or resolved meanwhile: it stays so.
UPDATE threads SET state = $2, reason = $3, fix = $4, sign_in = '', in_turn = coalesce(sqlc.narg(in_turn), in_turn), updated_at = now()
WHERE id = $1 AND state NOT IN ('paused', 'done') RETURNING *;

-- name: SetThreadSignIn :one
UPDATE threads SET sign_in = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: SetThreadLatest :exec
UPDATE threads SET latest = $2, updated_at = now() WHERE id = $1;

-- name: SetThreadModel :one
UPDATE threads SET model = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: CreateRun :one
INSERT INTO runs (id, thread_id, machine_id, state, harness, model, prompt, core) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: GetRun :one
SELECT * FROM runs WHERE id = $1;

-- name: ListRuns :many
SELECT r.*, coalesce(m.name, '')::text AS machine_name FROM runs r LEFT JOIN machines m ON m.id = r.machine_id
WHERE r.thread_id = $1 ORDER BY r.created_at;

-- name: ActiveRunForThread :one
SELECT * FROM runs WHERE thread_id = $1 AND state IN ('queued', 'starting', 'running', 'handing_off')
ORDER BY created_at DESC LIMIT 1;

-- name: LastRunForThread :one
SELECT * FROM runs WHERE thread_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: ActiveRunsOnMachine :many
SELECT * FROM runs WHERE machine_id = $1 AND state IN ('queued', 'starting', 'running', 'handing_off');

-- name: LastRunAtOnMachine :one
-- When the machine's latest agent run or scheduled script ended (or started, while it runs); the epoch when it never ran one.
SELECT coalesce(max(t), 'epoch'::timestamptz)::timestamptz AS at FROM (
  SELECT coalesce(ended_at, started_at, created_at) AS t FROM runs WHERE runs.machine_id = $1
  UNION ALL
  SELECT coalesce(ended_at, started_at) AS t FROM schedule_runs WHERE schedule_runs.machine_id = $1::text
) AS activity;

-- name: CountActiveRunsByHarness :one
-- Busy runs only: a session idling after its turn, or waiting for you to sign in, holds no subscription slot.
SELECT count(*) FROM runs r JOIN threads t ON t.id = r.thread_id
WHERE r.harness = $1 AND r.state IN ('starting', 'running') AND t.in_turn AND t.sign_in = '';

-- name: CountBusyRunsOnMachine :one
SELECT count(*) FROM runs r JOIN threads t ON t.id = r.thread_id
-- A process idling between turns does not make its computer busy.
WHERE r.machine_id = $1 AND r.state IN ('queued', 'starting', 'running', 'handing_off') AND t.in_turn;

-- name: SetRunState :one
-- A finished or failed run never changes state again: no row comes back for one.
UPDATE runs SET state = $2,
  started_at = CASE WHEN $2 = 'running' AND started_at IS NULL THEN now() ELSE started_at END,
  ended_at = CASE WHEN $2 IN ('finished', 'failed') THEN now() ELSE ended_at END
WHERE id = $1 AND state NOT IN ('finished', 'failed') RETURNING *;

-- name: SetRunNative :exec
UPDATE runs SET native_session = $2 WHERE id = $1;

-- name: SetRunSummary :exec
-- A run with a summary has begun, so the words it was started with go (AdvanceRunDseq).
UPDATE runs SET summary = CASE WHEN sqlc.arg(summary)::text = '' THEN summary ELSE sqlc.arg(summary) END,
  prompt = CASE WHEN sqlc.arg(summary)::text = '' THEN prompt ELSE '' END,
  native_session = CASE WHEN sqlc.arg(native)::text = '' THEN native_session ELSE sqlc.arg(native) END WHERE id = sqlc.arg(id);

-- name: AdvanceRunDseq :execrows
-- The agent has begun: it has the words it was started with.
UPDATE runs SET last_dseq = $2, prompt = '' WHERE id = $1 AND last_dseq < $2;

-- name: SetRunModel :exec
UPDATE runs SET model = $2 WHERE id = $1;

-- name: SetThreadPlan :one
UPDATE threads SET plan_now = $2, plan_total = $3, plan_step = $4 WHERE id = $1 RETURNING *;

-- name: EndTurn :one
-- Between turns, unless the thread was paused, resolved or failed meanwhile.
UPDATE threads SET state = $2, in_turn = false, reason = '', fix = '', updated_at = now()
WHERE id = $1 AND state IN ('working', 'needs_you', 'review_ready') RETURNING *;

-- name: CountOpenStarted :one
-- Threads a thread started that are still open (not done or failed).
SELECT count(*)::int FROM threads WHERE parent_id = $1 AND state NOT IN ('done', 'failed');

-- name: ListThreadTrees :many
-- A project's threads with the computer of each one's latest run, where its work folder is: the editor's trees.
SELECT t.*, coalesce(r.machine_id, '')::text AS tree_machine, coalesce(m.name, '')::text AS tree_machine_name
FROM threads t
LEFT JOIN LATERAL (SELECT machine_id FROM runs WHERE runs.thread_id = t.id ORDER BY created_at DESC LIMIT 1) r ON true
LEFT JOIN machines m ON m.id = r.machine_id
WHERE t.project_id = $1 AND t.harness <> 'script'
ORDER BY t.created_at DESC;
