package service_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/service"
)

func TestReflog(t *testing.T) {
	s := repo(t, true)
	create(t, s, "One")
	create(t, s, "Two")
	subjects := strings.Split(git(t, s.Dir, "log", "--format=%s"), "\n")
	require.Len(t, subjects, 2)
	assert.Equal(t, "commit: "+subjects[0]+"\ncommit (initial): "+subjects[1], git(t, s.Dir, "reflog", "--format=%gs", "HEAD"))
}

func TestSigning(t *testing.T) {
	t.Run("commit.gpgSign", func(t *testing.T) {
		s := repo(t, true)
		key := filepath.Join(t.TempDir(), "key")
		git(t, s.Dir, "config", "gpg.format", "ssh")
		git(t, s.Dir, "config", "user.signingKey", key)
		create(t, s, "Unsigned")
		assert.NotContains(t, git(t, s.Dir, "cat-file", "commit", "HEAD"), "gpgsig")
		out, err := exec.CommandContext(t.Context(), "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "", "-f", key).CombinedOutput()
		require.NoError(t, err, string(out))
		git(t, s.Dir, "config", "commit.gpgSign", "true")
		create(t, s, "Signed")
		assert.Contains(t, git(t, s.Dir, "cat-file", "commit", "HEAD"), "gpgsig -----BEGIN SSH SIGNATURE-----")
	})
	t.Run("invalid", func(t *testing.T) {
		s := repo(t, true)
		git(t, s.Dir, "config", "commit.gpgSign", "maybe")
		_, err := s.Create(service.CreateTaskInput{Title: "New"})
		require.ErrorContains(t, err, "git config")
		assert.Empty(t, git(t, s.Dir, "log", "--all", "--oneline"))
	})
}
