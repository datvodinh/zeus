-- name: ProjectMemory :many
-- Every entry of one project, whatever its status: what its files are made from.
SELECT * FROM memory_entries WHERE project_id = $1 ORDER BY created_at, id;

-- name: SetMemoryFile :exec
UPDATE memory_entries SET path = $2, mirrored = $3 WHERE id = $1;

-- name: SetMemoryPull :exec
UPDATE memory_entries SET pull = $2 WHERE id = $1;

-- name: MemoryFromFile :one
-- An entry as a file in the repository says it, the file being newer than what was written.
UPDATE memory_entries SET body = $2, kind = $3, subject = $4, pinned = $5, expires_at = $6, due_at = $7, status = $8,
  path = $9, mirrored = $10, actor = 'repository', version = version + 1, updated_at = now()
WHERE id = $1 RETURNING *;

-- name: CopyWorkspaceMemory :execrows
-- Workspace memory moves into each project (ADR 0009): a copy for every project that has none of it yet.
INSERT INTO memory_entries (id, project_id, env, kind, subject, body, pinned, status, actor, trust, cite, expires_at, due_at, copied_from)
SELECT 'mem_' || substr(md5(m.id || ':' || p.id), 1, 20), p.id, m.env, m.kind, m.subject, m.body, m.pinned, 'active', m.actor,
  m.trust, m.cite, m.expires_at, m.due_at, m.id
FROM memory_entries m CROSS JOIN projects p
WHERE m.project_id IS NULL AND m.status = 'active'
  AND NOT EXISTS (SELECT 1 FROM memory_entries c WHERE c.project_id = p.id AND c.copied_from = m.id);

-- name: RetireWorkspaceMemory :exec
UPDATE memory_entries SET status = 'moved', updated_at = now() WHERE project_id IS NULL AND status = 'active';

-- name: MemoryProjects :many
-- Projects with a repository: their memory is files.
SELECT id FROM projects WHERE repository <> '' ORDER BY id;
