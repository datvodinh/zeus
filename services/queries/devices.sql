-- name: UpsertDevice :exec
INSERT INTO devices (token, user_id, session_hash, platform, topic, sandbox)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (token) DO UPDATE SET user_id = EXCLUDED.user_id, session_hash = EXCLUDED.session_hash,
  platform = EXCLUDED.platform, topic = EXCLUDED.topic, sandbox = EXCLUDED.sandbox, created_at = now();

-- name: DeleteDevice :exec
DELETE FROM devices WHERE token = $1 AND user_id = $2;

-- name: DropDevice :exec
DELETE FROM devices WHERE token = $1;

-- name: ListDevices :many
SELECT token, platform, topic, sandbox FROM devices ORDER BY created_at;
