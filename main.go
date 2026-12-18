package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"

	"padukuhan-kudu-web/internal/auth"
	"padukuhan-kudu-web/internal/db"
	"padukuhan-kudu-web/internal/surat"
	"padukuhan-kudu-web/internal/user"
	"padukuhan-kudu-web/internal/wilayah"
)

//go:embed all:dist
var buildFS embed.FS

func main() {
	migrate := flag.Bool("migrate", false, "run database migrations")
	seed := flag.Bool("seed", false, "seed hardcoded users (skips existing emails)")
	flag.Parse()

	port := os.Getenv("PORT")
	if port == "" {
		port = "20130"
	}

	database, err := db.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Database: %v", err)
	}
	defer database.Close()
	log.Printf("database: %s", database.Dialect)

	if *migrate {
		if err := database.Migrate(); err != nil {
			log.Fatalf("Migrate: %v", err)
		}
		log.Println("migrations applied")
	}
	if *seed {
		if err := database.UserSeeder(context.Background()); err != nil {
			log.Fatalf("Seed: %v", err)
		}
		if err := database.WilayahSeeder(context.Background()); err != nil {
			log.Fatalf("Seed wilayah: %v", err)
		}
	}

	distFS, err := fs.Sub(buildFS, "dist")
	if err != nil {
		log.Fatalf("Embedded frontend: %v", err)
	}

	userRepo := user.NewRepo(database.DB)
	sessions := auth.NewManager(os.Getenv("SESSION_SECRET"), os.Getenv("SESSION_SECURE") == "true")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Hello World"})
	})

	auth.NewHandler(sessions, userRepo).Register(mux)
	user.NewHandler(userRepo).Register(mux, sessions.Require)

	wilayahRepo := wilayah.NewRepo(database.DB)
	wilayah.NewHandler(wilayahRepo).Register(mux, sessions.Require)

	suratRepo := surat.NewRepo(database.DB)
	surat.NewHandler(suratRepo, surat.NewLimiter(5, 20), wilayahRepo).Register(mux, sessions.Require)

	mux.Handle("/", staticHandler(distFS))

	log.Printf("Padukuhan Kudu server running on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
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
