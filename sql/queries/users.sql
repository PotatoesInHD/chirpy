
-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, hashed_password, email, is_chirpy_red)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByRefreshToken :one
SELECT
    refresh_tokens.expires_at,
    refresh_tokens.revoked_at,
    users.ID,
    users.email,
    users.hashed_password
FROM refresh_tokens
INNER JOIN users ON users.ID = refresh_tokens.user_id
WHERE refresh_tokens.token = $1;

-- name: UpdateUserPassEmail :one
UPDATE users
SET email = $1, hashed_password = $2, updated_at = NOW()
WHERE id = $3
RETURNING *;

-- name: UpdateUserChirpyRed :one
UPDATE users
SET is_chirpy_red = TRUE, updated_at = NOW()
WHERE id = $1
RETURNING *;
