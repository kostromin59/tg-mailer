-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users(
  id bigint NOT NULL PRIMARY KEY,
  name text NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
