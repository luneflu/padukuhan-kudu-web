package surat

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"padukuhan-kudu-web/internal/wilayah"
)

const (
	tokenCookie = "pk_surat"
	tokenTTL    = 90 * 24 * time.Hour
)

// OfficialsLookup resolves signature names for a surat's wilayah.
type OfficialsLookup interface {
	Officials(ctx context.Context, rt, rw string) (wilayah.RW, wilayah.RT, string, error)
}

type Handler struct {
	repo      *Repo
	limiter   *Limiter
	officials OfficialsLookup
}

func NewHandler(repo *Repo, limiter *Limiter, officials OfficialsLookup) *Handler {
	return &Handler{repo: repo, limiter: limiter, officials: officials}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *Handler) Register(mux *http.ServeMux, require func(http.HandlerFunc) http.HandlerFunc) {
	// Public
	mux.HandleFunc("POST /api/surat-pengantar", h.create)
	mux.HandleFunc("GET /api/surat-pengantar/saya", h.mine)
	mux.HandleFunc("DELETE /api/surat-pengantar/saya/{id}", h.removeMine)
	// Admin
	mux.HandleFunc("GET /api/surat-pengantar", require(h.list))
	mux.HandleFunc("GET /api/surat-pengantar/{id}", require(h.get))
	mux.HandleFunc("GET /api/surat-pengantar/{id}/pdf", require(h.pdf))
	mux.HandleFunc("DELETE /api/surat-pengantar/{id}", require(h.remove))
}

func clientHash(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip != "" {
		ip = strings.TrimSpace(strings.Split(ip, ",")[0])
	} else {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		ip = host
	}
	sum := sha256.Sum256([]byte(ip))
	return hex.EncodeToString(sum[:])
}

func newToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

// submitterToken reads the browser's submission cookie, creating one if needed.
func submitterToken(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(tokenCookie); err == nil && len(c.Value) >= 32 {
		return c.Value
	}
	t := newToken()
	if t == "" {
		return ""
	}
	http.SetCookie(w, &http.Cookie{
		Name:     tokenCookie,
		Value:    t,
		Path:     "/",
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(tokenTTL.Seconds()),
	})
	return t
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "data tidak valid")
		return
	}

	// Honeypot: real users never fill this hidden field.
	if in.Website != "" {
		writeJSON(w, http.StatusOK, map[string]string{"message": "terkirim"})
		return
	}

	// Dwell time: submissions faster than 3s are bots.
	if t0 := strings.TrimSpace(r.Header.Get("X-Form-Start")); t0 != "" {
		if ms, err := strconv.ParseInt(t0, 10, 64); err == nil {
			if time.Since(time.UnixMilli(ms)) < 3*time.Second {
				writeErr(w, http.StatusTooManyRequests, "kirim ulang setelah mengisi formulir")
				return
			}
		}
	}

	ipHash := clientHash(r)
	if ok, retry := h.limiter.Allow(ipHash); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
		writeErr(w, http.StatusTooManyRequests, "terlalu banyak pengajuan, coba lagi nanti")
		return
	}

	token := submitterToken(w, r)
	s, err := h.repo.Create(r.Context(), in, ipHash, token)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, ErrNama) || errors.Is(err, ErrNIK) ||
			errors.Is(err, ErrNoKK) || errors.Is(err, ErrKeperluan) {
			status = http.StatusUnprocessableEntity
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, s)
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(tokenCookie)
	if err != nil || c.Value == "" {
		writeJSON(w, http.StatusOK, map[string]any{"data": []Surat{}})
		return
	}
	items, err := h.repo.ListByToken(r.Context(), c.Value)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) removeMine(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id tidak valid")
		return
	}
	c, err := r.Cookie(tokenCookie)
	if err != nil {
		writeErr(w, http.StatusNotFound, "permohonan tidak ditemukan")
		return
	}
	if err := h.repo.DeleteByToken(r.Context(), id, c.Value); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeErr(w, status, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.List(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id tidak valid")
		return
	}
	s, err := h.repo.Get(r.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeErr(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id tidak valid")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeErr(w, status, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) pdf(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id tidak valid")
		return
	}
	s, err := h.repo.Get(r.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeErr(w, status, err.Error())
		return
	}

	var off Officials
	if h.officials != nil {
		if wil, rt, dukuh, err := h.officials.Officials(r.Context(), s.RT, s.RW); err == nil {
			off = Officials{KetuaRT: rt.Ketua, KetuaRW: wil.Ketua, Dukuh: dukuh}
		}
	}

	buf, err := RenderPDF(s, off)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	name := "surat-pengantar-" + strings.ReplaceAll(s.Nomor, "/", "-") + ".pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(buf)
}
