-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS handled_messages(
  id bigint NOT NULL,
  channel_category_id bigint NOT NULL,
  message_time timestamp NOT NULL,
  created_at timestamp DEFAULT now(),

  FOREIGN KEY(channel_category_id) REFERENCES channels_categories(id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
