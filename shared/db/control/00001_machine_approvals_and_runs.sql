-- +goose Up
-- The broker's own rows that sat in project tables (D6): the cards that ask you to approve a computer that wants to
-- join, and when each computer last ran something, which the broker keeps as the computers tell it.
CREATE TABLE machine_approvals (
  id          text PRIMARY KEY,
  machine_id  text NOT NULL REFERENCES machines (id) ON DELETE CASCADE,
  body        jsonb NOT NULL,
  status      text NOT NULL DEFAULT 'pending',
  decided_by  text,
  created_at  timestamptz NOT NULL DEFAULT now(),
  expires_at  timestamptz NOT NULL,
  decided_at  timestamptz
);
CREATE INDEX machine_approvals_pending ON machine_approvals (machine_id) WHERE status = 'pending';

INSERT INTO machine_approvals (id, machine_id, body, status, decided_by, created_at, expires_at, decided_at)
SELECT a.id, substr(a.pattern, 6), a.body, a.status, a.decided_by, a.created_at, a.expires_at, a.decided_at
FROM approvals a JOIN machines m ON m.id = substr(a.pattern, 6)
WHERE a.pattern LIKE 'pair|%';

CREATE TABLE machine_runs (
  machine_id  text PRIMARY KEY REFERENCES machines (id) ON DELETE CASCADE,
  last_run_at timestamptz NOT NULL
);

INSERT INTO machine_runs (machine_id, last_run_at)
SELECT r.machine_id, max(coalesce(r.ended_at, r.started_at, r.created_at))
FROM runs r JOIN machines m ON m.id = r.machine_id
GROUP BY r.machine_id;

-- +goose Down
DROP TABLE machine_runs;
DROP TABLE machine_approvals;
