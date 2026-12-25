-- name: CreateTransaction :one
INSERT INTO transactions (
    user_id,
    category_id,
    title,
    description,
    amount,
    type,
    transaction_date
)
SELECT
    sqlc.arg(user_id),
    c.id,
    sqlc.arg(title),
    sqlc.arg(description),
    sqlc.arg(amount),
    sqlc.arg(transaction_type),
    sqlc.arg(transaction_date)
FROM categories AS c
WHERE c.id = sqlc.arg(category_id)
  AND c.user_id = sqlc.arg(user_id)
  AND c.deleted_at IS NULL
RETURNING
    id,
    user_id,
    category_id,
    title,
    description,
    amount,
    type,
    transaction_date,
    created_at,
    updated_at;
-- name: GetAllTransactions :many
SELECT 
    id,
    user_id,
    category_id,
    title,
    description,
    amount,
    type,
    transaction_date,
    created_at,
    updated_at
FROM transactions
WHERE user_id = $1
ORDER BY transaction_date DESC, created_at DESC;

-- name: GetTransactionByID :one
SELECT
    id, user_id, category_id, title, description, amount, type, transaction_date, created_at, updated_at
FROM transactions
WHERE id = $1
    AND user_id = $2
LIMIT 1;

-- name: UpdateTransaction :one
UPDATE transactions AS t
SET 
    
    category_id = $3,
    title = $4,
    description = $5,
    amount = $6,
    type = $7,
    transaction_date = $8,
    updated_at = NOW()
WHERE t.id = $1
    AND t.user_id = $2
    AND EXISTS(
        SELECT 1
        FROM categories As c
        WHERE c.id = $3
            AND c.user_id = $2
            AND c.deleted_at IS NULL
    )
RETURNING
    t.id,
    t.user_id,
    t.category_id,
    t.title,
    t.description,
    t.amount,
    t.type,
    t.transaction_date,
    t.created_at,
    t.updated_at;

-- name: FilterTransactions :many
SELECT
    id,
    user_id,
    category_id,
    title,
    description,
    amount,
    type,
    transaction_date,
    created_at,
    updated_at
FROM transactions
WHERE user_id = sqlc.arg(user_id)
  AND (
      sqlc.narg(start_date)::DATE IS NULL
      OR transaction_date >= sqlc.narg(start_date)
  )
  AND (
      sqlc.narg(end_date)::DATE IS NULL
      OR transaction_date <= sqlc.narg(end_date)
  )
  AND (
      sqlc.narg(category_id)::UUID IS NULL
      OR category_id = sqlc.narg(category_id)
  )
  AND (
      sqlc.narg(transaction_type)::VARCHAR IS NULL
      OR type = sqlc.narg(transaction_type)
  )
ORDER BY
    CASE
        WHEN sqlc.arg(sort_by)::TEXT = 'transaction_date'
         AND sqlc.arg(sort_order)::TEXT = 'asc'
        THEN transaction_date
    END ASC,

    CASE
        WHEN sqlc.arg(sort_by)::TEXT = 'transaction_date'
         AND sqlc.arg(sort_order)::TEXT = 'desc'
        THEN transaction_date
    END DESC,

    CASE
        WHEN sqlc.arg(sort_by)::TEXT = 'amount'
         AND sqlc.arg(sort_order)::TEXT = 'asc'
        THEN amount
    END ASC,

    CASE
        WHEN sqlc.arg(sort_by)::TEXT = 'amount'
         AND sqlc.arg(sort_order)::TEXT = 'desc'
        THEN amount
    END DESC,

    CASE
        WHEN sqlc.arg(sort_by)::TEXT = 'created_at'
         AND sqlc.arg(sort_order)::TEXT = 'asc'
        THEN created_at
    END ASC,

    CASE
        WHEN sqlc.arg(sort_by)::TEXT = 'created_at'
         AND sqlc.arg(sort_order)::TEXT = 'desc'
        THEN created_at
    END DESC,

    id DESC

LIMIT sqlc.arg(page_size)
OFFSET sqlc.arg(page_offset);

-- name: GetTransactionSummary :one
SELECT
    COALESCE(
        SUM(amount) FILTER (WHERE type = 'income'),
        0::NUMERIC
    )::NUMERIC(30, 2) AS total_income,

    COALESCE(
        SUM(amount) FILTER (WHERE type = 'expense'),
        0::NUMERIC
    )::NUMERIC(30, 2) AS total_expense,

    (
        COALESCE(
            SUM(amount) FILTER (WHERE type = 'income'),
            0::NUMERIC
        ) -
        COALESCE(
            SUM(amount) FILTER (WHERE type = 'expense'),
            0::NUMERIC
        )
    )::NUMERIC(30, 2) AS balance

FROM transactions
WHERE user_id = sqlc.arg(user_id)
  AND transaction_date >= sqlc.arg(start_date)::DATE
  AND transaction_date <= sqlc.arg(end_date)::DATE;

-- name: GetDailyTransactionSummary :many
SELECT
    transaction_date,
    type,
    SUM(amount)::NUMERIC(30, 2) AS total_amount
FROM transactions
WHERE user_id = sqlc.arg(user_id)
  AND transaction_date >= sqlc.arg(start_date)::DATE
  AND transaction_date <= sqlc.arg(end_date)::DATE
GROUP BY transaction_date, type
ORDER BY transaction_date ASC;
-- name: CountFilteredTransactions :one
SELECT COUNT(*)::BIGINT
FROM transactions
WHERE user_id = sqlc.arg(user_id)
  AND (
      sqlc.narg(start_date)::DATE IS NULL
      OR transaction_date >= sqlc.narg(start_date)::DATE
  )
  AND (
      sqlc.narg(end_date)::DATE IS NULL
      OR transaction_date <= sqlc.narg(end_date)::DATE
  )
  AND (
      sqlc.narg(category_id)::UUID IS NULL
      OR category_id = sqlc.narg(category_id)
  )
  AND (
      sqlc.narg(transaction_type)::VARCHAR IS NULL
      OR type = sqlc.narg(transaction_type)
  );