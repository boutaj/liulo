-- +goose Up
ALTER TABLE users ADD password TEXT NOT NULL DEFAULT 'unset';

-- +goose Down
ALTER TABLE users DROP COLUMN password;