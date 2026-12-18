package wilayah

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
	ErrNotFound  = api.NewProblem(api.CodeNotFound, "Wilayah tidak ditemukan.")
	ErrKode      = api.NewProblem(api.CodeKode, "Kode wilayah harus 3 angka, misalnya 001.")
	ErrKodeTaken = api.NewProblem(api.CodeCodeTaken, "Kode wilayah itu sudah dipakai.")
	ErrRWMissing = api.NewProblem(api.CodeRWMissing, "RW untuk RT ini belum ada. Tambah RW dahulu.")
)

type RW struct {
	ID    int64  `json:"id"`
	Kode  string `json:"kode"`
	Ketua string `json:"ketua"`
}

type RT struct {
	ID     int64  `json:"id"`
	Kode   string `json:"kode"`
	RWID   int64  `json:"rw_id"`
	RwKode string `json:"rw_kode"`
	Ketua  string `json:"ketua"`
}

type Repo struct{ db *sql.DB }

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

func normalizeKode(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return ""
		}
		n = n*10 + int(r-'0')
	}
	if n > 999 {
		return ""
	}
	return fmt.Sprintf("%03d", n)
}

func (r *Repo) ListRW(ctx context.Context) ([]RW, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, kode, ketua FROM rw ORDER BY kode`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RW{}
	for rows.Next() {
		var w RW
		if err := rows.Scan(&w.ID, &w.Kode, &w.Ketua); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (r *Repo) ListRT(ctx context.Context) ([]RT, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.kode, t.rw_id, w.kode, t.ketua
		 FROM rt t JOIN rw w ON w.id = t.rw_id ORDER BY w.kode, t.kode`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RT{}
	for rows.Next() {
		var t RT
		if err := rows.Scan(&t.ID, &t.Kode, &t.RWID, &t.RwKode, &t.Ketua); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// Dukuh returns the single padukuhan-level dukuh name.
func (r *Repo) Dukuh(ctx context.Context) (string, error) {
	var d string
	err := r.db.QueryRowContext(ctx, `SELECT dukuh FROM padukuhan WHERE id = 1`).Scan(&d)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return d, err
}

// Officials resolves names for a (rt, rw) code pair used on a surat.
func (r *Repo) Officials(ctx context.Context, rtKode, rwKode string) (RW, RT, string, error) {
	var w RW
	var t RT
	err := r.db.QueryRowContext(ctx, `SELECT id, kode, ketua FROM rw WHERE kode = ?`,
		normalizeKode(rwKode)).Scan(&w.ID, &w.Kode, &w.Ketua)
	if errors.Is(err, sql.ErrNoRows) {
		return RW{}, RT{}, "", ErrNotFound
	}
	if err != nil {
		return RW{}, RT{}, "", err
	}
	dukuh, err := r.Dukuh(ctx)
	if err != nil {
		return RW{}, RT{}, "", err
	}
	err = r.db.QueryRowContext(ctx, `SELECT id, kode, rw_id, ketua FROM rt WHERE rw_id = ? AND kode = ?`,
		w.ID, normalizeKode(rtKode)).Scan(&t.ID, &t.Kode, &t.RWID, &t.Ketua)
	if errors.Is(err, sql.ErrNoRows) {
		return w, RT{}, dukuh, nil
	}
	return w, t, dukuh, err
}

func (r *Repo) SaveDukuh(ctx context.Context, name string) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE padukuhan SET dukuh = ?, updated_at = ? WHERE id = 1`, name, now)
	return err
}

// uniqueErr turns a driver duplicate-key error into a friendly message.
func uniqueErr(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "unique"):
		return ErrKodeTaken
	case strings.Contains(msg, "foreign key"):
		return ErrRWMissing
	}
	return err
}

func (r *Repo) SaveRW(ctx context.Context, id int64, kode, ketua string) error {
	kode = normalizeKode(kode)
	if len(kode) != 3 {
		return ErrKode
	}
	now := time.Now().UTC()
	var err error
	if id == 0 {
		_, err = r.db.ExecContext(ctx,
			`INSERT INTO rw (kode, ketua, created_at, updated_at) VALUES (?,?,?,?)`,
			kode, ketua, now, now)
		return uniqueErr(err)
	} else {
		_, err = r.db.ExecContext(ctx,
			`UPDATE rw SET kode = ?, ketua = ?, updated_at = ? WHERE id = ?`,
			kode, ketua, now, id)
	}
	return err
}

func (r *Repo) SaveRT(ctx context.Context, id int64, kode string, rwID int64, ketua string) error {
	kode = normalizeKode(kode)
	if len(kode) != 3 {
		return ErrKode
	}
	now := time.Now().UTC()
	var err error
	if id == 0 {
		_, err = r.db.ExecContext(ctx,
			`INSERT INTO rt (kode, rw_id, ketua, created_at, updated_at) VALUES (?,?,?,?,?)`,
			kode, rwID, ketua, now, now)
		return uniqueErr(err)
	} else {
		_, err = r.db.ExecContext(ctx,
			`UPDATE rt SET kode = ?, rw_id = ?, ketua = ?, updated_at = ? WHERE id = ?`,
			kode, rwID, ketua, now, id)
	}
	return err
}

func (r *Repo) DeleteRW(ctx context.Context, id int64) error {
	return r.deleteRow(ctx, `DELETE FROM rw WHERE id = ?`, id)
}

func (r *Repo) DeleteRT(ctx context.Context, id int64) error {
	return r.deleteRow(ctx, `DELETE FROM rt WHERE id = ?`, id)
}

func (r *Repo) deleteRow(ctx context.Context, query string, id int64) error {
	res, err := r.db.ExecContext(ctx, query, id)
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
