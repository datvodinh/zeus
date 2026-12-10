-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: CreateUser :exec
INSERT INTO users (id, name, workspace_id) VALUES ($1, $2, $3);

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: FirstUser :one
SELECT * FROM users ORDER BY created_at LIMIT 1;

-- name: AddPasskey :exec
INSERT INTO passkeys (id, user_id, credential) VALUES ($1, $2, $3);

-- name: UpdatePasskey :exec
UPDATE passkeys SET credential = $2 WHERE id = $1;

-- name: ListPasskeys :many
SELECT * FROM passkeys WHERE user_id = $1 ORDER BY created_at;

-- name: AddRecoveryCode :exec
INSERT INTO recovery_codes (user_id, code_hash) VALUES ($1, $2);

-- name: CountRecoveryCodes :one
SELECT count(*)::int FROM recovery_codes WHERE user_id = $1 AND used_at IS NULL;

-- name: UseRecoveryCode :one
UPDATE recovery_codes SET used_at = now() WHERE code_hash = $1 AND used_at IS NULL RETURNING user_id;

-- name: CreateWebSession :exec
INSERT INTO web_sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: GetWebSession :one
SELECT s.user_id, u.name FROM web_sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: DeleteWebSession :exec
DELETE FROM web_sessions WHERE token_hash = $1;

-- name: CreateUserWith :exec
INSERT INTO users (id, name, email, github_id, github_login, apple_sub, workspace_id) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: UserByEmail :one
SELECT * FROM users WHERE lower(email) = lower($1);

-- name: UserByGitHub :one
SELECT * FROM users WHERE github_id = $1;

-- name: UserByApple :one
SELECT * FROM users WHERE apple_sub = $1;

-- name: SetUserEmail :exec
UPDATE users SET email = $2 WHERE id = $1;

-- name: LinkGitHub :exec
UPDATE users SET github_id = $2, github_login = $3 WHERE id = $1;

-- name: LinkApple :exec
UPDATE users SET apple_sub = $2 WHERE id = $1;

-- name: PutEmailCode :exec
INSERT INTO email_codes (email, code_hash, attempts, expires_at) VALUES (lower($1), $2, 0, $3)
ON CONFLICT (email) DO UPDATE SET code_hash = $2, attempts = 0, expires_at = $3;

-- name: GetEmailCode :one
SELECT * FROM email_codes WHERE email = lower($1);

-- name: BumpEmailCode :exec
UPDATE email_codes SET attempts = attempts + 1 WHERE email = lower($1);

-- name: DeleteEmailCode :exec
DELETE FROM email_codes WHERE email = lower($1);

-- name: CreateWebSessionMFA :exec
INSERT INTO web_sessions (token_hash, user_id, expires_at, mfa_ok) VALUES ($1, $2, $3, $4);

-- name: GetWebSessionFull :one
SELECT s.user_id, s.mfa_ok, s.stepup_at, u.name, u.workspace_id FROM web_sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: SetSessionMFA :exec
UPDATE web_sessions SET mfa_ok = true WHERE token_hash = $1;

-- name: SetSessionStepUp :exec
UPDATE web_sessions SET stepup_at = now() WHERE token_hash = $1;

-- name: CountPasskeys :one
SELECT count(*)::int FROM passkeys WHERE user_id = $1;

-- name: SetSessionDeviceKey :execrows
UPDATE web_sessions SET device_key = $2 WHERE token_hash = $1 AND device_key IS NULL;

-- name: GetSessionDeviceKey :one
SELECT device_key FROM web_sessions WHERE token_hash = $1 AND expires_at > now();
