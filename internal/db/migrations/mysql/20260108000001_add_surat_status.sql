-- +goose Up
ALTER TABLE surat_pengantar ADD COLUMN status VARCHAR(16) NOT NULL DEFAULT 'menunggu' AFTER keperluan;
CREATE INDEX idx_surat_pengantar_status ON surat_pengantar (status);

-- +goose Down
DROP INDEX idx_surat_pengantar_status ON surat_pengantar;
ALTER TABLE surat_pengantar DROP COLUMN status;
