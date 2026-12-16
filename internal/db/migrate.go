package db

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

//go:embed migrations
var migrationsFS embed.FS

// Migrate runs goose Up against the dialect-specific migration folder.
func (d *DB) Migrate() error {
	sub, err := fs.Sub(migrationsFS, "migrations/"+string(d.Dialect))
	if err != nil {
		return fmt.Errorf("migrations for %s: %w", d.Dialect, err)
	}

	goose.SetBaseFS(sub)
	goose.SetDialect(string(d.Dialect))
	return goose.Up(d.DB, ".")
}

// MigrateDown rolls back one migration (dev convenience).
func (d *DB) MigrateDown() error {
	sub, err := fs.Sub(migrationsFS, "migrations/"+string(d.Dialect))
	if err != nil {
		return err
	}
	goose.SetBaseFS(sub)
	goose.SetDialect(string(d.Dialect))
	return goose.Down(d.DB, ".")
}
