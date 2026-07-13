-- +goose Up
-- +goose StatementBegin
ALTER TABLE channels_categories ADD CONSTRAINT channels_categories_unique UNIQUE(channel_id, category_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
