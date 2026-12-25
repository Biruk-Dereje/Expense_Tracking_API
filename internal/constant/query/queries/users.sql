-- name: CreateUser :one
INSERT INTO users(
    id,
    name,
    email,
    password_hash,
    role
)
VALUES(
    $1,$2,$3,$4,$5
)
RETURNING id, name, email, role, created_at, updated_at, deleted_at;

-- name: GetUserByID :one
SELECT id, name, email, role, created_at, updated_at, deleted_at
FROM  users
WHERE id = $1
    AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT id, name, email, password_hash, role, created_at, updated_at, deleted_at
FROM users
WHERE email = $1
    AND deleted_at IS NULL;

-- name: GetAllUsers :many
SELECT id, name, email, role, created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: UpdateUser :one
UPDATE users
SET 
    name = $2,
    email = $3,
    role = $4,
    updated_at = NOW()
WHERE id = $1
    AND deleted_at IS NULL
RETURNING id, name, email, role, created_at, updated_at, deleted_at;

-- name: SoftDeleteUser :execrows
UPDATE users
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
    AND deleted_at IS NULL;

-- name: EmailExists :one
SELECT EXISTS (
    SELECT 1
    FROM users
    WHERE email = $1
        AND deleted_at IS NULL
) AS exists;

-- name: ListUsers :many
SELECT id, name, email, role, created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
  AND (sqlc.arg(role)::text = '' OR role = sqlc.arg(role)::text)
  AND (
      sqlc.arg(search)::text = ''
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR email ILIKE '%' || sqlc.arg(search)::text || '%'
  )
ORDER BY
  CASE WHEN sqlc.arg(sort_by)::text = 'name'
         AND sqlc.arg(sort_order)::text = 'asc'
       THEN name END ASC,
  CASE WHEN sqlc.arg(sort_by)::text = 'name'
         AND sqlc.arg(sort_order)::text = 'desc'
       THEN name END DESC,
  CASE WHEN sqlc.arg(sort_by)::text = 'email'
         AND sqlc.arg(sort_order)::text = 'asc'
       THEN email END ASC,
  CASE WHEN sqlc.arg(sort_by)::text = 'email'
         AND sqlc.arg(sort_order)::text = 'desc'
       THEN email END DESC,
  CASE WHEN sqlc.arg(sort_by)::text = 'created_at'
         AND sqlc.arg(sort_order)::text = 'asc'
       THEN created_at END ASC,
  CASE WHEN sqlc.arg(sort_by)::text = 'created_at'
         AND sqlc.arg(sort_order)::text = 'desc'
       THEN created_at END DESC,
  id ASC
LIMIT sqlc.arg(page_limit)::int
OFFSET sqlc.arg(page_offset)::int;

-- name: CountUsers :one
SELECT COUNT(*)
FROM users
WHERE deleted_at IS NULL
  AND (sqlc.arg(role)::text = '' OR role = sqlc.arg(role)::text)
  AND (
      sqlc.arg(search)::text = ''
      OR name ILIKE '%' || sqlc.arg(search)::text || '%'
      OR email ILIKE '%' || sqlc.arg(search)::text || '%'
  );