package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/service"
)

// Request and response types of the JSON API. TypeScript types are generated
// from them (tygo) so the frontend and Go cannot drift apart.
type (
	// IDsRequest names tasks for a batch operation.
	IDsRequest struct {
		IDs []string `json:"ids"`
	}
	// DismissRequest dismisses tasks with an optional reason.
	DismissRequest struct {
		IDs  []string `json:"ids"`
		Note string   `json:"note"`
	}
	// SeenRequest marks tasks read or unread.
	SeenRequest struct {
		IDs  []string `json:"ids"`
		Seen bool     `json:"seen"`
	}
	// UpdateTaskRequest changes priority and labels from the Web UI.
	UpdateTaskRequest struct {
		Priority     *string   `json:"priority,omitempty"`
		Labels       *[]string `json:"labels,omitempty"`
		AddLabels    []string  `json:"add_labels,omitempty"`
		RemoveLabels []string  `json:"remove_labels,omitempty"`
	}
	// ChecklistRequest toggles one "- [ ]" item of the body.
	ChecklistRequest struct {
		Index   int  `json:"index"`
		Checked bool `json:"checked"`
	}
	// SyncRequest syncs one repository (owner/name) or all when empty.
	SyncRequest struct {
		Repo string `json:"repo"`
	}
	// Sidebar is everything the left pane shows.
	Sidebar struct {
		Repositories []RepoSummary `json:"repositories"`
		Inbox        int           `json:"inbox"`
		Unseen       int           `json:"unseen"`
		PRs          int           `json:"prs"`
		Views        []ViewCount   `json:"views"`
		LastSyncedAt string        `json:"last_synced_at"`
		Syncing      bool          `json:"syncing"`
		SyncError    string        `json:"sync_error,omitempty"`
		Address      string        `json:"address"`
	}
	// RepoSummary is a repository with its counts.
	RepoSummary struct {
		service.Repository `tstype:",extends"`
		Inbox              int `json:"inbox"`
		Unseen             int `json:"unseen"`
		Open               int `json:"open"`
		PRs                int `json:"prs"`
	}
	// ViewCount is a saved view from fury.yaml and its number of tasks.
	ViewCount struct {
		Name  string `json:"name"`
		Query string `json:"query"`
		Count int    `json:"count"`
	}
	// RepoConfig is the part of fury.yaml the Web UI uses.
	RepoConfig struct {
		Labels     []config.LabelGroup `json:"labels"`
		Priorities config.Priorities   `json:"priorities"`
		Views      []config.View       `json:"views"`
	}
)

// HealthResponse identifies a running fury browser, so a second invocation
// can tell its own server from another program on the port.
type HealthResponse struct {
	App     string `json:"app"`
	Version string `json:"version"`
}

// ErrorResponse is the body of every API error.
type ErrorResponse struct {
	Error string `json:"error"`
}

func (s *Server) apiRoutes() {
	m := s.mux
	m.HandleFunc("GET /api/sidebar", s.handleSidebar)
	m.HandleFunc("GET /api/config", s.handleConfig)
	m.HandleFunc("GET /api/tasks", s.handleListTasks)
	m.HandleFunc("GET /api/tasks/{id}", s.handleGetTask)
	m.HandleFunc("PATCH /api/tasks/{id}", s.handleUpdateTask)
	m.HandleFunc("POST /api/tasks/{id}/checklist", s.handleChecklist)
	m.HandleFunc("POST /api/tasks/approve", s.handleApprove)
	m.HandleFunc("POST /api/tasks/dismiss", s.handleDismiss)
	m.HandleFunc("POST /api/tasks/requeue", s.handleRequeue)
	m.HandleFunc("POST /api/tasks/seen", s.handleSeen)
	m.HandleFunc("POST /api/undo", s.handleUndo)
	m.HandleFunc("GET /api/prs", s.handleListPRs)
	m.HandleFunc("POST /api/prs/sync", s.handleSync)
	m.HandleFunc("GET /api/events", s.handleEvents)
}

func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.New("invalid JSON body: " + err.Error())
	}
	return nil
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, service.ErrNothingToUndo):
		return http.StatusConflict
	}
	return http.StatusBadRequest
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	code := statusFor(err)
	if code >= 500 {
		s.log.Error("api", "err", err)
	}
	writeError(w, code, err)
}

// repoParam resolves ?repo=owner/name; empty means all repositories.
func (s *Server) repoParam(r *http.Request) (*service.Repository, error) {
	ref := r.URL.Query().Get("repo")
	if ref == "" {
		return nil, nil
	}
	repo, err := s.svc.FindRepository(r.Context(), ref)
	if err != nil {
		return nil, err
	}
	return &repo, nil
}

