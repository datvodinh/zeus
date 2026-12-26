-- name: CreateThread :one
-- One that works has something to do from the start.
INSERT INTO threads (id, project_id, parent_id, title, goal, state, in_turn, needs, harness, provider, model, schedule_label)
VALUES ($1, $2, $3, $4, $5, $6, $6 = 'working', $7, $8, $9, $10, $11) RETURNING *;

-- name: GetThread :one
SELECT * FROM threads WHERE id = $1;

-- name: ListThreads :many
SELECT * FROM threads WHERE project_id = $1 AND ($2::text = '' OR state = $2) AND harness <> 'script' ORDER BY updated_at DESC;

-- name: ListThreadsByState :many
SELECT * FROM threads WHERE state = ANY($1::text[]) ORDER BY created_at;

-- name: StrayThreads :many
-- The threads that have something to do and nobody who works on it, all of them or one: whoever was about to give them a
-- run was stopped before that. What was said before a thread was resolved is not to do any more.
SELECT t.* FROM threads t WHERE (sqlc.arg(id)::text = '' OR t.id = sqlc.arg(id)) AND t.state NOT IN ('paused', 'done', 'failed')
  AND NOT EXISTS (SELECT 1 FROM runs r WHERE r.thread_id = t.id AND r.state IN ('queued', 'starting', 'running', 'handing_off'))
  AND (t.in_turn
    OR EXISTS (SELECT 1 FROM agent_mail m WHERE m.agent = t.id AND coalesce(m.item->>'do', '') IN ('', 'go on')
      AND NOT EXISTS (SELECT 1 FROM agent_mail s WHERE s.agent = m.agent AND s.n > m.n AND s.item->>'do' = 'settle'))
    OR EXISTS (SELECT 1 FROM agent_calls c WHERE c.agent = t.id AND c.answer IS NOT NULL AND NOT c.got))
ORDER BY t.created_at;

-- name: ThreadsShownWrong :many
-- The threads that the apps were last shown otherwise than they are, on their page or on their card: whoever changed one
-- was stopped before it was shown.
SELECT t.* FROM threads t WHERE EXISTS (
  SELECT 1 FROM (VALUES ('thread:' || t.id, 'thread'), ('chat:' || t.project_id, 'card:' || t.id)) AS at (stream, id)
  CROSS JOIN LATERAL (
    SELECT coalesce(e.body->'threadState', e.body->'threadStarted')->'thread' AS thread FROM events e
    WHERE e.stream = at.stream AND e.id = at.id ORDER BY e.seq DESC LIMIT 1) AS shown
  WHERE (coalesce(shown.thread->>'state', ''), coalesce((shown.thread->>'active')::boolean, false), coalesce(shown.thread->>'reason', ''), coalesce(shown.thread->>'latest', ''))
    <> (t.state, t.in_turn, t.reason, t.latest))
ORDER BY t.created_at;

-- name: DoneThreadsAsked :many
-- The threads that are done and still have a question open.
SELECT t.* FROM threads t WHERE t.state = 'done' AND EXISTS (SELECT 1 FROM questions q WHERE q.thread_id = t.id AND q.state = 'open');

-- name: ThreadsWithEvent :many
-- A project's threads whose stream holds an event with this id and this part in its body: the threads started for a
-- chat message (their origin names it) and the threads that hold a forwarded copy of one.
SELECT t.* FROM threads t WHERE t.project_id = sqlc.arg(project)
  AND EXISTS (SELECT 1 FROM events e WHERE e.stream = 'thread:' || t.id AND e.id = sqlc.arg(event) AND e.body @> sqlc.arg(part)::jsonb)
ORDER BY t.created_at, t.id;

-- name: SetThreadState :one
-- An app keeps the record of a thread with the latest time, so each change of one is later than the last: now() would be
-- when its transaction began.
UPDATE threads SET state = $2, reason = $3, fix = $4, sign_in = '', in_turn = coalesce(sqlc.narg(in_turn), in_turn), updated_at = greatest(clock_timestamp(), updated_at + interval '1 ms')
WHERE id = $1 RETURNING *;

-- name: MoveThread :one
-- What comes of a thread's agent. No row comes back for a thread that was paused or resolved meanwhile: it stays so.
UPDATE threads SET state = $2, reason = $3, fix = $4, sign_in = '', in_turn = coalesce(sqlc.narg(in_turn), in_turn), updated_at = greatest(clock_timestamp(), updated_at + interval '1 ms')
WHERE id = $1 AND state NOT IN ('paused', 'done') RETURNING *;

-- name: SetThreadSignIn :one
UPDATE threads SET sign_in = $2, updated_at = greatest(clock_timestamp(), updated_at + interval '1 ms') WHERE id = $1 RETURNING *;

-- name: SetThreadLatest :exec
UPDATE threads SET latest = $2, updated_at = greatest(clock_timestamp(), updated_at + interval '1 ms') WHERE id = $1 AND latest <> $2;

-- name: AllowThreadMachine :exec
-- You allowed a thread a machine once: it may use that until it is resolved (Needs.granted).
UPDATE threads SET needs = jsonb_set(needs, '{granted}', coalesce(needs->'granted', '[]') || to_jsonb(sqlc.arg(machine)::text))
WHERE id = sqlc.arg(id) AND state <> 'done' AND NOT coalesce(needs->'granted', '[]') @> to_jsonb(sqlc.arg(machine)::text);

