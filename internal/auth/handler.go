package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"padukuhan-kudu-web/internal/api"
	"padukuhan-kudu-web/internal/user"
)

type Handler struct {
	mgr  *Manager
	repo *user.Repo
}

func NewHandler(mgr *Manager, repo *user.Repo) *Handler {
	return &Handler{mgr: mgr, repo: repo}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.HandleFunc("POST /api/auth/logout", h.logout)
	mux.HandleFunc("GET /api/auth/me", h.me)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.Error(w, http.StatusBadRequest, api.MsgBadBody)
		return
	}

	u, err := h.repo.Authenticate(r.Context(), in.Email, in.Password)
	if err != nil {
		if errors.Is(err, user.ErrWrongPassword) {
			api.Error(w, http.StatusUnauthorized, user.ErrWrongPassword.Error())
			return
		}
		api.Error(w, http.StatusInternalServerError, api.MsgServerError)
		return
	}

	if err := h.mgr.Set(w, Session{UserID: u.ID, Email: u.Email, Role: u.Role}); err != nil {
		api.Error(w, http.StatusInternalServerError, "Sesi login tidak dapat dibuat. Coba lagi.")
		return
	}
	api.OK(w, u)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	h.mgr.Clear(w)
	api.NoContent(w)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	s, ok := h.mgr.Read(r)
	if !ok {
		api.Error(w, http.StatusUnauthorized, api.MsgUnauthorized)
		return
	}
	api.OK(w, map[string]any{
		"id":    s.UserID,
		"email": s.Email,
		"role":  s.Role,
	})
}
