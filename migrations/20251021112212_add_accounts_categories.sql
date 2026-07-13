-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS accounts_categories(
  account_id uuid NOT NULL,
  category_id bigint NOT NULL,

  PRIMARY KEY(account_id, category_id),
  FOREIGN KEY(account_id) REFERENCES accounts(id) ON DELETE CASCADE ON UPDATE CASCADE,
  FOREIGN KEY(category_id) REFERENCES categories(id) ON DELETE CASCADE ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
