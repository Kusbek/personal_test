-- +goose Up
-- +goose StatementBegin
CREATE TYPE payment_status AS ENUM ('succeeded', 'failed', 'refunded');
CREATE TYPE transaction_type AS ENUM ('charge', 'refund');

CREATE TABLE payments (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT       NOT NULL UNIQUE,
    customer_id VARCHAR(255) NOT NULL,
    amount      BIGINT NOT NULL,
    currency    VARCHAR(10)   NOT NULL,
    status      payment_status NOT NULL,
    created_at  TIMESTAMP  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP  NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMP
);

CREATE TABLE payment_transactions (
    id         BIGSERIAL PRIMARY KEY,
    payment_id BIGINT           NOT NULL REFERENCES payments(id),
    type       transaction_type NOT NULL,
    amount      BIGINT          NOT NULL,
    currency    VARCHAR(10)        NOT NULL,
    status     payment_status   NOT NULL,
    created_at  TIMESTAMP  NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_payment_type UNIQUE (payment_id, type)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS payment_transactions;
DROP TABLE IF EXISTS payments;
DROP TYPE IF EXISTS transaction_type;
DROP TYPE IF EXISTS payment_status;
-- +goose StatementEnd
