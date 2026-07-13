-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users_companies(
  company_id bigint NOT NULL,
  user_id bigint NOT NULL,

  PRIMARY KEY(company_id, user_id),
  FOREIGN KEY(company_id) REFERENCES companies(id) ON DELETE CASCADE ON UPDATE CASCADE,
  FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd