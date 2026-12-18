CREATE TABLE accounts (
    user_id TEXT PRIMARY KEY,
    balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0)
);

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

CREATE TABLE inbox (
    id TEXT PRIMARY KEY,
    aggregate_id TEXT NOT NULL,
    idempotency_key TEXT UNIQUE NOT NULL,
    topic TEXT NOT NULL,
    data_type TEXT NOT NULL DEFAULT 'json',
    payload BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    handled_at TIMESTAMPTZ
);
