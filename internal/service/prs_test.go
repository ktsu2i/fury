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

// stubGitHub counts fetches per repository and fails for those in fail.
type stubGitHub struct {
	mu    sync.Mutex
	calls map[string]int
	fail  map[string]bool
}

func (g *stubGitHub) FetchPRs(_ context.Context, owner, name string, _ github.FetchOptions) ([]github.PR, string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	full := owner + "/" + name
	g.calls[full]++
	if g.fail[full] {
		return nil, "", os.ErrPermission
	}
	return []github.PR{
		{Number: 2, Title: full + " queued", InMergeQueue: true, CIState: "pending", ReviewDecision: "approved"},
		{Number: 1, Title: full + " draft", IsDraft: true, CIState: "none"},
	}, "", nil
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
	s.Config.Repos = repos(t, "a/b", "gitlab.com/c/d")
	got, err := s.PRRepos("a/b")
	require.NoError(t, err)
	assert.Equal(t, repos(t, "a/b"), got, "deduplicated, GitLab left out")
	got, err = s.PRRepos("e/f")
	require.NoError(t, err)
	assert.Equal(t, repos(t, "a/b", "e/f"), got, "extra appended")
}

func TestPRSource(t *testing.T) {
	gh := &stubGitHub{calls: map[string]int{}, fail: map[string]bool{}}
	src := service.NewPRSource(gh, time.Hour)
	list := func(refs ...string) []service.PR {
		t.Helper()
		rows, err := src.List(t.Context(), repos(t, refs...))
		require.NoError(t, err)
		return rows
	}
	rows := list("a/b", "c/d")
	require.Len(t, rows, 4)
	assert.Equal(t, "a/b", rows[0].Repo, "repositories in order")
	assert.Equal(t, "c/d", rows[3].Repo, "repositories in order")
	assert.Equal(t, domain.GroupQueued, rows[0].Group)
	assert.Equal(t, domain.GroupDraft, rows[1].Group)

	list("a/b", "c/d")
	assert.Equal(t, map[string]int{"a/b": 1, "c/d": 1}, gh.calls, "kept within the hour")
	src.Forget()
	list("a/b")
	assert.Equal(t, 2, gh.calls["a/b"], "fetched again after Forget")

	gh.fail["e/f"] = true
	_, err := src.List(t.Context(), repos(t, "a/b", "e/f"))
	require.Error(t, err)
	_, err = src.List(t.Context(), repos(t, "e/f"))
	require.Error(t, err)
	assert.Equal(t, 2, gh.calls["e/f"], "failures are not kept")

	now := service.NewPRSource(gh, 0)
	for range 2 {
		_, err = now.List(t.Context(), repos(t, "g/h"))
		require.NoError(t, err)
	}
	assert.Equal(t, 2, gh.calls["g/h"], "nothing kept without keep")
}
