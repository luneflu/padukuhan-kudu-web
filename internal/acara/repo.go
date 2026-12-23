package acara

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"padukuhan-kudu-web/internal/api"
)

var (
	ErrNotFound = api.NewProblem(api.CodeNotFound, "Acara tidak ditemukan.")
	ErrJudul    = api.NewProblem(api.CodeJudul, "Judul acara wajib diisi.")
	ErrTanggal  = api.NewProblem(api.CodeTanggal, "Tanggal acara tidak valid.")
	ErrJam      = api.NewProblem(api.CodeJam, "Jam acara tidak valid atau jam selesai mendahului jam mulai.")
)

// Acara is one public calendar entry. Tanggal is "2006-01-02" and the times are
// "15:04" so no timezone conversion can shift a village event to the wrong day.
type Acara struct {
	ID        int64      `json:"id"`
	Tanggal   string     `json:"tanggal"`
	Mulai     string     `json:"mulai"`
	Selesai   string     `json:"selesai"`
	Seharian  bool       `json:"seharian"`
	Judul     string     `json:"judul"`
	Lokasi    string     `json:"lokasi"`
	Deskripsi string     `json:"deskripsi"`
	Published bool       `json:"published"`
	CreatedAt time.Time  `json:"created_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

type Input struct {
	Tanggal   string `json:"tanggal"`
	Mulai     string `json:"mulai"`
	Selesai   string `json:"selesai"`
	Seharian  bool   `json:"seharian"`
	Judul     string `json:"judul"`
	Lokasi    string `json:"lokasi"`
	Deskripsi string `json:"deskripsi"`
	Published *bool  `json:"published"`
}

func (in *Input) normalize() error {
	in.Tanggal = strings.TrimSpace(in.Tanggal)
	in.Mulai = strings.TrimSpace(in.Mulai)
	in.Selesai = strings.TrimSpace(in.Selesai)
	in.Judul = strings.TrimSpace(in.Judul)
	in.Lokasi = strings.TrimSpace(in.Lokasi)
	in.Deskripsi = strings.TrimSpace(in.Deskripsi)

	if in.Judul == "" {
		return ErrJudul
	}
	if _, err := time.Parse("2006-01-02", in.Tanggal); err != nil {
		return ErrTanggal
	}
	if in.Seharian {
		in.Mulai, in.Selesai = "", ""
		return nil
	}
	if in.Mulai == "" {
		in.Mulai = "08:00"
	}
	if in.Selesai == "" {
		in.Selesai = in.Mulai
	}
	mulai, err := time.Parse("15:04", in.Mulai)
	if err != nil {
		return ErrJam
	}
	selesai, err := time.Parse("15:04", in.Selesai)
	if err != nil {
		return ErrJam
	}
	if selesai.Before(mulai) {
		return ErrJam
	}
	return nil
}

func (r *Repo) Create(ctx context.Context, in Input) (Acara, error) {
	if err := in.normalize(); err != nil {
		return Acara{}, err
	}
	now := time.Now().UTC()
	published := true
	if in.Published != nil {
		published = *in.Published
	}

	res, err := r.db.ExecContext(ctx, `INSERT INTO acara
		(tanggal, mulai, selesai, seharian, judul, lokasi, deskripsi, published, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		in.Tanggal, in.Mulai, in.Selesai, boolInt(in.Seharian), in.Judul, in.Lokasi,
		in.Deskripsi, boolInt(published), now, now)
	if err != nil {
		return Acara{}, err
	}
	id, _ := res.LastInsertId()
	return r.Get(ctx, id)
}

func (r *Repo) Update(ctx context.Context, id int64, in Input) (Acara, error) {
	if err := in.normalize(); err != nil {
		return Acara{}, err
	}
	now := time.Now().UTC()
	published := true
	if in.Published != nil {
		published = *in.Published
	}

	res, err := r.db.ExecContext(ctx, `UPDATE acara SET
		tanggal = ?, mulai = ?, selesai = ?, seharian = ?, judul = ?, lokasi = ?,
		deskripsi = ?, published = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`,
		in.Tanggal, in.Mulai, in.Selesai, boolInt(in.Seharian), in.Judul, in.Lokasi,
		in.Deskripsi, boolInt(published), now, id)
	if err != nil {
		return Acara{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Acara{}, ErrNotFound
	}
	return r.Get(ctx, id)
}

func (r *Repo) Get(ctx context.Context, id int64) (Acara, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+columns+` FROM acara WHERE id = ? AND deleted_at IS NULL`, id)
	a, err := scan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Acara{}, ErrNotFound
	}
	return a, err
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`UPDATE acara SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		now, now, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListRange returns acara between two "2006-01-02" dates, inclusive.
// When onlyPublic is true unpublished rows are skipped.
func (r *Repo) ListRange(ctx context.Context, from, to string, onlyPublic bool) ([]Acara, error) {
	where := `deleted_at IS NULL`
	args := []any{}
	if from != "" {
		where += ` AND tanggal >= ?`
		args = append(args, from)
	}
	if to != "" {
		where += ` AND tanggal <= ?`
		args = append(args, to)
	}
	if onlyPublic {
		where += ` AND published = ?`
		args = append(args, 1)
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT `+columns+` FROM acara WHERE `+where+` ORDER BY tanggal ASC, mulai ASC, id ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Acara{}
	for rows.Next() {
		a, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// SetPublished flips one row's visibility without touching the rest of the form.
func (r *Repo) SetPublished(ctx context.Context, id int64, published bool) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE acara SET published = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		boolInt(published), time.Now().UTC(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

const columns = `id, tanggal, mulai, selesai, seharian, judul, lokasi, deskripsi, published, created_at`

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (Acara, error) {
	var a Acara
	var seharian, published int
	err := row.Scan(&a.ID, &a.Tanggal, &a.Mulai, &a.Selesai, &seharian, &a.Judul,
		&a.Lokasi, &a.Deskripsi, &published, &a.CreatedAt)
	a.Seharian = seharian != 0
	a.Published = published != 0
	return a, err
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
