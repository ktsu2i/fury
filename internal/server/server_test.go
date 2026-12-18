package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
)

func newTestServer(t *testing.T, static fstest.MapFS) (*Server, *service.Service) {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "fury.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	svc := service.New(db)
	opts := Options{Port: 4747}
	if static != nil {
		opts.Static = static
	}
	return New(svc, opts), svc
}

func do(t *testing.T, h http.Handler, method, target, host string, body io.Reader, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, body)
	req.Host = host
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHostCheck(t *testing.T) {
	s, _ := newTestServer(t, nil)
	for host, want := range map[string]int{
		"127.0.0.1:4747":    200,
		"localhost:4747":    200,
		"evil.example:4747": 403,
		"127.0.0.1:9999":    403,
		"127.0.0.1":         403,
	} {
		if got := do(t, s, "GET", "/api/health", host, nil, nil).Code; got != want {
			t.Errorf("%s: %d, want %d", host, got, want)
		}
	}
	rec := do(t, s, "POST", "/api/anything", "127.0.0.1:4747", nil, map[string]string{"Origin": "http://evil.example"})
	if rec.Code != 403 {
		t.Errorf("cross-origin POST: %d", rec.Code)
	}
}

func TestSPA(t *testing.T) {
	s, _ := newTestServer(t, fstest.MapFS{
		"index.html":      {Data: []byte("<html>app</html>")},
		"assets/app-1.js": {Data: []byte("js")},
	})
	if rec := do(t, s, "GET", "/inbox?repo=x", "127.0.0.1:4747", nil, nil); !strings.Contains(rec.Body.String(), "app") {
		t.Errorf("fallback: %d %s", rec.Code, rec.Body)
	}
	rec := do(t, s, "GET", "/assets/app-1.js", "127.0.0.1:4747", nil, nil)
	if rec.Body.String() != "js" || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("asset: %s %v", rec.Body, rec.Header())
	}
	if rec := do(t, s, "GET", "/api/nope", "127.0.0.1:4747", nil, nil); rec.Code != 404 {
		t.Errorf("unknown api: %d", rec.Code)
	}
	s2, _ := newTestServer(t, nil)
	if rec := do(t, s2, "GET", "/", "127.0.0.1:4747", nil, nil); !strings.Contains(rec.Body.String(), "has no Web UI") {
		t.Errorf("no ui: %s", rec.Body)
	}
}

func TestOrigin(t *testing.T) {
	s := New(nil, Options{Port: 4747})
	if s.allowedOrigin("https://127.0.0.1:4747") || !s.allowedOrigin("http://127.0.0.1:4747") {
		t.Error("only http origins on an allowed host pass")
	}
}
