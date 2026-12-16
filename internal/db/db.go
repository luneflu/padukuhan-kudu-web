package db

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"
)

type Dialect string

const (
	SQLite Dialect = "sqlite"
	MySQL  Dialect = "mysql"
)

type DB struct {
	*sql.DB
	Dialect Dialect
}

// Open accepts sqlite://path/to.db or mysql://user:pass@tcp(host:3306)/name
func Open(raw string) (*DB, error) {
	if raw == "" {
		raw = "sqlite://data/app.db"
	}

	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid DATABASE_URL: %w", err)
	}

	var driver, dsn string
	var dialect Dialect

	switch u.Scheme {
	case "sqlite":
		dialect, driver = SQLite, "sqlite"
		file := strings.TrimPrefix(raw, "sqlite://")
		if file == "" || file == ":memory:" {
			file = ":memory:"
		} else if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return nil, fmt.Errorf("create sqlite dir: %w", err)
		}
		dsn = file + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	case "mysql":
		dialect, driver = MySQL, "mysql"
		dsn = strings.TrimPrefix(raw, "mysql://")
		if !strings.Contains(dsn, "parseTime") {
			sep := "?"
			if strings.Contains(dsn, "?") {
				sep = "&"
			}
			dsn += sep + "parseTime=true"
		}
	default:
		return nil, fmt.Errorf("unsupported scheme %q (want sqlite:// or mysql://)", u.Scheme)
	}

	sqlDB, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	if dialect == SQLite {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("ping %s: %w", dialect, err)
	}

	return &DB{DB: sqlDB, Dialect: dialect}, nil
}
