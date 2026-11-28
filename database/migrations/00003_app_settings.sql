-- +goose Up
CREATE TABLE app_settings (
    id BIGINT PRIMARY KEY CHECK (id = 1),
    feed_fetch_interval_seconds INTEGER NOT NULL DEFAULT 60,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO app_settings (id, feed_fetch_interval_seconds)
VALUES (1, 60);

-- +goose Down
DROP TABLE app_settings;
