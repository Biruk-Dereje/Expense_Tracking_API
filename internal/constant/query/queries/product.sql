-- name: CreateProduct :one
INSERT INTO products (
    name,
    description,
    price,
    quantity
)
VALUES ($1, $2, $3, $4)
RETURNING *;


-- name: GetAllProducts :many
SELECT *
FROM products
ORDER BY created_at DESC;


-- name: GetProductByID :one
SELECT *
FROM products
WHERE id = $1;


-- name: UpdateProduct :one
UPDATE products
SET
    name = $2,
    description = $3,
    price = $4,
    quantity = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: DeleteProduct :execrows
DELETE FROM products
WHERE id = $1;