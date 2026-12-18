package cli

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
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// lockedBuffer is an output buffer the server goroutines may write to.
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

// stubBrowser records opened URLs and answers with err.
func stubBrowser(t *testing.T, err error) chan string {
	t.Helper()
	opened := make(chan string, 4)
	orig := openBrowser
	openBrowser = func(u string) error { opened <- u; return err }
	t.Cleanup(func() { openBrowser = orig })
	return opened
}

func stubUI(t *testing.T, static fs.FS, ok bool) {
	orig := webUI
	webUI = func() (fs.FS, bool) { return static, ok }
	t.Cleanup(func() { webUI = orig })
}

// runBrowser runs fury browser with args in dir until stop is called.
func runBrowser(e *testEnv, dir string, args ...string) (out *lockedBuffer, stop func() error) {
	out = &lockedBuffer{}
	a := newApp(out, out)
	a.dir, a.gh, a.stdin = dir, e.gh, strings.NewReader("")
	cmd := newRootCmd(a)
	cmd.SetArgs(append([]string{"browser"}, args...))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- cmd.ExecuteContext(ctx) }()
	return out, func() error { cancel(); return <-done }
}

func freePort(t *testing.T) (net.Listener, int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln, ln.Addr().(*net.TCPAddr).Port
}

func TestBrowserServes(t *testing.T) {
	e := newTestEnv(t)
	e.mustRun("init")
	opened := stubBrowser(t, errors.New("no display"))
	stubUI(t, fstest.MapFS{"index.html": {Data: []byte("app")}}, true)

	ln, port := freePort(t)
	_ = ln.Close() // free it for the command
	out, stop := runBrowser(e, e.repo, "--port", fmt.Sprint(port))
	u := <-opened
	if !strings.Contains(u, "/?repo=ktsu2i%2Fblog") {
		t.Errorf("opened %q", u)
	}
	res, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/", port))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if string(b) != "app" {
		t.Errorf("served %q", b)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Could not open the browser: no display") {
		t.Errorf("output: %s", out.String())
	}
}

func TestBrowserWithoutUI(t *testing.T) {
	e := newTestEnv(t)
	stubUI(t, nil, false)
	opened := stubBrowser(t, nil)
	ln, port := freePort(t)
	_ = ln.Close()
	out, stop := runBrowser(e, t.TempDir(), "--port", fmt.Sprint(port))
	if u := <-opened; !strings.HasSuffix(u, "/") {
		t.Errorf("opened %q", u)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "serving the API only") {
		t.Errorf("output: %s", out.String())
	}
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
	out, err := e.runIn(t.TempDir(), "", "browser", "--port", fmt.Sprint(furyPort))
	if err != nil || !strings.Contains(out, "already running") {
		t.Errorf("fury on the port: %v %s", err, out)
	}
	if u := <-opened; !strings.Contains(u, fmt.Sprint(furyPort)) {
		t.Errorf("opened %q", u)
	}
	if _, err := e.runIn(t.TempDir(), "", "browser", "--no-open", "--port", fmt.Sprint(furyPort)); err != nil {
		t.Errorf("fury on the port, --no-open: %v", err)
	}
	if _, err := e.runIn(t.TempDir(), "", "browser", "--port", fmt.Sprint(otherPort)); err == nil || !strings.Contains(err.Error(), "another program") {
		t.Errorf("another program on the port: %v", err)
	}
	if isFury("http://127.0.0.1:1") {
		t.Error("nothing listens on port 1")
	}
}

// failingListener fails Accept, so Serve returns at once.
type failingListener struct{ net.Listener }

func (failingListener) Accept() (net.Conn, error) { return nil, errors.New("accept failed") }

func TestBrowserServeError(t *testing.T) {
	e := newTestEnv(t)
	listen = func(network, addr string) (net.Listener, error) {
		ln, err := net.Listen(network, "127.0.0.1:0")
		return failingListener{ln}, err
	}
	t.Cleanup(func() { listen = net.Listen })
	_, err := e.runIn(t.TempDir(), "", "browser", "--no-open")
	if err == nil || !strings.Contains(err.Error(), "accept failed") {
		t.Errorf("got %v", err)
	}
}

func TestBrowserDatabaseError(t *testing.T) {
	e := newTestEnv(t)
	for k, v := range brokenDB(t) {
		t.Setenv(k, v)
	}
	if _, err := e.runIn(t.TempDir(), "", "browser", "--no-open", "--port", "0"); err == nil {
		t.Error("a broken database should fail")
	}
}

func TestBrowserLaunchers(t *testing.T) {
	for goos, want := range map[string]string{"darwin": "open", "windows": "rundll32", "linux": "xdg-open"} {
		if got := browserCmd(goos, "http://x").Args[0]; got != want {
			t.Errorf("%s: %s", goos, got)
		}
	}
	// The real launcher, with no browser on PATH.
	t.Setenv("PATH", t.TempDir())
	launch := openBrowser
	if err := launch("http://x"); err == nil {
		t.Error("no launcher on PATH should fail")
	}
	if static, _ := webUI(); static == nil {
		t.Error("webUI returned no file system")
	}
}
