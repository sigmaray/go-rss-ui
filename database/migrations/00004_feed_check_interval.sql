-- +goose Up
ALTER TABLE feeds ADD COLUMN check_interval_seconds INTEGER;

-- +goose Down
ALTER TABLE feeds DROP COLUMN check_interval_seconds;
