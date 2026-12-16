package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
)

//go:embed all:dist
var buildFS embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "20130"
	}

	distFS, err := fs.Sub(buildFS, "dist")
	if err != nil {
		log.Fatalf("Failed to load embedded frontend: %v", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Hello World"})
	})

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
