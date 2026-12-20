package cli_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ktsu2i/fury/internal/cli"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/version"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func stubBrowser(t *testing.T, err error) chan string {
	t.Helper()
	opened := make(chan string, 4)
	orig := *cli.OpenBrowser
	*cli.OpenBrowser = func(_ context.Context, u string) error { opened <- u; return err }
	t.Cleanup(func() { *cli.OpenBrowser = orig })
	return opened
}

func stubUI(t *testing.T, static fs.FS, ok bool) {
	orig := *cli.WebUI
	*cli.WebUI = func() (fs.FS, bool) { return static, ok }
	t.Cleanup(func() { *cli.WebUI = orig })
}

func runBrowser(e *testEnv, dir string, args ...string) (out *lockedBuffer, stop func() error) {
	out = &lockedBuffer{}
	cmd := cli.NewRootCmd(out, out)
	if dir == e.repo {
		args = append(args, "--repo", "ktsu2i/blog")
	}
	cmd.SetArgs(append([]string{"browser"}, args...))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- cmd.ExecuteContext(ctx) }()
	return out, func() error { cancel(); return <-done }
}

func freePort(t *testing.T) (net.Listener, int) {
	t.Helper()
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	return ln, ln.Addr().(*net.TCPAddr).Port
}

func TestBrowserServes(t *testing.T) {
	e := newTestEnv(t)

	opened := stubBrowser(t, errors.New("no display"))
	stubUI(t, fstest.MapFS{"index.html": {Data: []byte("app")}}, true)

	ln, port := freePort(t)
	_ = ln.Close() // free it for the command
	out, stop := runBrowser(e, e.repo, "--port", strconv.Itoa(port))
	u := <-opened
	assert.Equal(t, fmt.Sprintf("http://localhost:%d/?q=repo%%3Aktsu2i%%2Fblog", port), u, "opened")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/", port), http.NoBody)
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	b, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	assert.Equal(t, "app", string(b), "served %q", b)
	// An open event stream must not hold shutdown until its timeout.
	req, err = http.NewRequestWithContext(t.Context(), http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/api/events", port), http.NoBody)
	require.NoError(t, err)
	res, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	start := time.Now()
	require.NoError(t, stop())
	assert.Less(t, time.Since(start), time.Second, "shutdown time")
	assert.Contains(t, out.String(), "Could not open the browser: no display", "output")
	for _, want := range []string{"fury " + version.Version, "scope  ktsu2i/blog", "tasks  0 open", "Open the URL above", "Stopped after"} {
		assert.Contains(t, out.String(), want, "output")
	}
}

func TestBrowserWithoutUI(t *testing.T) {
	e := newTestEnv(t)
	stubUI(t, nil, false)
	opened := stubBrowser(t, nil)
	ln, port := freePort(t)
	_ = ln.Close()
	out, stop := runBrowser(e, t.TempDir(), "--port", strconv.Itoa(port))
	u := <-opened
	assert.True(t, strings.HasSuffix(u, "/"), "opened %q", u)
	require.NoError(t, stop())
	assert.Contains(t, out.String(), "serving the API only", "output")
	assert.Contains(t, out.String(), "scope  all repositories (0)", "output")
	assert.Contains(t, out.String(), "Opened in your browser", "output")
}

func TestBrowserPortTaken(t *testing.T) {
	e := newTestEnv(t)
	fury := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"app":"fury"}`)
	}))
	defer fury.Close()
	furyPort := fury.Listener.Addr().(*net.TCPAddr).Port
	other := httptest.NewServer(http.NotFoundHandler())
	defer other.Close()
	otherPort := other.Listener.Addr().(*net.TCPAddr).Port

	opened := stubBrowser(t, nil)
	out, err := e.runIn(t.TempDir(), "", "browser", "--port", strconv.Itoa(furyPort))
	require.NoError(t, err, "fury on the port: %v %s", err, out)
	assert.Contains(t, out, "already running", "fury on the port: %v", err)
	u := <-opened
	assert.Contains(t, u, strconv.Itoa(furyPort), "opened")
	_, err = e.runIn(t.TempDir(), "", "browser", "--no-open", "--port", strconv.Itoa(furyPort))
	assert.NoError(t, err, "fury on the port, --no-open")
	_, err = e.runIn(t.TempDir(), "", "browser", "--port", strconv.Itoa(otherPort))
	require.Error(t, err, "another program on the port")
	assert.Contains(t, err.Error(), "another program", "another program on the port: %v", err)
	assert.False(t, cli.IsFury(t.Context(), "http://127.0.0.1:1"), "nothing listens on port 1")
	assert.False(t, cli.IsFury(t.Context(), "http://bad\x7f"), "a malformed URL is not fury")
}

type failingListener struct{ net.Listener }

func (failingListener) Accept() (net.Conn, error) { return nil, errors.New("accept failed") }

func TestBrowserServeError(t *testing.T) {
	e := newTestEnv(t)
	var addr string
	*cli.Listen = func(network, a string) (net.Listener, error) {
		addr = a
		var lc net.ListenConfig
		ln, err := lc.Listen(t.Context(), network, "127.0.0.1:0")
		return failingListener{ln}, err
	}
	t.Cleanup(func() { *cli.Listen = net.Listen })
	_, err := e.runIn(t.TempDir(), "", "browser", "--no-open")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "accept failed", "got %v", err)
	assert.Equal(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(cli.DefaultPort)), addr, "listen address")
}

func TestBrowserRepositoryError(t *testing.T) {
	e := newTestEnv(t)
	t.Setenv("FURY_DIR", t.TempDir())
	_, err := e.runIn(t.TempDir(), "", "browser", "--no-open", "--port", "0")
	assert.Error(t, err, "an invalid directory should fail")
}

func TestBrowserLaunchers(t *testing.T) {
	for goos, want := range map[string]string{"darwin": "open", "windows": "rundll32", "linux": "xdg-open"} {
		got := cli.BrowserCmd(t.Context(), goos, "http://x").Args[0]
		assert.Equal(t, want, got, "%s", goos)
	}
	t.Setenv("PATH", t.TempDir())
	launch := *cli.OpenBrowser
	err := launch(t.Context(), "http://x")
	assert.Error(t, err, "no launcher on PATH should fail")
	static, _ := (*cli.WebUI)()
	assert.NotNil(t, static, "webUI returned no file system")
}

type testEnv struct{ repo string }

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("FURY_DIR", dir)
	require.NoError(t, exec.CommandContext(t.Context(), "git", "init", "-q").Run())
	return &testEnv{dir}
}

func (*testEnv) runIn(_, input string, args ...string) (string, error) {
	var out bytes.Buffer
	cmd := cli.WithInput(&out, strings.NewReader(input))
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestBannerWithBrokenConfig(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, exec.CommandContext(t.Context(), "git", "init", "-q", dir).Run())
	svc, err := service.Open(dir)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fury.yaml"), []byte("repos: [\n"), 0600))
	banner := cli.Banner(svc)
	assert.Contains(t, banner, "scope  all repositories\n")
}
