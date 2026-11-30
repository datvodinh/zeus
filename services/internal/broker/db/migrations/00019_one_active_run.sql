-- +goose Up
-- A thread has one active run at a time (docs/threads.md, docs/formal/Runs.tla). Older rows that break it keep only
-- their newest active run; the unique index then refuses a second one.
UPDATE runs r SET state = 'failed', ended_at = coalesce(ended_at, now())
WHERE r.state IN ('queued', 'starting', 'running', 'handing_off')
  AND EXISTS (
    SELECT 1 FROM runs n
    WHERE n.thread_id = r.thread_id AND n.state IN ('queued', 'starting', 'running', 'handing_off')
      AND (n.created_at, n.id) > (r.created_at, r.id)
  );
CREATE UNIQUE INDEX runs_one_active ON runs(thread_id) WHERE state IN ('queued', 'starting', 'running', 'handing_off');

-- +goose Down
DROP INDEX runs_one_active;
