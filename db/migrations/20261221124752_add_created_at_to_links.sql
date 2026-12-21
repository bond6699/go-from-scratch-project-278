-- +goose Up

ALTER TABLE links
ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

-- +goose Down
ALTER TABLE links
DROP COLUMN created_at;
