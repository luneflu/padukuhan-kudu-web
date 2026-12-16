package db

import (
	"context"
	"errors"
	"log"

	"padukuhan-kudu-web/internal/user"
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
