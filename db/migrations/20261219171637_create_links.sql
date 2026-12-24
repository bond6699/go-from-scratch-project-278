-- +goose Up

CREATE TABLE links (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    original_url TEXT NOT NULL,
    short_name TEXT NOT NULL UNIQUE,
    short_url TEXT NOT NULL UNIQUE
);

-- +goose Down

DROP TABLE links;