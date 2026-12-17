-- +goose Up
CREATE TABLE IF NOT EXISTS surat_pengantar (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	nomor TEXT NOT NULL,
	rt TEXT NOT NULL,
	rw TEXT NOT NULL,
	padukuhan TEXT NOT NULL,
	desa TEXT NOT NULL,
	kecamatan TEXT NOT NULL,
	kabupaten TEXT NOT NULL,
	nama TEXT NOT NULL,
	tempat_lahir TEXT NOT NULL,
	tanggal_lahir TEXT NOT NULL,
	jenis_kelamin TEXT NOT NULL,
	status_perkawinan TEXT NOT NULL,
	agama TEXT NOT NULL,
	pendidikan TEXT NOT NULL,
	golongan_darah TEXT NOT NULL,
	pekerjaan TEXT NOT NULL,
	alamat TEXT NOT NULL,
	no_kk TEXT NOT NULL,
	nik TEXT NOT NULL,
	keperluan TEXT NOT NULL,
	ip_hash TEXT NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
	deleted_at TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_surat_pengantar_created ON surat_pengantar (created_at);
CREATE INDEX IF NOT EXISTS idx_surat_pengantar_ip ON surat_pengantar (ip_hash);

-- +goose Down
DROP INDEX IF EXISTS idx_surat_pengantar_ip;
DROP INDEX IF EXISTS idx_surat_pengantar_created;
DROP TABLE IF EXISTS surat_pengantar;
