package db

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"time"

	"padukuhan-kudu-web/internal/acara"
	"padukuhan-kudu-web/internal/surat"
	"padukuhan-kudu-web/internal/user"
	"padukuhan-kudu-web/internal/wilayah"
)

// UserSeeder inserts the hardcoded users from seeders.go.
// Idempotent: existing emails are skipped (Laravel firstOrCreate behaviour).
func (d *DB) UserSeeder(ctx context.Context) error {
	repo := user.NewRepo(d.DB)

	for _, s := range userSeeder {
		u, err := repo.Create(ctx, user.Input{
			Name:     s.Name,
			Email:    s.Email,
			Password: s.Password,
			Role:     s.Role,
		})
		if err != nil {
			if errors.Is(err, user.ErrEmailTaken) {
				log.Printf("seeder: %s already exists, skipped", s.Email)
				continue
			}
			return err
		}
		log.Printf("seeder: created %s (id=%d)", u.Email, u.ID)
	}
	return nil
}

// WilayahSeeder inserts RW/RT codes if the tables are empty.
func (d *DB) WilayahSeeder(ctx context.Context) error {
	repo := wilayah.NewRepo(d.DB)

	rws, err := repo.ListRW(ctx)
	if err != nil {
		return err
	}
	byKode := map[string]int64{}
	for _, w := range rws {
		byKode[w.Kode] = w.ID
	}

	if len(rws) == 0 {
		for _, s := range rwSeeder {
			if err := repo.SaveRW(ctx, 0, s.Kode, s.Ketua); err != nil {
				return err
			}
			log.Printf("seeder: created RW %s", s.Kode)
		}
		rws, err = repo.ListRW(ctx)
		if err != nil {
			return err
		}
		for _, w := range rws {
			byKode[w.Kode] = w.ID
		}
	}

	if dukuhSeeder != "" {
		if err := repo.SaveDukuh(ctx, dukuhSeeder); err != nil {
			return err
		}
		log.Printf("seeder: set dukuh %q", dukuhSeeder)
	}

	rts, err := repo.ListRT(ctx)
	if err != nil {
		return err
	}
	if len(rts) > 0 {
		log.Printf("seeder: %d RT already exist, skipped", len(rts))
		return nil
	}

	for _, s := range rtSeeder {
		rwID, ok := byKode[s.RwKode]
		if !ok {
			log.Printf("seeder: RW %s missing, skip RT %s", s.RwKode, s.Kode)
			continue
		}
		if err := repo.SaveRT(ctx, 0, s.Kode, rwID, s.Ketua); err != nil {
			return err
		}
		log.Printf("seeder: created RT %s (RW %s)", s.Kode, s.RwKode)
	}
	return nil
}

// SuratSeeder inserts the sample surat rows that are not in the table yet.
// Idempotent per NIK, so hand-made rows are left alone.
func (d *DB) SuratSeeder(ctx context.Context) error {
	repo := surat.NewRepo(d.DB)

	existing := map[string]bool{}
	rows, err := d.DB.QueryContext(ctx, `SELECT nik FROM surat_pengantar WHERE deleted_at IS NULL`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var nik string
		if err := rows.Scan(&nik); err != nil {
			rows.Close()
			return err
		}
		existing[nik] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, s := range suratSeeder {
		if existing[s.NIK] {
			continue
		}
		out, err := repo.Create(ctx, surat.Input{
			RT: s.RT, RW: s.RW,
			Nama: s.Nama, TempatLahir: s.TempatLahir, TanggalLahir: s.TanggalLahir,
			JenisKelamin: s.JenisKelamin, StatusPerkawinan: s.StatusPerkawinan,
			Agama: s.Agama, Pendidikan: s.Pendidikan, GolonganDarah: s.GolonganDarah,
			Pekerjaan: s.Pekerjaan, Alamat: s.Alamat,
			NoKK: s.NoKK, NIK: s.NIK, Keperluan: s.Keperluan,
		}, "seeder", "seeder")
		if err != nil {
			return err
		}
		log.Printf("seeder: created surat %s for %s", out.Nomor, out.Nama)
	}
	return nil
}

// AcaraSeeder inserts random agenda rows across the current month.
func (d *DB) AcaraSeeder(ctx context.Context) error {
	repo := acara.NewRepo(d.DB)

	var n int
	if err := d.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM acara WHERE deleted_at IS NULL`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}

	now := time.Now()
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	last := first.AddDate(0, 1, -1)
	days := last.Day()

	rng := rand.New(rand.NewSource(now.UnixNano()))
	count := 10 + rng.Intn(7) // 10..16 acara per month
	taken := map[int]bool{}

	for i := 0; i < count; i++ {
		day := 1 + rng.Intn(days)
		for taken[day] && len(taken) < days {
			day = 1 + rng.Intn(days)
		}
		taken[day] = true

		seharian := rng.Intn(5) == 0
		mulai, selesai := "", ""
		if !seharian {
			h := 6 + rng.Intn(13) // 06:00..18:00
			dur := 1 + rng.Intn(3)
			mulai = fmt.Sprintf("%02d:00", h)
			selesai = fmt.Sprintf("%02d:00", min(h+dur, 23))
		}

		out, err := repo.Create(ctx, acara.Input{
			Tanggal:   first.AddDate(0, 0, day-1).Format("2006-01-02"),
			Mulai:     mulai,
			Selesai:   selesai,
			Seharian:  seharian,
			Judul:     acaraJudul[rng.Intn(len(acaraJudul))],
			Lokasi:    acaraLokasi[rng.Intn(len(acaraLokasi))],
			Deskripsi: acaraDeskripsi[rng.Intn(len(acaraDeskripsi))],
		})
		if err != nil {
			return err
		}
		log.Printf("seeder: created acara %q on %s", out.Judul, out.Tanggal)
	}
	return nil
}
