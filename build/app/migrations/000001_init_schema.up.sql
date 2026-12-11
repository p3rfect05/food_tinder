CREATE TABLE IF NOT EXISTS sessions (
    session_id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS products (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    total_votes BIGINT NOT NULL DEFAULT 0,
    likes       BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS votes (
    session_id UUID NOT NULL REFERENCES sessions (session_id),
    product_id UUID NOT NULL REFERENCES products (id),
    is_like    BOOLEAN NOT NULL,
    PRIMARY KEY (session_id, product_id)
);