func (s *Server) handleSidebar(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sel, err := s.repoParam(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	repos, err := s.svc.ListRepositories(ctx)
	if err != nil {
		s.fail(w, err)
		return
	}
	counts, err := s.svc.CountByRepository(ctx)
	if err != nil {
		s.fail(w, err)
		return
	}
	sb := Sidebar{Repositories: []RepoSummary{}, Views: []ViewCount{}, Address: r.Host}
	seenView := map[string]bool{}
	for _, repo := range repos {
		c := counts[repo.ID]
		sb.Repositories = append(sb.Repositories, RepoSummary{Repository: repo, Inbox: c.Inbox, Unseen: c.Unseen, Open: c.Open, PRs: c.PRs})
		if sel != nil && sel.ID != repo.ID {
			continue
		}
		sb.Inbox += c.Inbox
		sb.Unseen += c.Unseen
		sb.PRs += c.PRs
		if repo.PRSyncedAt > sb.LastSyncedAt {
			sb.LastSyncedAt = repo.PRSyncedAt
		}
		cfg, err := s.svc.RepoConfig(repo)
		if err != nil {
			continue // a broken fury.yaml must not break the sidebar
		}
		for _, v := range cfg.Views {
			if seenView[v.Name+"\x00"+v.Query] {
				continue
			}
			seenView[v.Name+"\x00"+v.Query] = true
			sb.Views = append(sb.Views, ViewCount{Name: v.Name, Query: v.Query})
		}
	}
	for i, v := range sb.Views {
		opts := service.ListOptions{Query: v.Query}
		if sel != nil {
			opts.RepositoryID = sel.ID
		}
		if ts, err := s.svc.ListTasks(ctx, opts); err == nil {
			sb.Views[i].Count = len(ts)
		}
	}
	sb.Syncing, sb.SyncError = s.syncState()
	writeJSON(w, http.StatusOK, sb)
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	sel, err := s.repoParam(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	cfg := config.Default()
	if sel != nil {
		if cfg, err = s.svc.RepoConfig(*sel); err != nil {
			s.fail(w, err)
			return
		}
	}
	labels := cfg.Labels
	if labels == nil {
		labels = []config.LabelGroup{}
	}
	views := cfg.Views
	if views == nil {
		views = []config.View{}
	}
	writeJSON(w, http.StatusOK, RepoConfig{Labels: labels, Priorities: cfg.Priorities, Views: views})
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	sel, err := s.repoParam(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	q := r.URL.Query()
	opts := service.ListOptions{Query: q.Get("q"), Sort: service.Sort(q.Get("sort"))}
	if sel != nil {
		opts.RepositoryID = sel.ID
	}
	if q.Get("closed") == "1" {
		opts.IncludeClosed = true
	}
	if n, err := strconv.Atoi(q.Get("limit")); err == nil {
		opts.Limit = n
	}
	ts, err := s.svc.ListTasks(r.Context(), opts)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ts)
}

func taskID(r *http.Request) (int64, error) { return domain.ParseTaskID(r.PathValue("id")) }

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	id, err := taskID(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	t, err := s.svc.GetTask(r.Context(), id)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := taskID(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	var req UpdateTaskRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, err)
		return
	}
	cur, err := s.svc.GetTask(ctx, id)
	if err != nil {
		s.fail(w, err)
		return
	}
	repo, err := s.svc.GetRepository(ctx, cur.RepositoryID)
	if err != nil {
		s.fail(w, err)
		return
	}
	cfg, err := s.svc.RepoConfig(repo)
	if err != nil {
		s.fail(w, err)
		return
	}
	t, err := s.svc.UpdateTask(ctx, id, cfg, service.UpdateTaskInput{
		Priority: req.Priority, Labels: req.Labels, AddLabels: req.AddLabels, RemoveLabels: req.RemoveLabels,
	}, s.actor)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.changed()
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleChecklist(w http.ResponseWriter, r *http.Request) {
	id, err := taskID(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	var req ChecklistRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, err)
		return
	}
	t, err := s.svc.ToggleChecklist(r.Context(), id, req.Index, req.Checked)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.changed()
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) batch(w http.ResponseWriter, r *http.Request, raw []string, fn func([]int64) ([]service.Task, error)) {
	ids, err := service.ParseIDs(raw)
	if err != nil {
		s.fail(w, err)
		return
	}
	ts, err := fn(ids)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.changed()
	writeJSON(w, http.StatusOK, ts)
}

func (s *Server) handleApprove(w http.ResponseWriter, r *http.Request) {
	var req IDsRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, err)
		return
	}
	s.batch(w, r, req.IDs, func(ids []int64) ([]service.Task, error) { return s.svc.Approve(r.Context(), ids, s.actor) })
}

func (s *Server) handleDismiss(w http.ResponseWriter, r *http.Request) {
	var req DismissRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, err)
		return
	}
	s.batch(w, r, req.IDs, func(ids []int64) ([]service.Task, error) {
		return s.svc.Dismiss(r.Context(), ids, req.Note, s.actor)
	})
}

func (s *Server) handleRequeue(w http.ResponseWriter, r *http.Request) {
	var req IDsRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, err)
		return
	}
	s.batch(w, r, req.IDs, func(ids []int64) ([]service.Task, error) { return s.svc.Requeue(r.Context(), ids, s.actor) })
}

func (s *Server) handleSeen(w http.ResponseWriter, r *http.Request) {
	var req SeenRequest
	if err := decode(r, &req); err != nil {
		s.fail(w, err)
		return
	}
	ids, err := service.ParseIDs(req.IDs)
	if err != nil {
		s.fail(w, err)
		return
	}
	if _, err := s.svc.MarkSeen(r.Context(), ids, req.Seen); err != nil {
		s.fail(w, err)
		return
	}
	s.changed()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleUndo(w http.ResponseWriter, r *http.Request) {
	res, err := s.svc.Undo(r.Context(), s.actor)
	if err != nil {
		s.fail(w, err)
		return
	}
	s.changed()
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListPRs(w http.ResponseWriter, r *http.Request) {
	sel, err := s.repoParam(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	opts := service.PRListOptions{}
	if sel != nil {
		opts.RepositoryID = sel.ID
	}
	for _, g := range r.URL.Query()["group"] {
		pg, err := service.ParsePRGroup(g)
		if err != nil {
			s.fail(w, err)
			return
		}
		opts.Groups = append(opts.Groups, pg)
	}
	prs, err := s.svc.ListPRs(r.Context(), opts)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, prs)
}

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	var req SyncRequest
	if r.ContentLength != 0 {
		if err := decode(r, &req); err != nil {
			s.fail(w, err)
			return
		}
	}
	res, err := s.SyncNow(r.Context(), req.Repo)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
