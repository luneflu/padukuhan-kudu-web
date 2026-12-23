package surat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"padukuhan-kudu-web/internal/api"
)

var (
	ErrNotFound  = api.NewProblem(api.CodeNotFound, "Surat tidak ditemukan.")
	ErrNama      = api.NewProblem(api.CodeNama, "Nama wajib diisi.")
	ErrNIK       = api.NewProblem(api.CodeNIK, "NIK harus 16 angka.")
	ErrNoKK      = api.NewProblem(api.CodeNoKK, "Nomor KK harus 16 angka.")
	ErrKeperluan = api.NewProblem(api.CodeKeperluan, "Keperluan wajib diisi.")
	ErrStatus    = api.NewProblem(api.CodeBadStatus, "Status surat tidak dikenal.")
)

// Status values an admin can set.
const (
	StatusMenunggu = "menunggu"
	StatusProses   = "proses"
	StatusSelesai  = "selesai"
)

// Statuses lists every allowed value, in display order.
var Statuses = []string{StatusMenunggu, StatusProses, StatusSelesai}

func validStatus(v string) bool {
	for _, s := range Statuses {
		if s == v {
			return true
		}
	}
	return false
}

type Surat struct {
	ID               int64      `json:"id"`
	Nomor            string     `json:"nomor"`
	RT               string     `json:"rt"`
	RW               string     `json:"rw"`
	Padukuhan        string     `json:"padukuhan"`
	Desa             string     `json:"desa"`
	Kecamatan        string     `json:"kecamatan"`
	Kabupaten        string     `json:"kabupaten"`
	Nama             string     `json:"nama"`
	TempatLahir      string     `json:"tempat_lahir"`
	TanggalLahir     string     `json:"tanggal_lahir"`
	JenisKelamin     string     `json:"jenis_kelamin"`
	StatusPerkawinan string     `json:"status_perkawinan"`
	Agama            string     `json:"agama"`
	Pendidikan       string     `json:"pendidikan"`
	GolonganDarah    string     `json:"golongan_darah"`
	Pekerjaan        string     `json:"pekerjaan"`
	Alamat           string     `json:"alamat"`
	NoKK             string     `json:"no_kk"`
	NIK              string     `json:"nik"`
	Keperluan        string     `json:"keperluan"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty"`
}

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

type Input struct {
	RT               string `json:"rt"`
	RW               string `json:"rw"`
	Padukuhan        string `json:"padukuhan"`
	Desa             string `json:"desa"`
	Kecamatan        string `json:"kecamatan"`
	Kabupaten        string `json:"kabupaten"`
	Nama             string `json:"nama"`
	TempatLahir      string `json:"tempat_lahir"`
	TanggalLahir     string `json:"tanggal_lahir"`
	JenisKelamin     string `json:"jenis_kelamin"`
	StatusPerkawinan string `json:"status_perkawinan"`
	Agama            string `json:"agama"`
	Pendidikan       string `json:"pendidikan"`
	GolonganDarah    string `json:"golongan_darah"`
	Pekerjaan        string `json:"pekerjaan"`
	Alamat           string `json:"alamat"`
	NoKK             string `json:"no_kk"`
	NIK              string `json:"nik"`
	Keperluan        string `json:"keperluan"`
	// Honeypot: must stay empty.
	Website string `json:"website"`
}

func (in *Input) normalize() error {
	trim := func(s string) string { return strings.TrimSpace(s) }
	in.RT, in.RW = trim(in.RT), trim(in.RW)
	in.Padukuhan, in.Desa = trim(in.Padukuhan), trim(in.Desa)
	in.Kecamatan, in.Kabupaten = trim(in.Kecamatan), trim(in.Kabupaten)
	in.Nama, in.TempatLahir = trim(in.Nama), trim(in.TempatLahir)
	in.TanggalLahir = trim(in.TanggalLahir)
	in.JenisKelamin, in.StatusPerkawinan = trim(in.JenisKelamin), trim(in.StatusPerkawinan)
	in.Agama, in.Pendidikan = trim(in.Agama), trim(in.Pendidikan)
	in.GolonganDarah, in.Pekerjaan = trim(in.GolonganDarah), trim(in.Pekerjaan)
	in.Alamat, in.Keperluan = trim(in.Alamat), trim(in.Keperluan)
	in.NoKK, in.NIK = digitsOnly(in.NoKK), digitsOnly(in.NIK)

	// Fill wilayah defaults server-side so the PDF never prints dotted blanks.
	if in.Padukuhan == "" {
		in.Padukuhan = "Kudu"
	}
	if in.Desa == "" {
		in.Desa = "Kudu"
	}
	if in.Kecamatan == "" {
		in.Kecamatan = "Tanjungsari"
	}
	if in.Kabupaten == "" {
		in.Kabupaten = "Gunungkidul"
	}
	if in.RT == "" {
		in.RT = "001"
	}
	if in.RW == "" {
		in.RW = "001"
	}

	if in.Nama == "" {
		return ErrNama
	}
	if len(in.NIK) != 16 {
		return ErrNIK
	}
	if len(in.NoKK) != 16 {
		return ErrNoKK
	}
	if in.Keperluan == "" {
		return ErrKeperluan
	}
	return nil
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (r *Repo) Create(ctx context.Context, in Input, ipHash, token string) (Surat, error) {
	if err := in.normalize(); err != nil {
		return Surat{}, err
	}

	now := time.Now()
	seq, err := r.countThisYear(ctx, now.Year())
	if err != nil {
		return Surat{}, err
	}
	nomor := fmt.Sprintf("%03d/RT%s/RW%s/%d", seq+1, defaultStr(in.RT, "-"), defaultStr(in.RW, "-"), now.Year())

	res, err := r.db.ExecContext(ctx, `INSERT INTO surat_pengantar
		(nomor, rt, rw, padukuhan, desa, kecamatan, kabupaten, nama, tempat_lahir, tanggal_lahir,
		 jenis_kelamin, status_perkawinan, agama, pendidikan, golongan_darah, pekerjaan, alamat,
		 no_kk, nik, keperluan, ip_hash, submitter_token, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nomor, in.RT, in.RW, in.Padukuhan, in.Desa, in.Kecamatan, in.Kabupaten,
		in.Nama, in.TempatLahir, in.TanggalLahir, in.JenisKelamin, in.StatusPerkawinan,
		in.Agama, in.Pendidikan, in.GolonganDarah, in.Pekerjaan, in.Alamat,
		in.NoKK, in.NIK, in.Keperluan, ipHash, nullStr(token), now, now)
	if err != nil {
		return Surat{}, err
	}
	id, _ := res.LastInsertId()
	return r.Get(ctx, id)
}

func (r *Repo) countThisYear(ctx context.Context, year int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM surat_pengantar WHERE created_at >= ?`,
		time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)).Scan(&n)
	return n, err
}

