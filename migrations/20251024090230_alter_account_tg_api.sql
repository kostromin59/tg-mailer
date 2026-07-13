-- +goose Up
-- +goose StatementBegin
ALTER TABLE accounts DROP COLUMN IF EXISTS tg_api_key;
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS tg_api_id int NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
