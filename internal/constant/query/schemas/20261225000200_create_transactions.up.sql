CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),
    category_id UUID NOT NULL,

    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',

    amount NUMERIC(12, 2) NOT NULL
        CHECK (amount > 0),

    type VARCHAR(10) NOT NULL
        CHECK (type IN ('income', 'expense')),

    transaction_date DATE NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT transactions_category_user_fk
        FOREIGN KEY (category_id, user_id)
        REFERENCES categories (id, user_id),

    CONSTRAINT transactions_title_not_empty
        CHECK (LENGTH(BTRIM(title)) > 0)
);

-- Retrieve transactions by user and date.
CREATE INDEX transactions_user_date_idx
ON transactions (user_id, transaction_date DESC);

-- Filter transactions by category.
CREATE INDEX transactions_user_category_idx
ON transactions (user_id, category_id);

-- Filter by transaction type and date.
CREATE INDEX transactions_user_type_date_idx
ON transactions (user_id, type, transaction_date DESC);