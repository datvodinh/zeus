-- name: GetArtifact :one
SELECT * FROM artifacts WHERE project_id = $1 AND name = $2;

-- name: ListArtifacts :many
SELECT * FROM artifacts WHERE project_id = $1 ORDER BY updated_at DESC, name;

-- name: InsertArtifact :one
INSERT INTO artifacts (project_id, name, kind, title, thread_id)
VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING RETURNING *;

-- name: SetArtifactLive :one
-- The next version goes live only over the version it was made from.
UPDATE artifacts SET version = sqlc.arg(version), kind = sqlc.arg(kind), title = sqlc.arg(title), updated_at = now()
WHERE project_id = sqlc.arg(project_id) AND name = sqlc.arg(name) AND version = sqlc.arg(version) - 1 RETURNING *;

-- name: InsertArtifactVersion :exec
INSERT INTO artifact_versions (project_id, name, version, kind, title, note, entry, files, size, excerpt, thread_id, run_id, actor)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: GetArtifactVersion :one
SELECT * FROM artifact_versions WHERE project_id = $1 AND name = $2 AND version = $3;

-- name: ArtifactsSize :one
SELECT coalesce(sum(size), 0)::bigint FROM artifact_versions WHERE project_id = $1;

-- name: ArtifactVersionsSince :one
SELECT count(*) FROM artifact_versions WHERE project_id = $1 AND name = $2 AND created_at > $3;

-- name: ListArtifactsLive :many
-- Every artifact of a project with its live version, newest first.
SELECT a.project_id, a.name, a.thread_id, a.created_at, a.updated_at, v.version, v.kind, v.title, v.note, v.entry,
       v.size, v.excerpt
FROM artifacts a
JOIN artifact_versions v ON v.project_id = a.project_id AND v.name = a.name AND v.version = a.version
WHERE a.project_id = $1
ORDER BY a.updated_at DESC, a.name;
