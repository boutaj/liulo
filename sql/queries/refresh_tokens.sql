-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (created_at, updated_at, token, user_id, expires_at, revoked_at)
VALUES (
    NOW(),
    NOW(),
    $1,
    $2,
    $3,
    $4
)
RETURNING *;


-- name: CheckRefreshToken :one
SELECT * FROM refresh_tokens WHERE token = $1;

-- name: GetUserFromRefreshToken :one
SELECT sqlc.embed(refresh_tokens), sqlc.embed(users) FROM refresh_tokens JOIN users ON users.id = refresh_tokens.user_id WHERE refresh_tokens.token = $1;

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens SET revoked_at = NOW(), updated_at = NOW() WHERE token = $1;