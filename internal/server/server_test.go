package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T, static fstest.MapFS) (*Server, *service.Service) {
	t.Helper()
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "fury.db"))
	require.NoError(t, err)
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
		got := do(t, s, "GET", "/api/health", host, nil, nil).Code
		assert.Equal(t, want, got, "%s: %d", host, got)
	}
	rec := do(t, s, "POST", "/api/anything", "127.0.0.1:4747", nil, map[string]string{"Origin": "http://evil.example"})
	assert.Equal(t, 403, rec.Code, "cross-origin POST")
}

func TestSPA(t *testing.T) {
	s, _ := newTestServer(t, fstest.MapFS{
		"index.html":      {Data: []byte("<html>app</html>")},
		"assets/app-1.js": {Data: []byte("js")},
	})
	rec := do(t, s, "GET", "/inbox?repo=x", "127.0.0.1:4747", nil, nil)
	assert.Contains(t, rec.Body.String(), "app", "fallback: %d %s", rec.Code, rec.Body)
	rec = do(t, s, "GET", "/assets/app-1.js", "127.0.0.1:4747", nil, nil)
	require.Equal(t, "js", rec.Body.String(), "asset: %s %v", rec.Body, rec.Header())
	assert.Contains(t, rec.Header().Get("Cache-Control"), "immutable", "asset: %s %v", rec.Body, rec.Header())
	rec = do(t, s, "GET", "/api/nope", "127.0.0.1:4747", nil, nil)
	assert.Equal(t, 404, rec.Code, "unknown api")
	s2, _ := newTestServer(t, nil)
	rec = do(t, s2, "GET", "/", "127.0.0.1:4747", nil, nil)
	assert.Contains(t, rec.Body.String(), "has no Web UI", "no ui: %s", rec.Body)
}

func TestOrigin(t *testing.T) {
	s := New(nil, Options{Port: 4747})
	require.False(t, s.allowedOrigin("https://127.0.0.1:4747"), "only http origins on an allowed host pass")
	assert.True(t, s.allowedOrigin("http://127.0.0.1:4747"), "only http origins on an allowed host pass")
}
