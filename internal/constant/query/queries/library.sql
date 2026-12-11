-- name: CreateLibrary :exec
INSERT INTO library (
    name,
    category,
    is_deleted
)
VALUES ($1, $2,FALSE);


-- name: GetAllLibrary :many
SELECT id,name,category
FROM library
where is_deleted = FALSE;

-- name: GetLibraryByID :one
SELECT id,name,category
FROM library
where is_deleted = FALSE
AND id = $1;

-- name: UpdateLibrary :one
UPDATE library
SET
    name = $2,
    category = $3
WHERE id = $1 and is_deleted = FALSE
RETURNING id,name,category;


-- name: SoftDeleteLibrary :execrows
UPDATE library
SET is_deleted = TRUE
WHERE id = $1
  AND is_deleted = FALSE;
