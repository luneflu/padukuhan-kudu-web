package db

// Seeder data lives here, hardcoded like Laravel's DatabaseSeeder.
// Passwords are plaintext and hashed by user.Repo.Create on insert.
type seedUser struct {
	Name     string
	Email    string
	Password string
	Role     string
}

var userSeeder = []seedUser{
	{Name: "Administrator", Email: "admin@kudu.test", Password: "admin12345", Role: "admin"},
	{Name: "Editor Kudu", Email: "editor@kudu.test", Password: "editor12345", Role: "editor"},
}

type seedRW struct {
	Kode  string
	Ketua string
}

type seedRT struct {
	Kode   string
	RwKode string
	Ketua  string
}

var rwSeeder = []seedRW{
	{Kode: "001", Ketua: ""},
}

// Single padukuhan-level dukuh.
var dukuhSeeder = ""

var rtSeeder = []seedRT{
	{Kode: "001", RwKode: "001", Ketua: ""},
	{Kode: "002", RwKode: "001", Ketua: ""},
	{Kode: "003", RwKode: "001", Ketua: ""},
	{Kode: "004", RwKode: "001", Ketua: ""},
}

type seedSurat struct {
	Nama             string
	TempatLahir      string
	TanggalLahir     string
	JenisKelamin     string
	StatusPerkawinan string
	Agama            string
	Pendidikan       string
	GolonganDarah    string
	Pekerjaan        string
	Alamat           string
	NoKK             string
	NIK              string
	Keperluan        string
	RT               string
	RW               string
}

// Sample surat so the admin list and PDF have something to show after -seed.
var suratSeeder = []seedSurat{
	{
		Nama: "Sri Wahyuni", TempatLahir: "Gunungkidul", TanggalLahir: "1985-04-12",
		JenisKelamin: "Perempuan", StatusPerkawinan: "Kawin", Agama: "Islam",
		Pendidikan: "SLTA", GolonganDarah: "O", Pekerjaan: "Petani",
		Alamat: "Dusun Krajan, RT 001 RW 001, Padukuhan Kudu",
		NoKK:   "3403010101850001", NIK: "3403014504850001",
		Keperluan: "Pengajuan beasiswa sekolah anak",
		RT:        "001", RW: "001",
	},
	{
		Nama: "Bambang Sutrisno", TempatLahir: "Gunungkidul", TanggalLahir: "1979-11-03",
		JenisKelamin: "Laki-laki", StatusPerkawinan: "Kawin", Agama: "Islam",
		Pendidikan: "SLTP", GolonganDarah: "B", Pekerjaan: "Buruh tani",
		Alamat: "Dusun Krajan, RT 002 RW 001, Padukuhan Kudu",
		NoKK:   "3403010101790002", NIK: "3403010311790002",
		Keperluan: "Pengurusan surat keterangan usaha",
		RT:        "002", RW: "001",
	},
	{
		Nama: "Kusnadi", TempatLahir: "Wonosari", TanggalLahir: "1992-07-21",
		JenisKelamin: "Laki-laki", StatusPerkawinan: "Belum Kawin", Agama: "Islam",
		Pendidikan: "S1", GolonganDarah: "A", Pekerjaan: "Karyawan swasta",
		Alamat: "Dusun Karang, RT 003 RW 001, Padukuhan Kudu",
		NoKK:   "3403010101920003", NIK: "3403012107920003",
		Keperluan: "Pembuatan SKCK",
		RT:        "003", RW: "001",
	},
	{
		Nama: "Siti Aminah", TempatLahir: "Gunungkidul", TanggalLahir: "1968-02-09",
		JenisKelamin: "Perempuan", StatusPerkawinan: "Cerai Mati", Agama: "Islam",
		Pendidikan: "SD", GolonganDarah: "O", Pekerjaan: "Ibu rumah tangga",
		Alamat: "Dusun Karang, RT 004 RW 001, Padukuhan Kudu",
		NoKK:   "3403010101680004", NIK: "3403014902680004",
		Keperluan: "Pengajuan bantuan sosial",
		RT:        "004", RW: "001",
	},
}

// acaraSeeder holds sample agenda entries, placed relative to the current month.
type seedAcara struct {
	DayOffset int
	Mulai     string
	Selesai   string
	Seharian  bool
	Judul     string
	Lokasi    string
	Deskripsi string
}

var acaraSeeder = []seedAcara{
	{DayOffset: 4, Mulai: "07:00", Selesai: "10:00", Judul: "Kerja bakti lingkungan",
		Lokasi: "Balai padukuhan", Deskripsi: "Membersihkan saluran air dan jalan kampung. Membawa alat kebersihan sendiri."},
	{DayOffset: 9, Mulai: "19:30", Selesai: "21:00", Judul: "Pengajian rutin",
		Lokasi: "Masjid Al-Ikhlas", Deskripsi: "Pengajian bulanan warga Padukuhan Kudu."},
	{DayOffset: 15, Seharian: true, Judul: "Posyandu balita dan lansia",
		Lokasi: "Rumah Ibu Sumarni", Deskripsi: "Pemeriksaan kesehatan gratis. Membawa buku KIA."},
}
