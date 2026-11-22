-- name: InsertRefreshToken :one
INSERT INTO refresh_tokens (id, user_id, family_id, token_hash, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
    RETURNING *;