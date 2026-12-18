package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// newTestApp builds an App on a temp sqlite file with migrations + seed applied.
func newTestApp(t *testing.T) *App {
	t.Helper()

	dir := t.TempDir()
	url := "sqlite://" + filepath.Join(dir, "app.db")

	a, err := New(context.Background(), Config{
		DatabaseURL:   url,
		SessionSecret: "test-secret",
	}, fstest.MapFS{
		"index.html": {Data: []byte("<html>ok</html>")},
	})
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() { a.Close() })

	if err := a.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := a.db.UserSeeder(context.Background()); err != nil {
		t.Fatalf("seed users: %v", err)
	}
	if err := a.db.WilayahSeeder(context.Background()); err != nil {
		t.Fatalf("seed wilayah: %v", err)
	}
	return a
}

type response struct {
	status int
	body   map[string]any
	raw    string
	header http.Header
}

func do(t *testing.T, h http.Handler, method, path, body string, cookies ...*http.Cookie) response {
	t.Helper()

	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	for _, c := range cookies {
		r.AddCookie(c)
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	res := response{status: w.Code, raw: w.Body.String(), header: w.Header()}
	_ = json.Unmarshal(w.Body.Bytes(), &res.body)
	return res
}

func login(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()

	res := do(t, h, "POST", "/api/auth/login", `{"email":"admin@kudu.test","password":"admin12345"}`)
	if res.status != http.StatusOK {
		t.Fatalf("login: status %d body %s", res.status, res.raw)
	}
	for _, c := range (&httptest.ResponseRecorder{HeaderMap: res.header}).Result().Cookies() {
		if c.Name == "pk_session" {
			return c
		}
	}
	t.Fatal("login: no pk_session cookie")
	return nil
}

func decode[T any](t *testing.T, r io.Reader) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(r).Decode(&v); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return v
}
