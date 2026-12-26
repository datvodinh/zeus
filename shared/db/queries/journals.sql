-- name: OpenJournal :one
-- An agent's journal, made when it has none, and held until the transaction ends.
INSERT INTO agent_journals (agent, project_id) VALUES ($1, $2)
ON CONFLICT (agent) DO UPDATE SET project_id = EXCLUDED.project_id RETURNING *;

-- name: GetJournal :one
SELECT * FROM agent_journals WHERE agent = $1;

-- name: GiveJournal :exec
-- From here on only this run adds to it.
UPDATE agent_journals SET run = $2 WHERE agent = $1;

-- name: LetJournalGo :exec
-- This run adds nothing more to it, and no other one has it yet.
UPDATE agent_journals SET run = '' WHERE agent = $1 AND run = $2;

-- name: OverWithAgent :many
-- The runs of a computer that are over and still have their agent, without those that it says are there.
SELECT r.* FROM agent_journals j JOIN runs r ON r.id = j.run
WHERE r.machine_id = sqlc.arg(machine) AND r.state IN ('finished', 'failed') AND r.id <> ALL(sqlc.arg(here)::text[]);

-- name: AdvanceJournal :execrows
-- No row when another run has the agent by now, or somebody else added these lines first.
UPDATE agent_journals SET n = sqlc.arg(upto), ended = sqlc.arg(ended), waits = sqlc.arg(waits)::text[], idle = sqlc.arg(idle)
WHERE agent = sqlc.arg(agent) AND run = sqlc.arg(run) AND n = sqlc.arg(after);

-- name: AddJournalLines :exec
INSERT INTO agent_lines (agent, n, run, line)
SELECT sqlc.arg(agent)::text, sqlc.arg(after)::bigint + k, (sqlc.arg(runs)::text[])[k], (sqlc.arg(lines)::bytea[])[k]
FROM generate_series(1, sqlc.arg(count)::int) AS k;

-- name: JournalLines :many
SELECT line FROM agent_lines WHERE agent = $1 AND n > $2 ORDER BY n LIMIT $3;

-- name: LastLineRun :one
-- Whose the last line is.
SELECT run FROM agent_lines WHERE agent = $1 ORDER BY n DESC LIMIT 1;

-- name: PutMail :exec
-- After everything that waits. Said twice, it waits once.
INSERT INTO agent_mail (agent, n, id, item)
SELECT sqlc.arg(agent)::text, coalesce(max(m.n), 0) + 1, sqlc.arg(id)::text, sqlc.arg(item)::jsonb
FROM agent_mail m WHERE m.agent = sqlc.arg(agent)::text
ON CONFLICT DO NOTHING;

-- name: PutMailFirst :exec
-- Before everything that waits.
INSERT INTO agent_mail (agent, n, id, item)
SELECT sqlc.arg(agent)::text, coalesce(min(m.n), 1) - 1, sqlc.arg(id)::text, sqlc.arg(item)::jsonb
FROM agent_mail m WHERE m.agent = sqlc.arg(agent)::text
ON CONFLICT DO NOTHING;

-- name: ListMail :many
SELECT id, item FROM agent_mail WHERE agent = $1 ORDER BY n;

-- name: DropMail :exec
DELETE FROM agent_mail WHERE agent = sqlc.arg(agent) AND id = ANY(sqlc.arg(ids)::text[]);

-- name: AddCall :execrows
-- No row when the call is there, or is for nobody: the journal is held, so its turn does not end meanwhile.
INSERT INTO agent_calls (agent, id, line)
SELECT j.agent, sqlc.arg(id)::text, sqlc.arg(line)::bigint FROM agent_journals j
WHERE j.agent = sqlc.arg(agent) AND j.run = sqlc.arg(run) AND (sqlc.arg(line)::bigint > j.ended OR sqlc.arg(id)::text = ANY(j.waits))
FOR SHARE ON CONFLICT DO NOTHING;

-- name: GetCall :one
SELECT * FROM agent_calls WHERE agent = $1 AND id = $2;

-- name: AnswerCall :one
-- The first answer counts, and comes back: another one, of a project's side that was killed, may have been on its way.
UPDATE agent_calls SET answer = coalesce(answer, sqlc.arg(answer)::jsonb)
WHERE agent = sqlc.arg(agent) AND id = sqlc.arg(id) RETURNING answer;

-- name: GotAnswers :exec
UPDATE agent_calls SET got = true WHERE agent = sqlc.arg(agent) AND id = ANY(sqlc.arg(ids)::text[]);

-- name: DropCalls :exec
-- A turn ended at a line: nobody waits any more for a call before it that its end does not list.
DELETE FROM agent_calls WHERE agent = sqlc.arg(agent) AND line < sqlc.arg(ended) AND id <> ALL(sqlc.arg(waits)::text[]);

-- name: AnswerWaits :one
-- An answer is there that no line shows yet.
SELECT EXISTS (SELECT 1 FROM agent_calls WHERE agent = $1 AND answer IS NOT NULL AND NOT got);
