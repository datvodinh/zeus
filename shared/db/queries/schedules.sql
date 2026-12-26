-- name: PutSchedule :exec
INSERT INTO schedules (id, project_id, body, state, next_run_at) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET body = $3, state = $4, next_run_at = $5;

-- name: GetSchedule :one
SELECT * FROM schedules WHERE id = $1;

-- name: ListSchedules :many
SELECT * FROM schedules WHERE project_id = $1 ORDER BY created_at;

-- name: DeleteSchedule :exec
DELETE FROM schedules WHERE id = $1;

-- name: DueSchedules :many
SELECT * FROM schedules WHERE state = 'active' AND next_run_at <= now() ORDER BY next_run_at;

-- name: SetScheduleNext :execrows
-- The next time of a schedule whose time has come, unless the schedule was changed since that was read.
UPDATE schedules SET next_run_at = sqlc.narg(next) WHERE id = $1 AND state = 'active' AND next_run_at = sqlc.arg(due);

-- name: AddScheduleRun :exec
INSERT INTO schedule_runs (id, schedule_id, for_at, state, attempt, allowed) VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (schedule_id, for_at, attempt) DO NOTHING;

-- name: StartScheduleRun :execrows
UPDATE schedule_runs SET state = 'running', thread_id = sqlc.arg(thread), started_at = $2
WHERE id = $1 AND state IN ('queued', 'running') AND thread_id IS NULL;

-- name: EndScheduleRun :execrows
UPDATE schedule_runs SET state = $2, exit_code = $3, log = $4, machine_id = $5, ended_at = $6
WHERE id = $1 AND state IN ('queued', 'running');

-- name: ListScheduleRuns :many
SELECT sqlc.embed(r), coalesce(m.name, '') AS machine_name FROM schedule_runs r LEFT JOIN machines m ON m.id = r.machine_id
WHERE r.schedule_id = $1 ORDER BY r.for_at DESC, r.attempt DESC LIMIT 50;

-- name: RunningScheduleRuns :many
SELECT * FROM schedule_runs WHERE schedule_id = $1 AND state IN ('queued', 'running');

-- name: OpenScheduleRuns :many
-- Every run that is not over, those with a thread first and then the oldest, with how its thread stands: at_work also
-- while that waits for a machine, and never_began when no machine could begin its last run.
SELECT sqlc.embed(r), sqlc.embed(s), coalesce(t.in_turn OR t.state = 'paused', false)::bool AS at_work,
  coalesce(t.state, 'failed')::text AS thread_state, coalesce(t.harness, '')::text AS harness,
  coalesce(l.machine_id, '')::text AS machine, coalesce(l.state = 'failed', false)::bool AS never_began
FROM schedule_runs r JOIN schedules s ON s.id = r.schedule_id LEFT JOIN threads t ON t.id = r.thread_id
LEFT JOIN LATERAL (SELECT u.machine_id, u.state FROM runs u WHERE u.thread_id = r.thread_id ORDER BY u.created_at DESC LIMIT 1) l ON true
WHERE r.state IN ('queued', 'running') ORDER BY r.thread_id IS NULL, r.for_at, r.attempt;

-- name: ScheduleRunByThread :one
SELECT * FROM schedule_runs WHERE thread_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: ListAllSchedules :many
SELECT * FROM schedules ORDER BY project_id, created_at;
