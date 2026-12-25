// Package app wires every dependency and exposes one http.Handler. Keeping the
// wiring here (instead of main) makes the whole server testable with httptest.
package app

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"

	"padukuhan-kudu-web/internal/acara"
	"padukuhan-kudu-web/internal/api"
	"padukuhan-kudu-web/internal/auth"
	"padukuhan-kudu-web/internal/db"
	"padukuhan-kudu-web/internal/push"
	"padukuhan-kudu-web/internal/surat"
	"padukuhan-kudu-web/internal/user"
	"padukuhan-kudu-web/internal/wilayah"
)

// Config is the runtime configuration, read from the environment by main.
type Config struct {
	DatabaseURL   string
	SessionSecret string
	SessionSecure bool
	VAPIDPublic   string
	VAPIDPrivate  string
	VAPIDSubject  string
}

// App owns the database and the HTTP handler.
type App struct {
	db      *db.DB
	dialect db.Dialect
	static  http.Handler
	require api.Middleware

	sessions *auth.Manager
	auth     *auth.Handler
	users    *user.Handler
	wilayah  *wilayah.Handler
	surat    *surat.Handler
	acara    *acara.Handler
	push     *push.Handler
}

// New opens the database, builds every handler and returns the app.
// The caller owns DB and must Close it.
func New(ctx context.Context, cfg Config, distFS fs.FS) (*App, error) {
	database, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	sessions := auth.NewManager(cfg.SessionSecret, cfg.SessionSecure)

	userRepo := user.NewRepo(database.DB)
	wilayahRepo := wilayah.NewRepo(database.DB)

	a := &App{
		db:      database,
		dialect: database.Dialect,
		static:  staticHandler(distFS),
		require: sessions.Require,

		sessions: sessions,

		auth:    auth.NewHandler(sessions, userRepo),
		users:   user.NewHandler(userRepo),
		wilayah: wilayah.NewHandler(wilayahRepo),
		surat:   surat.NewHandler(surat.NewRepo(database.DB), surat.NewLimiter(5, 20), wilayahRepo),
		acara:   acara.NewHandler(acara.NewRepo(database.DB)),
	}

	vapid := push.VAPID{Public: cfg.VAPIDPublic, Private: cfg.VAPIDPrivate, Subject: cfg.VAPIDSubject}
	pushRepo := push.NewRepo(database.DB)
	pushSender := push.NewSender(pushRepo, vapid)
	a.push = push.NewHandler(pushRepo, pushSender, vapid)

	// Notify inside the configured window; outside it, nothing is queued.
	a.surat.SetOnCreate(func(ctx context.Context, id int64) {
		if err := pushRepo.EnqueueSurat(ctx, id); err != nil {
			log.Printf("push: enqueue surat %d: %v", id, err)
			return
		}
		if err := pushSender.Sweep(ctx); err != nil {
			log.Printf("push: send surat %d: %v", id, err)
		}
	})

	go pushSender.Run(ctx)
	return a, nil
}

// Handler returns the complete server: API routes plus the embedded frontend.
func (a *App) Handler() http.Handler { return a.mux() }

// Close releases the database.
func (a *App) Close() error { return a.db.Close() }

// Dialect reports "sqlite" or "mysql".
func (a *App) Dialect() db.Dialect { return a.dialect }

// Migrate runs goose migrations.
func (a *App) Migrate() error { return a.db.Migrate() }

// Seed inserts the hardcoded admin users, wilayah rows and dukuh name.
func (a *App) Seed(ctx context.Context) error {
	if err := a.db.UserSeeder(ctx); err != nil {
		return err
	}
	if err := a.db.WilayahSeeder(ctx); err != nil {
		return err
	}
	if err := a.db.SuratSeeder(ctx); err != nil {
		return err
	}
	return a.db.AcaraSeeder(ctx)
}

func init() {
	// Go ships no mime mapping for the PWA manifest extension.
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

// MustFS returns the embedded dist directory.
func MustFS(buildFS embed.FS) fs.FS {
	sub, err := fs.Sub(buildFS, "dist")
	if err != nil {
		log.Fatalf("embedded frontend: %v", err)
	}
	return sub
}

// staticHandler serves embedded files, falling back to <path>/index.html
// so Astro's clean URLs (/profil -> /profil/index.html) work.
func staticHandler(distFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(distFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			fileServer.ServeHTTP(w, r)
			return
		}
		if _, err := fs.Stat(distFS, name); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}
		if _, err := fs.Stat(distFS, path.Join(name, "index.html")); err == nil {
			r.URL.Path = "/" + path.Join(name, "index.html")
			fileServer.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
	})
}

// FromEnv reads Config from the process environment.
func FromEnv() Config {
	return Config{
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
		SessionSecure: os.Getenv("SESSION_SECURE") == "true",
		VAPIDPublic:   os.Getenv("VAPID_PUBLIC"),
		VAPIDPrivate:  os.Getenv("VAPID_PRIVATE"),
		VAPIDSubject:  os.Getenv("VAPID_SUBJECT"),
	}
}
