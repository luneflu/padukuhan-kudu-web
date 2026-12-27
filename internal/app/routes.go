package app

import (
	"net/http"
	"path"
	"strings"

	"padukuhan-kudu-web/internal/api"
)

// route is one API endpoint. Everything about the API surface lives here so
// adding an endpoint is a single line, and `go doc` answers "what exists?".
type route struct {
	method  string
	path    string
	handler http.HandlerFunc
	auth    bool
	public  bool // listed in the README/docs as a public endpoint
}

// routes is the API table. Order does not matter; ServeMux picks the most
// specific pattern.
func (a *App) routes() []route {
	return []route{
		// Diagnostics
		{method: "GET", path: "/api/hello", handler: a.hello, public: true},

		// Auth
		{method: "POST", path: "/api/auth/login", handler: a.auth.Login, public: true},
		{method: "POST", path: "/api/auth/logout", handler: a.auth.Logout, public: true},
		{method: "GET", path: "/api/auth/me", handler: a.auth.Me, public: true},

		// Users (admin)
		{method: "GET", path: "/api/users", handler: a.users.List, auth: true},
		{method: "POST", path: "/api/users", handler: a.users.Create, auth: true},
		{method: "GET", path: "/api/users/{id}", handler: a.users.Get, auth: true},
		{method: "PUT", path: "/api/users/{id}", handler: a.users.Update, auth: true},
		{method: "DELETE", path: "/api/users/{id}", handler: a.users.Delete, auth: true},

		// Wilayah: reads are public, writes are admin-only
		{method: "GET", path: "/api/wilayah", handler: a.wilayah.List, public: true},
		{method: "GET", path: "/api/wilayah/officials", handler: a.wilayah.Officials, public: true},
		{method: "POST", path: "/api/wilayah/rw", handler: a.wilayah.SaveRW, auth: true},
		{method: "POST", path: "/api/wilayah/rt", handler: a.wilayah.SaveRT, auth: true},
		{method: "POST", path: "/api/wilayah/dukuh", handler: a.wilayah.SaveDukuh, auth: true},
		{method: "DELETE", path: "/api/wilayah/rw/{id}", handler: a.wilayah.DeleteRW, auth: true},
		{method: "DELETE", path: "/api/wilayah/rt/{id}", handler: a.wilayah.DeleteRT, auth: true},

		// Push notifications (admin)
		{method: "GET", path: "/api/push/key", handler: a.push.Key, auth: true},
		{method: "POST", path: "/api/push/subscribe", handler: a.push.Subscribe, auth: true},
		{method: "DELETE", path: "/api/push/subscribe", handler: a.push.Unsubscribe, auth: true},
		{method: "POST", path: "/api/push/test", handler: a.push.Test, auth: true},

		// Agenda: reads are public, writes are admin-only
		{method: "GET", path: "/api/acara", handler: a.acara.List, public: true},
		{method: "GET", path: "/api/acara/{id}", handler: a.acara.Get, public: true},
		{method: "GET", path: "/api/admin/acara", handler: a.acara.ListAll, auth: true},
		{method: "POST", path: "/api/acara", handler: a.acara.Create, auth: true},
		{method: "PUT", path: "/api/acara/{id}", handler: a.acara.Update, auth: true},
		{method: "POST", path: "/api/acara/{id}/publish", handler: a.acara.Publish, auth: true},
		{method: "DELETE", path: "/api/acara/{id}", handler: a.acara.Delete, auth: true},

		// Surat pengantar
		{method: "POST", path: "/api/surat-pengantar", handler: a.surat.Create, public: true},
		{method: "GET", path: "/api/surat-pengantar/saya", handler: a.surat.Mine, public: true},
		{method: "DELETE", path: "/api/surat-pengantar/saya/{id}", handler: a.surat.DeleteMine, public: true},
		{method: "GET", path: "/api/surat-pengantar", handler: a.surat.List, auth: true},
		{method: "GET", path: "/api/surat-pengantar/{id}", handler: a.surat.Get, auth: true},
		{method: "GET", path: "/api/surat-pengantar/{id}/pdf", handler: a.surat.PDF, auth: true},
		{method: "POST", path: "/api/surat-pengantar/{id}/status", handler: a.surat.SetStatus, auth: true},
		{method: "DELETE", path: "/api/surat-pengantar/{id}", handler: a.surat.Delete, auth: true},
	}
}

// mux registers every route, wrapping admin endpoints in the middleware chain.
func (a *App) mux() http.Handler {
	mux := http.NewServeMux()

	for _, rt := range a.routes() {
		h := rt.handler
		if rt.auth {
			h = api.Chain(h, a.require, api.Recover, api.AccessLog, api.RequestID)
		} else {
			h = api.Chain(h, api.Recover, api.AccessLog, api.RequestID)
		}
		mux.HandleFunc(rt.method+" "+rt.path, h)
	}

	mux.Handle("/admin/", a.adminGuard(a.static))
	mux.Handle("/admin", a.adminGuard(a.static))
	mux.Handle("/", a.static)
	return mux
}

func (a *App) hello(w http.ResponseWriter, r *http.Request) {
	api.OK(w, map[string]string{"message": "Halo dari server Padukuhan Kudu."})
}

// adminGuard redirects anonymous visitors to the login page before any admin
// HTML is sent, so there is no render-then-redirect flash.
func (a *App) adminGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Login page and static assets (sw.js, manifest, icons) stay public.
		if strings.HasPrefix(r.URL.Path, "/admin/login") || path.Ext(r.URL.Path) != "" {
			next.ServeHTTP(w, r)
			return
		}
		s, ok := a.sessions.Read(r)
		if !ok {
			http.Redirect(w, r, "/admin/login", http.StatusFound)
			return
		}
		// Pengguna is admin-only.
		if strings.HasPrefix(r.URL.Path, "/admin/users") && s.Role != "admin" {
			http.Redirect(w, r, "/admin", http.StatusFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}
