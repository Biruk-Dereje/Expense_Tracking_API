CREATE TABLE products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(255) NOT NULL,

    description TEXT NOT NULL DEFAULT '',

    price NUMERIC(12, 2) NOT NULL
        CHECK (price > 0),

    quantity SMALLINT NOT NULL DEFAULT 0
        CHECK (quantity >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    deleted_at TIMESTAMPTZ
);