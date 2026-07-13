-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS categories(
  id bigserial NOT NULL PRIMARY KEY,
  name text NOT NULL,
  company_id bigint NOT NULL,
  notification boolean DEFAULT false,

  FOREIGN KEY(company_id) REFERENCES companies(id) ON DELETE CASCADE ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
