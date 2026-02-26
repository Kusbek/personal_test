-- +goose Up
-- +goose StatementBegin
INSERT INTO inventory_items (item_id, quantity, reserved, status) VALUES
    (1,  1000, 0, 'available')
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM inventory_items WHERE item_id IN (1);
-- +goose StatementEnd