// Page sizes allowed by the admin list; anything else falls back to the default.
const (
	defaultPerPage = 10
	maxPerPage     = 100
)

func NormalizePage(page, per int) (int, int) {
	if page < 1 {
		page = 1
	}
	if per < 1 {
		per = defaultPerPage
	}
	if per > maxPerPage {
		per = maxPerPage
	}
	return page, per
}

// ListPage returns one page of surat plus the total row count.
// status filters the list; "" means every status.
func (r *Repo) ListPage(ctx context.Context, page, per int, status string) ([]Surat, int, error) {
	page, per = NormalizePage(page, per)

	where := `deleted_at IS NULL`
	args := []any{}
	if status != "" && validStatus(status) {
		where += ` AND status = ?`
		args = append(args, status)
	}

	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM surat_pengantar WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	last := (total + per - 1) / per
	if last < 1 {
		last = 1
	}
	if page > last {
		page = last
	}

	rows, err := r.db.QueryContext(ctx, `SELECT `+columns+` FROM surat_pengantar
		WHERE `+where+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(args, per, (page-1)*per)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := []Surat{}
	for rows.Next() {
		s, err := scan(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, s)
	}
	return out, total, rows.Err()
}

// Counts returns the number of surat per status.
func (r *Repo) Counts(ctx context.Context) (map[string]int, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT status, COUNT(*) FROM surat_pengantar WHERE deleted_at IS NULL GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]int{}
	for _, st := range Statuses {
		out[st] = 0
	}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[st] = n
	}
	return out, rows.Err()
}

// UpdateStatus sets the status of one surat.
func (r *Repo) UpdateStatus(ctx context.Context, id int64, status string) error {
	if !validStatus(status) {
		return ErrStatus
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE surat_pengantar SET status = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		status, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListByToken returns submissions belonging to one browser (submitter_token).
func (r *Repo) ListByToken(ctx context.Context, token string) ([]Surat, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+columns+` FROM surat_pengantar
		WHERE submitter_token = ? AND deleted_at IS NULL ORDER BY id DESC LIMIT 50`, token)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Surat{}
	for rows.Next() {
		s, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// DeleteByToken soft-deletes only if the token matches.
func (r *Repo) DeleteByToken(ctx context.Context, id int64, token string) error {
	if token == "" {
		return ErrNotFound
	}
	res, err := r.db.ExecContext(ctx,
		`UPDATE surat_pengantar SET deleted_at = ?, updated_at = ?
		 WHERE id = ? AND submitter_token = ? AND deleted_at IS NULL`,
		time.Now().UTC(), time.Now().UTC(), id, token)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) Get(ctx context.Context, id int64) (Surat, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+columns+` FROM surat_pengantar WHERE id = ? AND deleted_at IS NULL`, id)
	s, err := scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Surat{}, ErrNotFound
	}
	return s, err
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE surat_pengantar SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		time.Now().UTC(), time.Now().UTC(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

const columns = `id, nomor, rt, rw, padukuhan, desa, kecamatan, kabupaten, nama,
	tempat_lahir, tanggal_lahir, jenis_kelamin, status_perkawinan, agama, pendidikan,
	golongan_darah, pekerjaan, alamat, no_kk, nik, keperluan, status, created_at`

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (Surat, error) {
	var s Surat
	err := row.Scan(&s.ID, &s.Nomor, &s.RT, &s.RW, &s.Padukuhan, &s.Desa, &s.Kecamatan,
		&s.Kabupaten, &s.Nama, &s.TempatLahir, &s.TanggalLahir, &s.JenisKelamin,
		&s.StatusPerkawinan, &s.Agama, &s.Pendidikan, &s.GolonganDarah, &s.Pekerjaan,
		&s.Alamat, &s.NoKK, &s.NIK, &s.Keperluan, &s.Status, &s.CreatedAt)
	return s, err
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func defaultStr(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
