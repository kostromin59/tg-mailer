-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS companies(
  id bigserial NOT NULL PRIMARY KEY,
  name text NOT NULL,
  is_activated boolean DEFAULT true
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
