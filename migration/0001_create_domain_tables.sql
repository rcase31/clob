BEGIN;

CREATE TYPE order_type AS ENUM ('BUY', 'SELL');
CREATE TYPE order_status AS ENUM ('PENDING', 'FILLED', 'CANCELLED');

-- Core entities
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    document_number TEXT NOT NULL UNIQUE
);

CREATE TABLE accounts (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    available_balance NUMERIC(32, 16) NOT NULL DEFAULT 0 CHECK (available_balance >= 0),
    locked_balance NUMERIC(32, 16) NOT NULL DEFAULT 0 CHECK (locked_balance >= 0),
    currency TEXT NOT NULL,
    UNIQUE (user_id, currency)
);

CREATE TABLE orders (
    id TEXT PRIMARY KEY,
    type order_type NOT NULL,
    limit_price NUMERIC(32, 16) NOT NULL DEFAULT 0 CHECK (limit_price >= 0),
    quantity BIGINT NOT NULL CHECK (quantity > 0),
    account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE RESTRICT,
    book_id TEXT NOT NULL,
    currency TEXT NOT NULL,
    status order_status NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE books (
    id TEXT PRIMARY KEY,
    base_currency TEXT NOT NULL,
    quote_currency TEXT NOT NULL
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);
CREATE INDEX idx_orders_account_id ON orders(account_id);
CREATE INDEX idx_orders_status ON orders(status);
CREATE UNIQUE INDEX idx_books_pair ON books(base_currency, quote_currency);

COMMIT;
