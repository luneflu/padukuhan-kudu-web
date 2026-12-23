package main

import (
	"context"
	"embed"
	"flag"
	"log"
	"net/http"
	"os"

	"padukuhan-kudu-web/internal/app"
)

//go:embed all:dist
var buildFS embed.FS

func main() {
	migrate := flag.Bool("migrate", false, "run database migrations")
	seed := flag.Bool("seed", false, "seed hardcoded users and wilayah rows")
	flag.Parse()

	app.LoadDotEnv(".env")

	port := os.Getenv("PORT")
	if port == "" {
		port = "20130"
	}

	a, err := app.New(context.Background(), app.FromEnv(), app.MustFS(buildFS))
	if err != nil {
		log.Fatalf("Startup: %v", err)
	}
	defer a.Close()
	log.Printf("database: %s", a.Dialect())

	// Always migrate on boot: a missing table must never reach a request.
	if err := a.Migrate(); err != nil {
		log.Fatalf("Migrate: %v", err)
	}
	if *migrate {
		log.Println("migrations applied")
	}
	if *seed {
		if err := a.Seed(context.Background()); err != nil {
			log.Fatalf("Seed: %v", err)
		}
	}
	// -migrate / -seed are one-shot commands: do not start the server.
	if *migrate || *seed {
		return
	}

	log.Printf("Padukuhan Kudu server running on :%s", port)
	if err := http.ListenAndServe(":"+port, a.Handler()); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
