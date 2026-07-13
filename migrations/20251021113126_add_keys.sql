-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS keys(
  id bigserial NOT NULL PRIMARY KEY,
  type varchar(7) NOT NULL CHECK (type IN ('include', 'exclude')),
  value text NOT NULL,
  category_id bigint NOT NULL,

  FOREIGN KEY(category_id) REFERENCES categories(id) ON DELETE CASCADE ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
