-- +goose Up
-- +goose StatementBegin
ALTER TABLE channels DROP COLUMN category_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
