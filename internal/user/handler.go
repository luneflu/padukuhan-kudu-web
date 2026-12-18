package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"padukuhan-kudu-web/internal/api"
)

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler { return &Handler{repo: repo} }

// Register mounts the /api/users routes.
func (h *Handler) Register(mux *http.ServeMux, require func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /api/users", require(h.list))
	mux.HandleFunc("POST /api/users", require(h.create))
	mux.HandleFunc("GET /api/users/{id}", require(h.get))
	mux.HandleFunc("PUT /api/users/{id}", require(h.update))
	mux.HandleFunc("DELETE /api/users/{id}", require(h.remove))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.List(r.Context())
	if err != nil {
		api.Error(w, http.StatusInternalServerError, api.MsgServerError)
		return
	}
	api.OK(w, map[string]any{"data": users})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.Error(w, http.StatusBadRequest, api.MsgBadID)
		return
	}
	u, err := h.repo.Get(r.Context(), id)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, ErrNotFound) {
			status = http.StatusNotFound
		}
		api.Fail(w, status, err)
		return
	}
	api.OK(w, u)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.Error(w, http.StatusBadRequest, api.MsgBadBody)
		return
	}
	u, err := h.repo.Create(r.Context(), in)
	if err != nil {
		api.Fail(w, statusFor(err), err)
		return
	}
	api.Created(w, u)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.Error(w, http.StatusBadRequest, api.MsgBadID)
		return
	}
	var in Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.Error(w, http.StatusBadRequest, api.MsgBadBody)
		return
	}
	u, err := h.repo.Update(r.Context(), id, in)
	if err != nil {
		api.Fail(w, statusFor(err), err)
		return
	}
	api.OK(w, u)
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.Error(w, http.StatusBadRequest, api.MsgBadID)
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		api.Fail(w, statusFor(err), err)
		return
	}
	api.NoContent(w)
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrEmailTaken):
		return http.StatusConflict
	case errors.Is(err, ErrEmptyName),
		errors.Is(err, ErrEmptyPassword),
		errors.Is(err, ErrInvalidEmail):
		return http.StatusBadRequest
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "unique") || strings.Contains(msg, "constraint") {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}
