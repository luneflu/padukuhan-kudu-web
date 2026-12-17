-- +goose Up
ALTER TABLE surat_pengantar ADD COLUMN submitter_token TEXT NULL;
CREATE INDEX IF NOT EXISTS idx_surat_pengantar_token ON surat_pengantar (submitter_token);

-- +goose Down
DROP INDEX IF EXISTS idx_surat_pengantar_token;
ALTER TABLE surat_pengantar DROP COLUMN submitter_token;
