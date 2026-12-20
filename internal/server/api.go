package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/ktsu2i/fury/internal/service"
)

type HealthResponse struct {
	App      string `json:"app"`
	Version  string `json:"version"`
	Revision string `json:"revision"`
}

// Lists leave out the body and notes, which can grow without bound; the
// detail pane fetches them one task at a time.
type taskSummary struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Repo      string   `json:"repo"`
	Status    string   `json:"status"`
	Priority  string   `json:"priority"`
	Labels    []string `json:"labels"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
	Revision  string   `json:"revision"`
}

func summarize(t service.Task) taskSummary {
	return taskSummary{t.ID, t.Title, t.Repository, t.Status, t.Priority, t.Labels, t.CreatedAt, t.UpdatedAt, t.Revision}
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func post[T any](s *Server, route string, action func(*http.Request, T) (any, error)) {
	s.mux.HandleFunc("POST /api/"+route, func(w http.ResponseWriter, r *http.Request) {
		if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
			writeError(w, http.StatusUnsupportedMediaType, errors.New("expected JSON"))
			return
		}
		var input T
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20))
		d.DisallowUnknownFields()
		if err := d.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		v, err := action(r, input)
		s.changed()
		if err != nil {
			writeError(w, status(err), err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
}

func status(err error) int {
	switch {
	case errors.Is(err, service.ErrInvalid):
		return http.StatusUnprocessableEntity
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, service.ErrConflict):
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}

func (s *Server) apiRoutes() {
	s.mux.HandleFunc("GET /api/events", s.handleEvents)
	s.mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, _ *http.Request) {
		cfg, err := s.svc.Config()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		repos := []string{}
		for _, r := range cfg.Repos {
			repos = append(repos, r.FullName())
		}
		writeJSON(w, http.StatusOK, map[string]any{"repos": repos, "labels": cfg.Labels, "views": cfg.Views, "priorities": cfg.Priorities})
	})
	s.mux.HandleFunc("GET /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		v := r.URL.Query()
		items, warnings, err := s.svc.List(service.Filter{Query: v.Get("q"), Repo: v.Get("repo")})
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		summaries := make([]taskSummary, len(items))
		for i, t := range items {
			summaries[i] = summarize(t)
		}
		writeJSON(w, http.StatusOK, map[string]any{"tasks": summaries, "warnings": warnings})
	})
	s.mux.HandleFunc("GET /api/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		items, _, err := s.svc.List(service.Filter{Query: "id:" + id})
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		// The query also matches spellings of the ID other than the one fury writes.
		for _, t := range items {
			if t.ID == id {
				writeJSON(w, http.StatusOK, t)
				return
			}
		}
		writeError(w, http.StatusNotFound, errors.New(id+" not found"))
	})
	s.mux.HandleFunc("GET /api/counts", func(w http.ResponseWriter, _ *http.Request) {
		items, _, err := s.svc.List(service.Filter{Query: "is:open,closed"})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		counts := map[string]map[string]int{}
		for _, t := range items {
			if counts[t.Repository] == nil {
				counts[t.Repository] = map[string]int{}
			}
			counts[t.Repository][t.Status]++
		}
		writeJSON(w, http.StatusOK, counts)
	})
	s.mux.HandleFunc("GET /api/prs", func(w http.ResponseWriter, r *http.Request) {
		repos, err := s.svc.PRRepos(r.URL.Query().Get("repo"))
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		rows, err := s.prs.List(r.Context(), repos)
		if err != nil {
			writeError(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, rows)
	})
	post(s, "create", func(_ *http.Request, in service.CreateTaskInput) (any, error) { return s.svc.Create(in) })
	post(s, "edit", func(_ *http.Request, in service.Edit) (any, error) { return s.svc.Edit(in) })
	// Clients refetch PRs on the change event that every post sends.
	post(s, "refresh", func(_ *http.Request, _ struct{}) (any, error) {
		s.prs.Forget()
		return struct{}{}, nil
	})
}
