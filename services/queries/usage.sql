-- name: UpsertUsage :one
INSERT INTO usage_meters (login, provider, utilization, window_name, resets_at, status)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (login) DO UPDATE SET provider = $2, utilization = $3, window_name = $4, resets_at = $5, status = $6, updated_at = now()
RETURNING *;

-- name: AddSpend :one
UPDATE usage_meters SET
  spend_today_usd = CASE WHEN spend_day = current_date THEN spend_today_usd + $2 ELSE $2 END,
  spend_day = current_date, updated_at = now()
WHERE login = $1 RETURNING *;

-- name: ListUsage :many
SELECT * FROM usage_meters ORDER BY login;

-- name: GetUsage :one
SELECT * FROM usage_meters WHERE login = $1;
