/** Shared shapes returned by the Go API. Keep in sync with the Go repo files. */

export type User = {
	id: number;
	name: string;
	email: string;
	role: string;
	created_at: string;
	updated_at: string;
};

export type RW = {
	id: number;
	kode: string;
	ketua: string;
};

export type RT = {
	id: number;
	kode: string;
	rw_id: number;
	rw_kode: string;
	ketua: string;
};

export type Wilayah = {
	rw: RW[];
	rt: RT[];
	dukuh: string;
};

export type SuratStatus = 'menunggu' | 'proses' | 'selesai';

export type Surat = {
	id: number;
	nomor: string;
	rt: string;
	rw: string;
	padukuhan: string;
	desa: string;
	kecamatan: string;
	kabupaten: string;
	nama: string;
	tempat_lahir: string;
	tanggal_lahir: string;
	jenis_kelamin: string;
	status_perkawinan: string;
	agama: string;
	pendidikan: string;
	golongan_darah: string;
	pekerjaan: string;
	alamat: string;
	no_kk: string;
	nik: string;
	keperluan: string;
	status: SuratStatus;
	created_at: string;
};

/** One public calendar entry from /api/acara. */
export type Acara = {
	id: number;
	tanggal: string; // YYYY-MM-DD
	mulai: string; // HH:MM, "" when seharian
	selesai: string; // HH:MM, "" when seharian
	seharian: boolean;
	judul: string;
	lokasi: string;
	deskripsi: string;
	published: boolean;
	created_at: string;
};

/** Payload for creating or updating an acara. */
export type AcaraInput = {
	tanggal: string;
	mulai: string;
	selesai: string;
	seharian: boolean;
	judul: string;
	lokasi: string;
	deskripsi: string;
	published?: boolean;
};

/** Pagination envelope returned by paged endpoints. */
export type Meta = {
	page: number;
	per_page: number;
	total: number;
	last: number;
	counts?: Record<string, number>;
};

/** Subset of Surat shown in the public Riwayat list. */
export type Mine = Pick<Surat, 'id' | 'nomor' | 'nama' | 'keperluan' | 'created_at'>;

export type Session = {
	id: number;
	email: string;
	role: string;
};

/** Select.svelte option. */
export type Option = {
	value: string;
	label: string;
	/** Font Awesome class rendered before the label (status pills, presets). */
	icon?: string;
};
