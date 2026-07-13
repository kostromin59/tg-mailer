-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS replies(
  id bigserial NOT NULL PRIMARY KEY,
  value text NOT NULL,
  category_id bigint NOT NULL,

  FOREIGN KEY(category_id) REFERENCES categories(id) ON DELETE CASCADE ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
