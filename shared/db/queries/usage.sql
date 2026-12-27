-- name: UpsertUsage :one
INSERT INTO usage_meters (login, provider, utilization, window_name, resets_at, status, windows)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (login) DO UPDATE SET provider = $2, utilization = $3, window_name = $4, resets_at = $5, status = $6,
  windows = usage_meters.windows || $7, updated_at = now()
RETURNING *;

-- name: AddSpend :exec
INSERT INTO usage_meters (login, provider, spend_day, spend_today_usd)
VALUES (@login, @provider, @today::date, @usd::double precision)
ON CONFLICT (login) DO UPDATE SET
  spend_today_usd = CASE WHEN usage_meters.spend_day = @today::date THEN usage_meters.spend_today_usd + @usd::double precision ELSE @usd::double precision END,
  spend_day = @today::date, updated_at = now();

-- name: EndSpendDay :many
UPDATE usage_meters SET spend_today_usd = 0, spend_day = NULL, updated_at = now() WHERE spend_day <> @today::date RETURNING login;

-- name: ListUsage :many
SELECT * FROM usage_meters ORDER BY login;

-- name: GetUsage :one
SELECT * FROM usage_meters WHERE login = $1;
