-- name: InsertMemory :one
INSERT INTO memory_entries (id, project_id, env, kind, subject, body, pinned, status, supersedes, actor, trust, thread_id, cite, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING *;

-- name: GetMemory :one
SELECT * FROM memory_entries WHERE id = $1;

-- name: ListMemory :many
-- A project's entries plus workspace entries, newest first. Empty status lists every status.
SELECT * FROM memory_entries
WHERE (project_id = sqlc.arg(project)::text OR project_id IS NULL)
  AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
  AND (expires_at IS NULL OR expires_at > now())
ORDER BY pinned DESC, updated_at DESC
LIMIT sqlc.arg(lim)::int;

-- name: MemoryBySubject :many
SELECT * FROM memory_entries
WHERE (project_id = sqlc.arg(project)::text OR project_id IS NULL) AND subject = sqlc.arg(subject)::text AND status = 'active'
ORDER BY updated_at DESC;

-- name: UpdateMemory :one
-- Edits an entry in place when the caller saw the current version (optimistic concurrency).
UPDATE memory_entries SET body = $3, kind = $4, subject = $5, pinned = $6, actor = $7, trust = $8, thread_id = $9,
  cite = $10, expires_at = $11, version = version + 1, updated_at = now()
WHERE id = $1 AND version = $2 RETURNING *;

-- name: SetMemoryStatus :one
UPDATE memory_entries SET status = $2, superseded_by = $3, updated_at = now() WHERE id = $1 RETURNING *;

-- name: InsertMemoryVersion :exec
INSERT INTO memory_versions (entry_id, version, body, actor, updated_at) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT DO NOTHING;

-- name: MemoryVersions :many
SELECT * FROM memory_versions WHERE entry_id = $1 ORDER BY version DESC;

-- name: CountPinned :one
SELECT count(*) FROM memory_entries
WHERE ((sqlc.arg(project)::text = '' AND project_id IS NULL) OR project_id = sqlc.arg(project)::text) AND pinned AND status = 'active';

-- name: CountProposals :one
SELECT count(*) FROM memory_entries WHERE project_id = $1 AND thread_id = $2 AND status = 'proposed' AND created_at > now() - interval '1 hour';

-- name: SetMemoryDue :one
UPDATE memory_entries SET due_at = $2, reminded_at = NULL WHERE id = $1 RETURNING *;

-- name: DueCommitments :many
-- Commitments whose time has come and that have not woken the coordinator yet.
SELECT * FROM memory_entries
WHERE kind = 'commitment' AND status = 'active' AND reminded_at IS NULL AND due_at IS NOT NULL AND due_at <= now() AND project_id IS NOT NULL
ORDER BY due_at LIMIT 50;

-- name: MarkReminded :exec
UPDATE memory_entries SET reminded_at = now() WHERE id = $1;

-- name: StaleProposals :exec
-- Upkeep: proposals nobody reviewed in a week are rejected.
UPDATE memory_entries SET status = 'rejected', updated_at = now()
WHERE status = 'proposed' AND created_at < now() - interval '7 days';

-- name: FoldDuplicates :many
-- Upkeep: of active entries with the same scope, kind and text, the newest stays and the others point to it.
WITH ranked AS (
  SELECT id, first_value(id) OVER w AS keep, row_number() OVER w AS n
  FROM memory_entries
  WHERE status = 'active'
  WINDOW w AS (PARTITION BY coalesce(project_id, ''), env, kind, lower(btrim(body)) ORDER BY updated_at DESC, id DESC)
)
UPDATE memory_entries m SET status = 'superseded', superseded_by = ranked.keep, updated_at = now()
FROM ranked WHERE m.id = ranked.id AND ranked.n > 1
RETURNING m.id, m.project_id;

-- name: CrowdedSubjects :many
-- Upkeep: subjects in a project with more than 3 active entries, for the coordinator to merge.
SELECT project_id::text AS project, subject, count(*) AS n FROM memory_entries
WHERE status = 'active' AND project_id IS NOT NULL AND kind <> 'rule'
GROUP BY project_id, subject HAVING count(*) > 3 ORDER BY project_id, subject;

-- name: OverdueCommitments :many
-- Upkeep: commitments still open a week past their time.
SELECT * FROM memory_entries
WHERE kind = 'commitment' AND status = 'active' AND due_at IS NOT NULL AND due_at < now() - interval '7 days' AND project_id IS NOT NULL
ORDER BY project_id, due_at;
