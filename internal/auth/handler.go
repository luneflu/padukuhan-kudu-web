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

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}

	u, err := h.repo.Authenticate(r.Context(), in.Email, in.Password)
	if err != nil {
		if errors.Is(err, user.ErrWrongPassword) {
			api.Fail(w, 0, user.ErrWrongPassword)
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

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.mgr.Clear(w)
	api.NoContent(w)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	s, ok := h.mgr.Read(r)
	if !ok {
		api.Fail(w, 0, api.Problem{Status: http.StatusUnauthorized, Code: api.CodeUnauthorized, Message: api.MsgUnauthorized})
		return
	}
	api.OK(w, map[string]any{
		"id":    s.UserID,
		"email": s.Email,
		"role":  s.Role,
	})
}
