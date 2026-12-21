package service_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
)

type stubGitHub struct {
	mu    sync.Mutex
	calls int
	fail  bool
	none  bool
}

func (g *stubGitHub) FetchPRs(context.Context) ([]github.PR, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.calls++
	if g.fail {
		return nil, os.ErrPermission
	}
	if g.none {
		return nil, nil
	}
	return []github.PR{
		{Repo: "C/D", Number: 3, Title: "c/d queued", Body: "Ships c/d", UpdatedAt: time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC), InMergeQueue: true, CIState: "pending", ReviewDecision: "approved"},
		{Repo: "a/b", Number: 2, Title: "a/b queued", InMergeQueue: true, CIState: "pending", ReviewDecision: "approved"},
		{Repo: "x/y", Number: 9, Title: "x/y elsewhere"},
		{Repo: "a/b", Number: 1, Title: "a/b draft", IsDraft: true, CIState: "none"},
	}, nil
}

func repos(t *testing.T, refs ...string) []config.Repo {
	t.Helper()
	var out []config.Repo
	for _, ref := range refs {
		r, err := config.ParseRepoRef(ref)
		require.NoError(t, err)
		out = append(out, r)
	}
	return out
}

func TestPRRepos(t *testing.T) {
	s := repo(t, false)
	_, err := s.PRRepos("")
	require.Error(t, err, "no repositories")
	_, err = s.PRRepos("invalid")
	require.Error(t, err)
	_, err = s.PRRepos("gitlab.com/user/project")
	require.Error(t, err, "only GitHub repositories")
	writeConfig(t, s, "repos: [a/b, gitlab.com/c/d]\n")
	got, err := s.PRRepos("a/b")
	require.NoError(t, err)
	assert.Equal(t, repos(t, "a/b"), got, "deduplicated, GitLab left out")
	got, err = s.PRRepos("e/f")
	require.NoError(t, err)
	assert.Equal(t, repos(t, "a/b", "e/f"), got, "extra appended")
}

func TestPRSource(t *testing.T) {
	gh := &stubGitHub{}
	src := service.NewPRSource(gh, time.Hour)
	list := func(refs ...string) []service.PR {
		t.Helper()
		rows, err := src.List(t.Context(), repos(t, refs...))
		require.NoError(t, err)
		return rows
	}
	rows := list("a/b", "c/d")
	require.Len(t, rows, 3, "x/y is left out")
	assert.Equal(t, []string{"a/b queued", "a/b draft", "c/d queued"}, []string{rows[0].Title, rows[1].Title, rows[2].Title}, "repositories in order")
	assert.Equal(t, "c/d", rows[2].Repo, "named as in fury.yaml")
	assert.Equal(t, "Ships c/d", rows[2].Body)
	assert.Equal(t, time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC), rows[2].UpdatedAt)
	assert.Equal(t, domain.GroupInMergeQueue, rows[0].Group)
	assert.Equal(t, domain.GroupDraft, rows[1].Group)

	list("c/d")
	assert.Equal(t, 1, gh.calls, "one search for every repository, kept within the hour")
	src.Forget()
	list("a/b")
	assert.Equal(t, 2, gh.calls, "fetched again after Forget")

	src.Forget()
	gh.fail = true
	for range 2 {
		_, err := src.List(t.Context(), repos(t, "a/b"))
		require.Error(t, err)
	}
	assert.Equal(t, 4, gh.calls, "failures are not kept")

	gh.fail, gh.none = false, true
	assert.Empty(t, list("a/b"), "nothing assigned")
	list("a/b")
	assert.Equal(t, 5, gh.calls, "an empty result is kept")

	gh.none = false
	now := service.NewPRSource(gh, 0)
	for range 2 {
		_, err := now.List(t.Context(), repos(t, "a/b"))
		require.NoError(t, err)
	}
	assert.Equal(t, 7, gh.calls, "nothing kept without keep")
}
