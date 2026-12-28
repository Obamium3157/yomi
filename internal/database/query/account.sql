-- name: AccountExists :one
SELECT EXISTS (SELECT 1 FROM yomi.account);

-- name: CreateAccount :execrows
INSERT INTO yomi.account (login, password_hash, timezone)
VALUES ($1, $2, $3) ON CONFLICT (id) DO NOTHING;

-- name: GetAccount :one
SELECT * FROM yomi.account WHERE id = 1;

-- name: LockAccount :one
SELECT * FROM yomi.account WHERE id = 1 FOR UPDATE;

-- name: SetPassword :exec
UPDATE yomi.account SET password_hash = $1 WHERE id = 1;

-- name: SetTimezone :one
UPDATE yomi.account SET timezone = $1 WHERE id = 1 RETURNING *;

-- name: CreateSession :exec
INSERT INTO yomi.session (token_hash, account_id, expires_at) VALUES ($1, 1, $2);

-- name: AuthenticateSession :one
SELECT a.* FROM yomi.account a JOIN yomi.session s ON s.account_id = a.id
WHERE s.token_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > $2;

-- name: RevokeSession :exec
UPDATE yomi.session SET revoked_at = $2 WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeAllSessions :exec
UPDATE yomi.session SET revoked_at = $1 WHERE revoked_at IS NULL;

-- name: TakeLoginAttempt :one
INSERT INTO yomi.login_limit (id, window_start, attempts) VALUES (1, sqlc.arg(now), 1)
ON CONFLICT (id) DO UPDATE SET
    window_start = CASE WHEN yomi.login_limit.window_start <= sqlc.arg(window_cutoff)
        THEN sqlc.arg(now) ELSE yomi.login_limit.window_start END,
    attempts = CASE WHEN yomi.login_limit.window_start <= sqlc.arg(window_cutoff)
        THEN 1 ELSE yomi.login_limit.attempts + 1 END
WHERE yomi.login_limit.window_start <= sqlc.arg(window_cutoff) OR yomi.login_limit.attempts < 10
RETURNING attempts;

-- name: ListLanguages :many
SELECT * FROM yomi.language ORDER BY name, id;
