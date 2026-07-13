-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS accounts(
  id uuid NOT NULL PRIMARY KEY DEFAULT gen_random_uuid(),
  username text NOT NULL,
  phone text NOT NULL,
  tg_api_key text NOT NULL,
  tg_api_hash text NOT NULL,
  company_id bigint,
  is_user_account boolean NOT NULL,

  FOREIGN KEY(company_id) REFERENCES companies(id) ON DELETE SET NULL ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
