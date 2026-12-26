-- +goose Up
-- The runs that are not over are looked at each second.
CREATE INDEX schedule_runs_open ON schedule_runs (schedule_id) WHERE state IN ('queued', 'running');

-- What a person allowed a run to run, when they had it run now: its schedule may run something else once it begins.
ALTER TABLE schedule_runs ADD COLUMN allowed text NOT NULL DEFAULT '';

-- What an earlier version lost sight of over a restart is over by now, and is not begun or told of this late.
UPDATE schedule_runs r SET ended_at = now(),
  state = coalesce((SELECT CASE t.state WHEN 'failed' THEN 'failed' ELSE 'succeeded' END FROM threads t WHERE t.id = r.thread_id), 'missed')
WHERE r.state IN ('queued', 'running') AND r.created_at < now() - interval '1 hour'
  AND NOT EXISTS (SELECT 1 FROM threads t WHERE t.id = r.thread_id AND (t.in_turn OR t.state = 'paused'));

-- +goose Down
ALTER TABLE schedule_runs DROP COLUMN allowed;
DROP INDEX schedule_runs_open;
