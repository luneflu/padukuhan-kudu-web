package user

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"padukuhan-kudu-web/internal/api"
)

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler { return &Handler{repo: repo} }

// statusOf keeps driver-level constraint errors out of the 500 bucket.
func statusOf(err error) int {
	if api.AsProblem(err).Code != api.CodeServer {
		return 0
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "unique") || strings.Contains(msg, "constraint") {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.List(r.Context())
	if err != nil {
		api.Error(w, http.StatusInternalServerError, api.MsgServerError)
		return
	}
	api.OK(w, map[string]any{"data": users})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	u, err := h.repo.Get(r.Context(), id)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, u)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}
	u, err := h.repo.Create(r.Context(), in)
	if err != nil {
		api.Fail(w, statusOf(err), err)
		return
	}
	api.Created(w, u)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	var in Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}
	u, err := h.repo.Update(r.Context(), id, in)
	if err != nil {
		api.Fail(w, statusOf(err), err)
		return
	}
	api.OK(w, u)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		api.Fail(w, statusOf(err), err)
		return
	}
	api.NoContent(w)
}
