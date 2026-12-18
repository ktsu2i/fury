package server

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/store"
)

func TestSSEOnExternalWrite(t *testing.T) {
	s, svc := newTestServer(t, nil)
	seed(t, svc)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.watch(ctx)

	srv := httptest.NewServer(s)
	defer srv.Close()
	s.port = 0 // the test server picks its own port
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events", nil)
	req.Host = strings.Replace(srv.Listener.Addr().String(), "127.0.0.1", "localhost", 1)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}
	lines := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()
	waitFor := func(want string) {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for {
			select {
			case l := <-lines:
				if l == want {
					return
				}
			case <-deadline:
				t.Fatalf("no %q", want)
			}
		}
	}
	waitFor("event: hello")
	time.Sleep(2 * watchInterval)

	// A write through a separate connection, as the CLI would make.
	other, err := store.Open(ctx, dbPath(t, svc))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := other.Exec(`UPDATE tasks SET title = 'changed' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	waitFor("event: change")
}

func dbPath(t *testing.T, svc *service.Service) string {
	t.Helper()
	var seq int
	var name, file string
	if err := svc.DB().QueryRow("PRAGMA database_list").Scan(&seq, &name, &file); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestSyncDue(t *testing.T) {
	s, svc := newTestServer(t, nil)
	seed(t, svc)
	gh := &countingGH{}
	s.gh = gh
	s.syncDue(context.Background())
	s.syncDue(context.Background())
	if gh.n != 1 {
		t.Errorf("second check within the interval should not sync: %d", gh.n)
	}
	s.sync.interval = time.Nanosecond
	s.syncDue(context.Background())
	if gh.n != 2 {
		t.Errorf("due repository should sync: %d", gh.n)
	}
}

type countingGH struct{ n int }

func (c *countingGH) FetchPRs(context.Context, string, string, github.FetchOptions) ([]github.PR, string, error) {
	c.n++
	return nil, "me", nil
}
