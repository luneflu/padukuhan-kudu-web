-- +goose Up
ALTER TABLE push_subscription ADD COLUMN end_hm VARCHAR(5) NOT NULL DEFAULT '17:00' AFTER time_hm;

-- +goose Down
ALTER TABLE push_subscription DROP COLUMN end_hm;
