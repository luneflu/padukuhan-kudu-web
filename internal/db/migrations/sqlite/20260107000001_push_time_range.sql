-- +goose Up
ALTER TABLE push_subscription ADD COLUMN end_hm TEXT NOT NULL DEFAULT '17:00';

-- +goose Down
ALTER TABLE push_subscription DROP COLUMN end_hm;