-- name: EndThreadMachines :one
-- These machines, or all of them (null), are no longer allowed to a thread.
UPDATE threads SET needs = jsonb_set(needs, '{granted}', coalesce((
  SELECT jsonb_agg(m) FROM jsonb_array_elements_text(coalesce(needs->'granted', '[]')) m WHERE m <> ALL (sqlc.arg(machines)::text[])), '[]'))
WHERE id = sqlc.arg(id) RETURNING *;

-- name: SetThreadModel :one
UPDATE threads SET model = $2, updated_at = greatest(clock_timestamp(), updated_at + interval '1 ms') WHERE id = $1 RETURNING *;

-- name: SetThreadAgent :one
-- Another agent has the thread, and goes on with it now or with the next message. How the last one was signed in, and
-- what it waited for, is nothing to it.
UPDATE threads SET harness = $2, provider = $3, model = $4, sign_in = '', in_turn = sqlc.arg(goes_on), updated_at = greatest(clock_timestamp(), updated_at + interval '1 ms'),
  state = CASE WHEN sqlc.arg(goes_on) AND state = 'paused' THEN 'working' ELSE state END,
  reason = CASE WHEN sqlc.arg(goes_on) THEN '' ELSE reason END, fix = CASE WHEN sqlc.arg(goes_on) THEN '' ELSE fix END
WHERE id = $1 RETURNING *;

-- name: CreateRun :one
INSERT INTO runs (id, thread_id, machine_id, state, harness, model) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetRun :one
SELECT * FROM runs WHERE id = $1;

-- name: ListRuns :many
SELECT r.*, coalesce(m.name, '')::text AS machine_name FROM runs r LEFT JOIN machines m ON m.id = r.machine_id
WHERE r.thread_id = $1 ORDER BY r.created_at;

-- name: LastRunWithSession :one
-- Only runs from before agents had journals have one.
SELECT * FROM runs WHERE thread_id = $1 AND native_session <> '' ORDER BY created_at DESC LIMIT 1;

-- name: ActiveRunForThread :one
SELECT * FROM runs WHERE thread_id = $1 AND state IN ('queued', 'starting', 'running', 'handing_off')
ORDER BY created_at DESC LIMIT 1;

-- name: LastRunForThread :one
SELECT * FROM runs WHERE thread_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: ActiveRunsOnMachine :many
SELECT * FROM runs WHERE machine_id = $1 AND state IN ('queued', 'starting', 'running', 'handing_off') ORDER BY created_at;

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
-- A finished or failed run never changes state again, and one that runs is not on its way to its computer any more,
-- whatever that was told twice: no row comes back.
UPDATE runs SET state = $2,
  started_at = CASE WHEN $2 = 'running' AND started_at IS NULL THEN now() ELSE started_at END,
  ended_at = CASE WHEN $2 IN ('finished', 'failed') THEN now() ELSE ended_at END
WHERE id = $1 AND state NOT IN ('finished', 'failed') AND NOT (state = 'running' AND $2 IN ('queued', 'starting')) RETURNING *;

-- name: SetRunSummary :exec
UPDATE runs SET summary = $2 WHERE id = $1;

-- name: SetRunModel :exec
UPDATE runs SET model = $2 WHERE id = $1;

-- name: SetThreadPlan :one
UPDATE threads SET plan_now = $2, plan_total = $3, plan_step = $4 WHERE id = $1 RETURNING *;

-- name: EndTurn :one
-- Between turns, unless the thread was paused, resolved or failed meanwhile.
UPDATE threads SET state = $2, in_turn = false, reason = '', fix = '', updated_at = greatest(clock_timestamp(), updated_at + interval '1 ms')
WHERE id = $1 AND state IN ('working', 'needs_you', 'review_ready') RETURNING *;

-- name: CountOpenStarted :one
-- Threads a thread started that are still open (not done or failed).
SELECT count(*)::int FROM threads WHERE parent_id = $1 AND state NOT IN ('done', 'failed');

-- name: ThreadsNow :many
-- How a project's threads stand: each with the run that it has or had last, and when that last showed something.
SELECT sqlc.embed(t), coalesce(r.state, '')::text AS run_state, coalesce(r.machine_id, '')::text AS machine,
  coalesce(m.name, '')::text AS machine_name, coalesce(e.ts, r.created_at, t.created_at)::timestamptz AS sign
FROM threads t
LEFT JOIN LATERAL (SELECT id, state, machine_id, created_at FROM runs WHERE runs.thread_id = t.id ORDER BY created_at DESC LIMIT 1) r ON true
LEFT JOIN LATERAL (SELECT ts FROM events WHERE stream = 'thread:' || t.id AND events.id LIKE r.id || ':%' ORDER BY seq DESC LIMIT 1) e ON true
LEFT JOIN machines m ON m.id = r.machine_id
WHERE t.project_id = $1 AND t.harness <> 'script' ORDER BY t.updated_at DESC;

-- name: ListThreadTrees :many
-- A project's threads with the computer of each one's latest run, where its work folder is: the editor's trees.
SELECT t.*, coalesce(r.machine_id, '')::text AS tree_machine, coalesce(m.name, '')::text AS tree_machine_name
FROM threads t
LEFT JOIN LATERAL (SELECT machine_id FROM runs WHERE runs.thread_id = t.id ORDER BY created_at DESC LIMIT 1) r ON true
LEFT JOIN machines m ON m.id = r.machine_id
WHERE t.project_id = $1 AND t.harness <> 'script'
ORDER BY t.created_at DESC;
