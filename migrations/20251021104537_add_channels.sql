-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS channels(
  id bigint NOT NULL PRIMARY KEY,
  url text NOT NULL,
  name text NOT NULL,
  category_id bigint NOT NULL,

  FOREIGN KEY(category_id) REFERENCES categories(id) ON DELETE CASCADE ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
