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
