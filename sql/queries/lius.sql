-- name: CreateLiu :one
INSERT INTO lius (created_at, updated_at, body, user_id)
VALUES (
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;

-- name: GetLius :many
SELECT * FROM lius ORDER BY created_at ASC;

-- name: GetLiu :one
SELECT * FROM lius WHERE id = $1;

-- name: DeleteLiu :exec
DELETE FROM lius WHERE id = $1 and user_id = $2;