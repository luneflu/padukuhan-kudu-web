package wilayah

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type Handler struct{ repo *Repo }

func NewHandler(repo *Repo) *Handler { return &Handler{repo: repo} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// Register mounts public read + admin write routes.
func (h *Handler) Register(mux *http.ServeMux, require func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /api/wilayah", h.list)
	mux.HandleFunc("GET /api/wilayah/officials", h.officials)
	mux.HandleFunc("POST /api/wilayah/dukuh", require(h.saveDukuh))

	mux.HandleFunc("POST /api/wilayah/rw", require(h.saveRW))
	mux.HandleFunc("POST /api/wilayah/rt", require(h.saveRT))
	mux.HandleFunc("DELETE /api/wilayah/rw/{id}", require(h.removeRW))
	mux.HandleFunc("DELETE /api/wilayah/rt/{id}", require(h.removeRT))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	rws, err := h.repo.ListRW(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	rts, err := h.repo.ListRT(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	dukuh, err := h.repo.Dukuh(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rw": rws, "rt": rts, "dukuh": dukuh})
}

func (h *Handler) officials(w http.ResponseWriter, r *http.Request) {
	wil, rt, dukuh, err := h.repo.Officials(r.Context(), r.URL.Query().Get("rt"), r.URL.Query().Get("rw"))
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		writeErr(w, status, "wilayah tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ketua_rt": rt.Ketua,
		"ketua_rw": wil.Ketua,
		"dukuh":    dukuh,
		"rw_kode":  wil.Kode,
		"rt_kode":  rt.Kode,
	})
}

func (h *Handler) saveRW(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    int64  `json:"id"`
		Kode  string `json:"kode"`
		Ketua string `json:"ketua"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "data tidak valid")
		return
	}
	if err := h.repo.SaveRW(r.Context(), in.ID, in.Kode, in.Ketua); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrKode) {
			status = http.StatusUnprocessableEntity
		}
		writeErr(w, status, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) saveRT(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    int64  `json:"id"`
		Kode  string `json:"kode"`
		RWID  int64  `json:"rw_id"`
		Ketua string `json:"ketua"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "data tidak valid")
		return
	}
	if err := h.repo.SaveRT(r.Context(), in.ID, in.Kode, in.RWID, in.Ketua); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrKode) {
			status = http.StatusUnprocessableEntity
		}
		writeErr(w, status, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) removeRW(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := h.repo.DeleteRW(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) removeRT(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := h.repo.DeleteRT(r.Context(), id); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) saveDukuh(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Dukuh string `json:"dukuh"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "data tidak valid")
		return
	}
	if err := h.repo.SaveDukuh(r.Context(), in.Dukuh); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
