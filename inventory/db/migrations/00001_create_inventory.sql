-- +goose Up
-- +goose StatementBegin
CREATE TYPE inventory_status AS ENUM ('available', 'reserved', 'out_of_stock');

CREATE TABLE inventory_items (
    id         BIGSERIAL        PRIMARY KEY,
    item_id    BIGINT           NOT NULL UNIQUE,
    quantity   INTEGER          NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    reserved   INTEGER          NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    status     inventory_status NOT NULL DEFAULT 'available',
    created_at TIMESTAMP        NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP        NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_inventory_items_item_id ON inventory_items(item_id);

CREATE TABLE stock_reservations (
    id         BIGSERIAL PRIMARY KEY,
    order_id   BIGINT    NOT NULL,
    item_id    BIGINT    NOT NULL REFERENCES inventory_items(item_id) ON DELETE CASCADE,
    quantity   INTEGER   NOT NULL CHECK (quantity > 0),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_stock_reservations_order_item UNIQUE (order_id, item_id)
);

CREATE INDEX idx_stock_reservations_order_id ON stock_reservations(order_id);
CREATE INDEX idx_stock_reservations_item_id  ON stock_reservations(item_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_stock_reservations_item_id;
DROP INDEX IF EXISTS idx_stock_reservations_order_id;
DROP TABLE IF EXISTS stock_reservations;
DROP INDEX IF EXISTS idx_inventory_items_item_id;
DROP TABLE IF EXISTS inventory_items;
DROP TYPE IF EXISTS inventory_status;
-- +goose StatementEnd
