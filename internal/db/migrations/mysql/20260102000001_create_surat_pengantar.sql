-- +goose Up
CREATE TABLE IF NOT EXISTS surat_pengantar (
	id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
	nomor VARCHAR(64) NOT NULL,
	rt VARCHAR(8) NOT NULL,
	rw VARCHAR(8) NOT NULL,
	padukuhan VARCHAR(128) NOT NULL,
	desa VARCHAR(128) NOT NULL,
	kecamatan VARCHAR(128) NOT NULL,
	kabupaten VARCHAR(128) NOT NULL,
	nama VARCHAR(255) NOT NULL,
	tempat_lahir VARCHAR(128) NOT NULL,
	tanggal_lahir VARCHAR(32) NOT NULL,
	jenis_kelamin VARCHAR(32) NOT NULL,
	status_perkawinan VARCHAR(64) NOT NULL,
	agama VARCHAR(64) NOT NULL,
	pendidikan VARCHAR(64) NOT NULL,
	golongan_darah VARCHAR(8) NOT NULL,
	pekerjaan VARCHAR(128) NOT NULL,
	alamat VARCHAR(512) NOT NULL,
	no_kk VARCHAR(32) NOT NULL,
	nik VARCHAR(32) NOT NULL,
	keperluan TEXT NOT NULL,
	ip_hash CHAR(64) NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NULL DEFAULT NULL,
	deleted_at TIMESTAMP NULL DEFAULT NULL,
	INDEX idx_surat_pengantar_created (created_at),
	INDEX idx_surat_pengantar_ip (ip_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- +goose Down
DROP TABLE IF EXISTS surat_pengantar;
