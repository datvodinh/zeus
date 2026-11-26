-- name: ListFiles :many
SELECT * FROM project_files WHERE project_id = $1 ORDER BY path;

-- name: GetFile :one
SELECT * FROM project_files WHERE project_id = $1 AND path = $2;

-- name: InsertFile :one
INSERT INTO project_files (project_id, path, blob, sha256, size, actor, thread_id)
VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT DO NOTHING RETURNING *;

-- name: UpdateFile :one
-- A new version, only over the version the writer saw.
UPDATE project_files SET blob = $4, sha256 = $5, size = $6, actor = $7, thread_id = $8, version = version + 1, updated_at = now()
WHERE project_id = $1 AND path = $2 AND version = $3 RETURNING *;

-- name: RenameFile :one
UPDATE project_files SET path = sqlc.arg(to_path), version = version + 1, updated_at = now()
WHERE project_id = sqlc.arg(project_id) AND path = sqlc.arg(path) RETURNING *;

-- name: DeleteFileRow :exec
DELETE FROM project_files WHERE project_id = $1 AND path = $2;

-- name: ProjectFilesSize :one
SELECT coalesce(sum(size), 0)::bigint FROM project_files WHERE project_id = $1;
