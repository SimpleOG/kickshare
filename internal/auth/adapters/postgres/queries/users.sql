-- name: InsertUser :one
INSERT INTO users (id, email, password_hash, roles, status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $6)
    RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: SetUserStatus :one
UPDATE users
SET status = $2,
    blocked_reason = $3,
    version = version + 1,
    updated_at = now()
WHERE id = $1
    RETURNING *;