-- name: CreateTodo :exec
INSERT INTO todo (
    name,
    status,
    is_deleted
)
VALUES ($1, $2,FALSE);


-- name: GetAllTodos :many
SELECT id,name,status
FROM todo
where is_deleted = FALSE;


-- name: GetTodoByID :one
SELECT id,name,status
FROM todo
where is_deleted = FALSE
AND id = $1;


-- name: UpdateTodo :one
UPDATE todo
SET
    name = $2,
    status = $3
WHERE id = $1 and is_deleted = FALSE
RETURNING id,name,status;


-- name: SoftDeleteTodo :exec
update todo
SET
is_deleted = TRUE
WHERE id = $1
  AND is_deleted = FALSE;