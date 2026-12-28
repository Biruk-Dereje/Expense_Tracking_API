-- name: CreateCategory :one
INSERT INTO categories (
    user_id,
    name,
    description
)
VALUES ($1, $2, $3)
RETURNING
    id,
    user_id,
    name,
    description,
    created_at,
    updated_at,
    deleted_at;


-- name: GetAllCategories :many
SELECT
    id,
    user_id,
    name,
    description,
    created_at,
    updated_at,
    deleted_at
FROM categories
WHERE user_id = $1
  AND deleted_at IS NULL
ORDER BY created_at DESC;


-- name: GetCategoryByID :one
SELECT
    id,
    user_id,
    name,
    description,
    created_at,
    updated_at,
    deleted_at
FROM categories
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
LIMIT 1;


-- name: UpdateCategory :one
UPDATE categories
SET
    name = $3,
    description = $4,
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL
RETURNING
    id,
    user_id,
    name,
    description,
    created_at,
    updated_at,
    deleted_at;


-- name: DeleteCategory :execrows
UPDATE categories
SET
    deleted_at = NOW(),
    updated_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND deleted_at IS NULL;