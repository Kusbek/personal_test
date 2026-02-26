-- +goose Up
-- +goose StatementBegin
CREATE TYPE order_status AS ENUM (
    'PENDING',
    'CONFIRMED',
    'COMPENSATING',
    'FAILED'
);

CREATE TABLE IF NOT EXISTS orders (
    id              BIGSERIAL PRIMARY KEY,
    user_id         UUID NOT NULL,
    status          order_status NOT NULL DEFAULT 'PENDING',
    total_amount        BIGINT NOT NULL,
    total_currency        VARCHAR(10) NOT NULL,
    created_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMP DEFAULT NULL
);

CREATE INDEX IF NOT EXISTS order_user_id_idx ON orders(user_id);

CREATE TABLE order_items (
    id       BIGSERIAL    PRIMARY KEY,
    order_id BIGINT       NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    catalog_item_id  BIGINT NOT NULL,
    quantity INTEGER      NOT NULL CHECK (quantity > 0),
    price_amount    BIGINT NOT NULL CHECK (price_amount >= 0),
    price_currency VARCHAR(10) NOT NULL,
    created_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMP DEFAULT NULL
);

CREATE INDEX idx_order_items_order  ON order_items(order_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_order_items_order;
DROP TABLE IF EXISTS order_items;
DROP INDEX IF EXISTS order_user_id_idx;
DROP TABLE IF EXISTS orders;
DROP TYPE IF EXISTS order_status;
-- +goose StatementEnd