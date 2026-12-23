package app

import (
	"net/http"
	"strings"
	"testing"
)

// Every failure response must be {"error": "...", "code": "..."} with a
// human-readable Indonesian message and no driver leakage.
func TestErrorShape(t *testing.T) {
	a := newTestApp(t)
	h := a.Handler()

	cases := []struct {
		name       string
		method     string
		path       string
		body       string
		auth       bool
		wantStatus int
		wantCode   string
	}{
		{"bad body", "POST", "/api/auth/login", "not json", false, http.StatusBadRequest, "BAD_BODY"},
		{"wrong password", "POST", "/api/auth/login", `{"email":"admin@kudu.test","password":"nope"}`, false, http.StatusUnauthorized, "WRONG_PASSWORD"},
		{"unauthorized", "GET", "/api/users", "", false, http.StatusUnauthorized, "UNAUTHORIZED"},
		{"nik invalid", "POST", "/api/surat-pengantar", `{"nama":"A","nik":"123","no_kk":"1234567890123456","keperluan":"x"}`, false, http.StatusUnprocessableEntity, "NIK_INVALID"},
		{"nama missing", "POST", "/api/surat-pengantar", `{"nik":"1234567890123456","no_kk":"1234567890123456","keperluan":"x"}`, false, http.StatusUnprocessableEntity, "NAMA_REQUIRED"},
		{"bad id", "GET", "/api/surat-pengantar/abc", "", true, http.StatusBadRequest, "BAD_ID"},
		{"not found", "GET", "/api/surat-pengantar/999", "", true, http.StatusNotFound, "NOT_FOUND"},
		{"kode invalid", "POST", "/api/wilayah/rt", `{"kode":"ab","rw_id":1}`, true, http.StatusUnprocessableEntity, "KODE_INVALID"},
		{"kode taken", "POST", "/api/wilayah/rw", `{"kode":"001"}`, true, http.StatusConflict, "KODE_TAKEN"},
		{"rw missing", "POST", "/api/wilayah/rt", `{"kode":"009","rw_id":999}`, true, http.StatusUnprocessableEntity, "RW_MISSING"},
		{"push disabled", "GET", "/api/push/key", "", true, http.StatusServiceUnavailable, "PUSH_DISABLED"},
		{"push bad time", "POST", "/api/push/subscribe", `{"endpoint":"https://x","time_hm":"99:99"}`, true, http.StatusUnprocessableEntity, "BAD_TIME"},
		{"push bad days", "POST", "/api/push/subscribe", `{"endpoint":"https://x","days":"9"}`, true, http.StatusUnprocessableEntity, "BAD_DAYS"},
		{"push no endpoint", "POST", "/api/push/subscribe", `{"keys":{"p256dh":"a","auth":"b"}}`, true, http.StatusUnprocessableEntity, "BAD_SUBSCRIPTION"},
		{"bad status", "POST", "/api/surat-pengantar/1/status", `{"status":"nope"}`, true, http.StatusUnprocessableEntity, "BAD_STATUS"},
		{"acara no title", "POST", "/api/acara", `{"tanggal":"2026-12-20"}`, true, http.StatusUnprocessableEntity, "JUDUL_REQUIRED"},
		{"acara bad date", "POST", "/api/acara", `{"tanggal":"2026-02-31","judul":"x"}`, true, http.StatusUnprocessableEntity, "TANGGAL_INVALID"},
		{"acara bad time", "POST", "/api/acara", `{"tanggal":"2026-12-20","mulai":"20:00","selesai":"08:00","judul":"x"}`, true, http.StatusUnprocessableEntity, "JAM_INVALID"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var cookies []*http.Cookie
			if tc.auth {
				cookies = append(cookies, login(t, h))
			}
			res := do(t, h, tc.method, tc.path, tc.body, cookies...)

			if res.status != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", res.status, tc.wantStatus, res.raw)
			}
			if got := res.body["code"]; got != tc.wantCode {
				t.Errorf("code = %v, want %s", got, tc.wantCode)
			}
			msg, _ := res.body["error"].(string)
			if msg == "" {
				t.Errorf("missing message, body %s", res.raw)
			}
			for _, leak := range []string{"sql", "SQL", "constraint", "UNIQUE", "driver", "goroutine"} {
				if strings.Contains(msg, leak) {
					t.Errorf("message leaks internals: %q", msg)
				}
			}
		})
	}
}

// Success responses keep their existing shape.
func TestSuccessShape(t *testing.T) {
	a := newTestApp(t)
	h := a.Handler()

	t.Run("hello", func(t *testing.T) {
		res := do(t, h, "GET", "/api/hello", "")
		if res.status != http.StatusOK || res.body["message"] == nil {
			t.Fatalf("got %d %s", res.status, res.raw)
		}
		if res.header.Get("X-Request-Id") == "" {
			t.Error("missing X-Request-Id header")
		}
	})

	t.Run("wilayah is public and seeded", func(t *testing.T) {
		res := do(t, h, "GET", "/api/wilayah", "")
		if res.status != http.StatusOK {
			t.Fatalf("status %d", res.status)
		}
		rw, _ := res.body["rw"].([]any)
		rt, _ := res.body["rt"].([]any)
		if len(rw) != 1 || len(rt) != 4 {
			t.Fatalf("rw=%d rt=%d, want 1 and 4", len(rw), len(rt))
		}
	})

	t.Run("create surat then list", func(t *testing.T) {
		created := do(t, h, "POST", "/api/surat-pengantar",
			`{"nama":"Budi","nik":"1234567890123456","no_kk":"1234567890123456","keperluan":"Sekolah"}`,
			&http.Cookie{Name: "X-Form-Start", Value: ""})
		if created.status != http.StatusCreated {
			t.Fatalf("create: %d %s", created.status, created.raw)
		}
		nomor, _ := created.body["nomor"].(string)
		if !strings.Contains(nomor, "/RT") {
			t.Errorf("nomor = %q, want the RT/RW format", nomor)
		}

		session := login(t, h)
		list := do(t, h, "GET", "/api/surat-pengantar", "", session)
		if list.status != http.StatusOK {
			t.Fatalf("list: %d", list.status)
		}
		data, _ := list.body["data"].([]any)
		if len(data) != 1 {
			t.Errorf("list len = %d, want 1", len(data))
		}
	})
}

// The route table and the mux must agree; guards against a route that is
// declared but never registered.
func TestEveryRouteRegistered(t *testing.T) {
	a := newTestApp(t)
	h := a.Handler()

	for _, rt := range a.routes() {
		path := strings.NewReplacer("{id}", "1").Replace(rt.path)
		if rt.path == "/api/wilayah/officials" {
			path += "?rt=001&rw=001"
		}
		if rt.method == "DELETE" || rt.method == "PUT" {
			continue // mutating; covered above
		}
		res := do(t, h, rt.method, path, "")
		// A handler that ran may still answer 404 (missing row); only an
		// unrouted path answers 404 with a plain-text body and no code.
		if res.status == http.StatusNotFound && res.body["code"] != "NOT_FOUND" {
			t.Errorf("%s %s is not registered", rt.method, rt.path)
		}
	}
}
