CREATE  TABLE categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL   REFERENCES users(id),

    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ,

    CONSTRAINT  categories_id_user_id_unique
        UNIQUE(id, user_id),

    CONSTRAINT  categories_name_not_empty
        CHECK(LENGTH(BTRIM(name)) > 0)
);

CREATE UNIQUE INDEX categories_user_name_active_unique
ON  categories(user_id, LOWER(name))
WHERE   deleted_at IS NULL;

CREATE INDEX categories_user_id_active_idx
ON categories(user_id)
WHERE deleted_at is NULL;