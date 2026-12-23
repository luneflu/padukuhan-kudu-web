-- +goose Up
ALTER TABLE surat_pengantar ADD COLUMN status TEXT NOT NULL DEFAULT 'menunggu';
CREATE INDEX IF NOT EXISTS idx_surat_pengantar_status ON surat_pengantar (status);

-- +goose Down
DROP INDEX IF EXISTS idx_surat_pengantar_status;
ALTER TABLE surat_pengantar DROP COLUMN status;
