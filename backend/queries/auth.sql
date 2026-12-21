-- name: CreateUser :exec
INSERT INTO users (id, name, email, password_hash, status, must_change_password, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetUserByEmail :one
SELECT id, name, email, password_hash, avatar_url, status, must_change_password, email_verified_at, created_at, updated_at
FROM users
WHERE email = ?
LIMIT 1;

-- name: GetUserByID :one
SELECT id, name, email, password_hash, avatar_url, status, must_change_password, email_verified_at, created_at, updated_at
FROM users
WHERE id = ?
LIMIT 1;

-- name: UpdateUserProfile :exec
UPDATE users
SET name = ?, avatar_url = ?, updated_at = ?
WHERE id = ?;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = ?, must_change_password = ?, updated_at = ?
WHERE id = ?;

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, token_hash, expires_at, created_at)
VALUES (?, ?, ?, ?, ?);

-- name: GetSessionByTokenHash :one
SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
FROM sessions
WHERE token_hash = ?
LIMIT 1;

-- name: RevokeSessionByID :exec
UPDATE sessions
SET revoked_at = ?
WHERE id = ? AND revoked_at IS NULL;

-- name: RevokeOtherUserSessions :exec
UPDATE sessions
SET revoked_at = ?
WHERE user_id = ? AND id != ? AND revoked_at IS NULL;
