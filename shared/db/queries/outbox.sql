-- name: PutOutbox :execrows
-- Puts a message at the end of the sender's line; no row when another took that place first.
INSERT INTO project_outbox (project_id, n, to_project, text, created_at)
SELECT sqlc.arg(project_id)::text, coalesce(max(o.n), 0) + 1, sqlc.arg(to_project)::text, sqlc.arg(text)::text, sqlc.arg(created_at)::timestamptz
FROM project_outbox o WHERE o.project_id = sqlc.arg(project_id)::text
ON CONFLICT DO NOTHING;

-- name: PutOutboxAgain :exec
-- A message taken to be sent that did not go returns to its place.
INSERT INTO project_outbox (project_id, n, to_project, text, created_at) VALUES ($1, $2, $3, $4, $5);

-- name: ListOutbox :many
SELECT * FROM project_outbox ORDER BY project_id, n;

-- name: OutboxTo :one
SELECT count(*) FROM project_outbox WHERE project_id = $1 AND to_project = $2;

-- name: TakeOutbox :execrows
DELETE FROM project_outbox WHERE project_id = $1 AND n = $2;
