
-- name: InsertRefreshToken :one
INSERT into refresh_tokens(
    token,
    created_at,
    updated_at,
    expires_at,
    revoked_at,
    user_id
    )
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: RevokeToken :exec
UPDATE refresh_tokens
SET revoked_at = NOW(), updated_at = NOW()
WHERE token = $1;
