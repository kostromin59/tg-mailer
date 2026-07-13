-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS channels_categories(
  id bigserial NOT NULL PRIMARY KEY,
  channel_id bigint NOT NULL,
  category_id bigint NOT NULL,

  FOREIGN KEY(channel_id) REFERENCES channels(id) ON DELETE CASCADE ON UPDATE CASCADE,
  FOREIGN KEY(category_id) REFERENCES categories(id) ON DELETE CASCADE ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
