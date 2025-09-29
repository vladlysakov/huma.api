-- name: Get :one
SELECT *
FROM core.users
WHERE id = $1
LIMIT 1;

-- name: GetByEmail :one
SELECT *
FROM core.users
WHERE email = $1
LIMIT 1;

-- name: List :many
SELECT *
FROM core.users
ORDER BY id
LIMIT $1 OFFSET $2;

-- name: Count :one
SELECT COUNT(*) AS total
FROM core.users;

-- name: Create :one
INSERT INTO core.users (id, name, email, role, password, created_at)
VALUES ($1, $2, $3, $4, $5, NOW())
RETURNING *;

-- name: ChangePassword :one
UPDATE core.users
set password   = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: Update :one
UPDATE core.users
set name       = $2,
    email      = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: Delete :exec
DELETE
FROM core.users
WHERE id = $1;