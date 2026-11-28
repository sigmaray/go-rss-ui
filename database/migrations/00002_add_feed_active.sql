-- +goose Up
ALTER TABLE feeds ADD COLUMN active BOOLEAN NOT NULL DEFAULT TRUE;

-- +goose Down
ALTER TABLE feeds DROP COLUMN active;
