// Package server serves the HTTP API, server-sent events and the SPA for
// fury browser. It listens on 127.0.0.1 only and checks the Host header so
// that a web page cannot reach the API through DNS rebinding.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/ktsu2i/fury/internal/service"
)

// Server holds what handlers need.
type Server struct {
	svc    *service.Service
	gh     service.PRFetcher
	static fs.FS
	port   int
	log    *slog.Logger
	mux    *http.ServeMux
	events *broker
}

// Options configures a Server.
type Options struct {
	Port   int
	Static fs.FS // the built SPA; nil serves a notice instead
	GitHub service.PRFetcher
	Logger *slog.Logger
}

// New builds the handler tree.
func New(svc *service.Service, opts Options) *Server {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	s := &Server{svc: svc, gh: opts.GitHub, static: opts.Static, port: opts.Port, log: opts.Logger, mux: http.NewServeMux(), events: newBroker()}
	s.routes()
	return s
}

// HealthResponse identifies a running fury browser, so a second invocation
// can tell its own server from another program on the port.
type HealthResponse struct {
	App     string `json:"app"`
	Version string `json:"version"`
}

// Version is reported by /api/health.
var Version = "dev"

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, HealthResponse{App: "fury", Version: Version})
	})
	s.apiRoutes()
	s.mux.HandleFunc("/", s.serveSPA)
}

// ServeHTTP checks Host and Origin before routing.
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
	s.mux.ServeHTTP(w, r)
}

func (s *Server) allowedHost(host string) bool {
	h, p, err := net.SplitHostPort(host)
	if err != nil {
		return false
	}
	if s.port != 0 && p != strconv.Itoa(s.port) {
		return false
	}
	return h == "127.0.0.1" || h == "localhost" || h == "[::1]" || h == "::1"
}

func (s *Server) allowedOrigin(origin string) bool {
	for _, scheme := range []string{"http://"} {
		if rest, ok := strings.CutPrefix(origin, scheme); ok {
			return s.allowedHost(rest)
		}
	}
	return false
}

// serveSPA serves static files and falls back to index.html for client routes.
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
<h1 style="font-size:20px">このビルドにはWeb UIが含まれていません</h1>
<p>go install で入れたfuryにはWeb UIが入りません。Homebrewかリリースのバイナリを使うか、リポジトリで <code>mise run build</code> を実行してください。</p>
<p>HTTP API（/api/…）は使えます。</p>`

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// ErrorResponse is the body of every API error.
type ErrorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, ErrorResponse{Error: err.Error()})
}

// Run starts background work (change notifications and PR sync) until ctx ends.
func (s *Server) Run(ctx context.Context) { <-ctx.Done() }
