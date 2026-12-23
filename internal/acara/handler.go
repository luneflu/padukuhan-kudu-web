package acara

import (
	"encoding/json"
	"net/http"
	"strconv"

	"padukuhan-kudu-web/internal/api"
)

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler { return &Handler{repo: repo} }

// List is public: only published rows, filtered by ?from=&to= (YYYY-MM-DD).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	items, err := h.repo.ListRange(r.Context(), from, to, true)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, map[string]any{"data": items})
}

// ListAll is the admin view: published and drafts, same date range.
func (h *Handler) ListAll(w http.ResponseWriter, r *http.Request) {
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	items, err := h.repo.ListRange(r.Context(), from, to, false)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, map[string]any{"data": items})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	a, err := h.repo.Get(r.Context(), id)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, a)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	in, ok := decode(w, r)
	if !ok {
		return
	}
	a, err := h.repo.Create(r.Context(), in)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.Created(w, a)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	in, ok := decode(w, r)
	if !ok {
		return
	}
	a, err := h.repo.Update(r.Context(), id, in)
	if err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, a)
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

// Publish toggles visibility, so the table can flip it without a full PUT.
func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		api.FailProblem(w, api.BadID())
		return
	}
	var body struct {
		Published bool `json:"published"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		api.FailProblem(w, api.BadBody())
		return
	}
	if err := h.repo.SetPublished(r.Context(), id, body.Published); err != nil {
		api.Fail(w, 0, err)
		return
	}
	api.OK(w, map[string]any{"published": body.Published})
}

func decode(w http.ResponseWriter, r *http.Request) (Input, bool) {
	var in Input
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10)).Decode(&in); err != nil {
		api.FailProblem(w, api.BadBody())
		return Input{}, false
	}
	return in, true
}
