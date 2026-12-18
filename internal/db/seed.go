package db

import (
	"context"
	"errors"
	"log"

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
