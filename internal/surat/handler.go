package surat

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"padukuhan-kudu-web/internal/api"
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
	onCreate  func(ctx context.Context, id int64)
}

// SetOnCreate registers a hook fired after a surat is stored (push queue).
func (h *Handler) SetOnCreate(fn func(ctx context.Context, id int64)) { h.onCreate = fn }

func NewHandler(repo *Repo, limiter *Limiter, officials OfficialsLookup) *Handler {
	return &Handler{repo: repo, limiter: limiter, officials: officials}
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

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}

	// Honeypot: real users never fill this hidden field.
	if in.Website != "" {
		api.OK(w, map[string]string{"message": "Permohonan diterima."})
		return
	}

	// Dwell time: submissions faster than 3s are bots.
	if t0 := strings.TrimSpace(r.Header.Get("X-Form-Start")); t0 != "" {
		if ms, err := strconv.ParseInt(t0, 10, 64); err == nil {
			if time.Since(time.UnixMilli(ms)) < 3*time.Second {
				api.FailProblem(w, api.Problem{Status: http.StatusTooManyRequests, Code: api.CodeTooMany, Message: "Formulir terkirim terlalu cepat. Isi formulir lalu kirim ulang."})
				return
			}
		}
	}

	ipHash := clientHash(r)
	if ok, retry := h.limiter.Allow(ipHash); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
		api.FailProblem(w, api.Problem{Status: http.StatusTooManyRequests, Code: api.CodeTooMany, Message: "Terlalu banyak pengajuan dari jaringan ini. Coba lagi nanti."})
		return
	}

	token := submitterToken(w, r)
	s, err := h.repo.Create(r.Context(), in, ipHash, token)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	if h.onCreate != nil {
		h.onCreate(r.Context(), s.ID)
	}
	api.Created(w, s)
}

func (h *Handler) Mine(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(tokenCookie)
	if err != nil || c.Value == "" {
		api.OK(w, map[string]any{"data": []Surat{}})
		return
	}
	items, err := h.repo.ListByToken(r.Context(), c.Value)
	if err != nil {
		api.Error(w, http.StatusInternalServerError, api.MsgServerError)
		return
	}
	api.OK(w, map[string]any{"data": items})
}

func (h *Handler) DeleteMine(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	c, err := r.Cookie(tokenCookie)
	if err != nil {
		api.Fail(w, http.StatusNotFound, ErrNotFound)
		return
	}
	if err := h.repo.DeleteByToken(r.Context(), id, c.Value); err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.NoContent(w)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	per, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	page, per = NormalizePage(page, per)

	items, total, err := h.repo.ListPage(r.Context(), page, per, r.URL.Query().Get("status"))
	if err != nil {
		api.Fail(w, 0, err)
		return
	}

	last := (total + per - 1) / per
	if last < 1 {
		last = 1
	}
	if page > last {
		page = last
	}

	counts, err := h.repo.Counts(r.Context())
	if err != nil {
		api.Fail(w, 0, err)
		return
	}

	api.OK(w, map[string]any{
		"data": items,
		"meta": map[string]any{
			"page":     page,
			"per_page": per,
			"total":    total,
			"last":     last,
			"counts":   counts,
		},
	})
}

// SetStatus updates one surat's status.
func (h *Handler) SetStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}
	if err := h.repo.UpdateStatus(r.Context(), id, in.Status); err != nil {
		api.Fail(w, 0, err)
		return
	}
	counts, err := h.repo.Counts(r.Context())
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, map[string]any{"status": in.Status, "counts": counts})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	s, err := h.repo.Get(r.Context(), id)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, s)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.NoContent(w)
}

func (h *Handler) PDF(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	s, err := h.repo.Get(r.Context(), id)
	if err != nil {
		api.Fail(w, 0, err)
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
		api.Error(w, http.StatusInternalServerError, api.MsgServerError)
		return
	}

	name := "surat-pengantar-" + strings.ReplaceAll(s.Nomor, "/", "-") + ".pdf"
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Write(buf)
}
