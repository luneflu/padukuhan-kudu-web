-- +goose Up
ALTER TABLE surat_pengantar
	ADD COLUMN submitter_token VARCHAR(64) NULL,
	ADD INDEX idx_surat_pengantar_token (submitter_token);

-- +goose Down
ALTER TABLE surat_pengantar
	DROP INDEX idx_surat_pengantar_token,
	DROP COLUMN submitter_token;
