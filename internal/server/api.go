package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/ktsu2i/fury/internal/service"
)

type HealthResponse struct {
	App     string `json:"app"`
	Version string `json:"version"`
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
			writeError(w, http.StatusConflict, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	})
}

func (s *Server) apiRoutes() {
	s.mux.HandleFunc("GET /api/events", s.handleEvents)
	s.mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, _ *http.Request) {
		cfg := s.svc.Config
		repos := []string{}
		for _, r := range cfg.Repos {
			repos = append(repos, r.FullName())
		}
		writeJSON(w, http.StatusOK, map[string]any{"repos": repos, "labels": cfg.Labels, "views": cfg.Views, "priorities": cfg.Priorities})
	})
	s.mux.HandleFunc("GET /api/tasks", func(w http.ResponseWriter, r *http.Request) {
		v := r.URL.Query()
		items, err := s.svc.List(service.Filter{Query: v.Get("q"), Repo: v.Get("repo")})
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
	})
	// Open PRs assigned to the user in fury.yaml's repositories, plus repo if it names another.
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
	post(s, "edit", func(_ *http.Request, in service.Edit) (any, error) {
		if slices.Contains(in.IDs, "") {
			return nil, errors.New("missing task ID")
		}
		return s.svc.Edit(in)
	})
	post(s, "undo", func(_ *http.Request, _ struct{}) (any, error) { return s.svc.Undo() })
	// Clients refetch PRs on the change event that every post sends.
	post(s, "refresh", func(_ *http.Request, _ struct{}) (any, error) {
		s.prs.Forget()
		return struct{}{}, nil
	})
}
