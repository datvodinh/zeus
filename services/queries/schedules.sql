-- name: PutSchedule :exec
INSERT INTO schedules (id, project_id, body, state, next_run_at) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET body = $3, state = $4, next_run_at = $5;

-- name: GetSchedule :one
SELECT * FROM schedules WHERE id = $1;

-- name: ListSchedules :many
SELECT * FROM schedules WHERE project_id = $1 ORDER BY created_at;

-- name: DeleteSchedule :exec
DELETE FROM schedules WHERE id = $1;

-- name: ClaimDueSchedules :many
-- Every broker replica ticks; SKIP LOCKED makes each due schedule fire once.
SELECT * FROM schedules WHERE state = 'active' AND next_run_at <= now() ORDER BY next_run_at LIMIT 20 FOR UPDATE SKIP LOCKED;

-- name: SetScheduleNext :exec
UPDATE schedules SET next_run_at = $2 WHERE id = $1;

-- name: AddScheduleRun :one
INSERT INTO schedule_runs (id, schedule_id, for_at, state, attempt) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (schedule_id, for_at, attempt) DO NOTHING RETURNING *;

-- name: UpdateScheduleRun :exec
UPDATE schedule_runs SET state = $2, machine_id = coalesce(sqlc.narg(machine_id), machine_id), thread_id = coalesce(sqlc.narg(thread_id), thread_id),
  exit_code = $3, log = CASE WHEN sqlc.arg(log)::text = '' THEN log ELSE sqlc.arg(log)::text END,
  started_at = coalesce(started_at, CASE WHEN $2 = 'running' THEN now() END),
  ended_at = CASE WHEN $2 IN ('succeeded', 'failed', 'timed_out', 'missed', 'skipped') THEN now() ELSE ended_at END
WHERE id = $1;

-- name: GetScheduleRun :one
SELECT * FROM schedule_runs WHERE id = $1;

-- name: ListScheduleRuns :many
SELECT r.*, coalesce(m.name, '') AS machine_name FROM schedule_runs r LEFT JOIN machines m ON m.id = r.machine_id
WHERE r.schedule_id = $1 ORDER BY r.for_at DESC, r.attempt DESC LIMIT 50;

-- name: RunningScheduleRuns :many
SELECT * FROM schedule_runs WHERE schedule_id = $1 AND state IN ('queued', 'running');

-- name: ScheduleRunByThread :one
SELECT * FROM schedule_runs WHERE thread_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: ListAllSchedules :many
SELECT * FROM schedules ORDER BY project_id, created_at;
