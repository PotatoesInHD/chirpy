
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

-- name: GetUserFromRefreshToken :one
SELECT
    refresh_tokens.expires_at,
    refresh_tokens.revoked_at,
    users.ID
FROM refresh_tokens
INNER JOIN users ON users.ID = refresh_tokens.user_id
WHERE $1 = refresh_tokens.token;

-- name: RevokeToken :exec
UPDATE refresh_tokens
SET revoked_at = NOW(), updated_at = NOW()
WHERE $1 = token;
