package server_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/ktsu2i/fury/internal/server"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func do(t *testing.T, h http.Handler, method, target, host string, body io.Reader, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, target, body)
	req.Host = host
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHostCheck(t *testing.T) {
	s := server.New(nil, server.Options{Port: 4747})
	assert.Equal(t, http.StatusUnsupportedMediaType, do(t, s, "POST", "/api/create", "localhost:4747", http.NoBody, nil).Code)
	for host, want := range map[string]int{
		"127.0.0.1:4747":    200,
		"localhost:4747":    200,
		"[::1]:4747":        200,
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

func TestContentSecurityPolicy(t *testing.T) {
	s := server.New(nil, server.Options{Port: 4747})
	csp := do(t, s, "GET", "/", "127.0.0.1:4747", nil, nil).Header().Get("Content-Security-Policy")
	assert.Equal(t, "img-src 'self' data: https://github.com https://*.githubusercontent.com", csp)
}

func TestSPA(t *testing.T) {
	s := server.New(nil, server.Options{Port: 4747, Static: fstest.MapFS{
		"index.html":      {Data: []byte("<html>app</html>")},
		"assets/app-1.js": {Data: []byte("js")},
	}})
	rec := do(t, s, "GET", "/inbox?repo=x", "127.0.0.1:4747", nil, nil)
	assert.Contains(t, rec.Body.String(), "app", "fallback: %d %s", rec.Code, rec.Body)
	rec = do(t, s, "GET", "/assets/app-1.js", "127.0.0.1:4747", nil, nil)
	require.Equal(t, "js", rec.Body.String(), "asset: %s %v", rec.Body, rec.Header())
	assert.Contains(t, rec.Header().Get("Cache-Control"), "immutable", "asset: %s %v", rec.Body, rec.Header())
	rec = do(t, s, "GET", "/api/nope", "127.0.0.1:4747", nil, nil)
	assert.Equal(t, 404, rec.Code, "unknown api")
	s2 := server.New(nil, server.Options{Port: 4747})
	rec = do(t, s2, "GET", "/", "127.0.0.1:4747", nil, nil)
	assert.Contains(t, rec.Body.String(), "has no Web UI", "no ui: %s", rec.Body)
}
