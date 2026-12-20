CREATE TABLE orders (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    amount BIGINT NOT NULL CHECK (amount >= 0),
    description TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'NEW' CHECK (status IN ('NEW', 'FINISHED', 'CANCELLED'))
);

CREATE INDEX orders_user_id_idx ON orders (user_id);

CREATE TABLE outbox (
    id TEXT PRIMARY KEY,
    aggregate_id TEXT NOT NULL,
    idempotency_key TEXT UNIQUE NOT NULL,
    topic TEXT NOT NULL,
    data_type TEXT NOT NULL DEFAULT 'json',
    payload BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);
