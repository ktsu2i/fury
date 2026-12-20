package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/version"
)

type Server struct {
	svc    *service.Service
	prs    *service.PRSource
	static fs.FS
	port   int
	log    *slog.Logger
	mux    *http.ServeMux
	events *broker
}

type Options struct {
	Port   int
	Static fs.FS // the built SPA; nil serves a notice instead
	GitHub service.PRFetcher
	Logger *slog.Logger
}

func New(svc *service.Service, opts Options) *Server {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	s := &Server{svc: svc, prs: service.NewPRSource(opts.GitHub, keepPRs), static: opts.Static, port: opts.Port, log: opts.Logger,
		mux: http.NewServeMux(), events: newBroker()}

	s.routes()
	return s
}

const keepPRs = time.Minute

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, HealthResponse{App: version.Name, Version: version.Version, Revision: version.Revision})
	})
	s.apiRoutes()
	s.mux.HandleFunc("/", s.serveSPA)
}

// Checking Host keeps a web page from reaching the API through DNS rebinding.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.allowedHost(r.Host) {
		http.Error(w, "forbidden host", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		if o := r.Header.Get("Origin"); o != "" && !s.allowedOrigin(o) {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
	s.mux.ServeHTTP(w, r)
}

// A pull request body is a stranger's Markdown: an image on any other host
// would tell its owner when the page was viewed. data: serves the stylesheet's
// inline icons; github.com redirects attachments to githubusercontent.com.
const contentSecurityPolicy = "img-src 'self' data: https://github.com https://*.githubusercontent.com"

func (s *Server) allowedHost(host string) bool {
	h, p, err := net.SplitHostPort(host)
	if err != nil {
		return false
	}
	if s.port != 0 && p != strconv.Itoa(s.port) {
		return false
	}
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func (s *Server) allowedOrigin(origin string) bool {
	rest, ok := strings.CutPrefix(origin, "http://")
	return ok && s.allowedHost(rest)
}

func (s *Server) serveSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeError(w, http.StatusNotFound, errors.New("not found"))
		return
	}
	if s.static == nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(noUIPage))
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name != "" {
		if st, err := fs.Stat(s.static, name); err == nil && !st.IsDir() {
			if strings.HasPrefix(name, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			http.ServeFileFS(w, r, s.static, name)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFileFS(w, r, s.static, "index.html")
}

const noUIPage = `<!doctype html><meta charset="utf-8"><title>fury</title>
<body style="font:15px/1.6 system-ui;background:#0f1011;color:#e6e6e8;padding:40px">
<h1 style="font-size:20px">This build has no Web UI</h1>
<p>fury installed with go install does not include the Web UI. Install it with Homebrew or a release binary, or run <code>mise run build</code> in the repository.</p>
<p>The HTTP API (/api/…) works.</p>`

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, ErrorResponse{Error: err.Error()})
}
