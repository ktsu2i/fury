package service_test

import (
	"testing"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPRsDatabaseFailures(t *testing.T) {
	exhaust(t, "ListPRs", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error {
			_, err := f.svc.ListPRs(f.ctx, service.PRListOptions{RepositoryID: f.repo.ID})
			return err
		}
	})

	exhaust(t, "GetPR", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		return f, func() error { _, err := f.svc.GetPR(f.ctx, f.repo.ID, 1); return err }
	})

	exhaust(t, "LinkPR", func(t testing.TB) (*fx, func() error) {
		f, _ := rich(t)
		other := f.task("other", "todo")
		return f, func() error {
			_, _, err := f.svc.LinkPR(f.ctx, f.repo.ID, 1, other.Number, false)
			return err
		}
	})

	exhaust(t, "UnlinkPR", func(t testing.TB) (*fx, func() error) {
		f, tk := rich(t)
		return f, func() error {
			_, _, err := f.svc.LinkPR(f.ctx, f.repo.ID, 1, tk.Number, true)
			return err
		}
	})
}

func TestListPRsEdges(t *testing.T) {
	f := newFx(t)
	prs, err := f.svc.ListPRs(f.ctx, service.PRListOptions{})
	require.NoError(t, err, "no PRs: %v", prs)
	assert.Len(t, prs, 0, "no PRs: %v %v", prs, err)
	gh := &fakeGH{prs: []github.PR{pr(2, "closed", "x", ""), pr(1, "closed", "y", "")}}
	_, err = f.svc.SyncPRs(f.ctx, gh, f.repo.ID, true)
	require.NoError(t, err)
	prs, err = f.svc.ListPRs(f.ctx, service.PRListOptions{Groups: []domain.PRGroup{domain.GroupClosed, domain.GroupReadyToMerge}, Limit: 1})
	require.NoError(t, err, "closed + ready, limit 1: %v", prs)
	assert.Len(t, prs, 1, "closed + ready, limit 1: %v %v", prs, err)
	for in, want := range map[string]domain.PRGroup{
		"ready": domain.GroupReadyToMerge, "needs-review": domain.GroupNeedsMyReview, "fixes": domain.GroupNeedsFixes,
		"ci": domain.GroupWaitingForCI, "draft": domain.GroupDraft, "merged": domain.GroupMerged, "closed": domain.GroupClosed,
	} {
		g, err := service.ParsePRGroup(in)
		require.Equal(t, want, g, "ParsePRGroup(%q) = %v %v", in, g, err)
		assert.NoError(t, err, "ParsePRGroup(%q) = %v", in, g)
	}
	_, err = service.ParsePRGroup("x")
	assert.Error(t, err, "unknown group should fail")
}
