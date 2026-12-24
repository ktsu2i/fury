package service_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ktsu2i/fury/internal/service"
)

// Inject failures at process boundaries, leaving all other Git operations real.
func intercept(t *testing.T, name string, occurrence int, action func(*exec.Cmd) ([]byte, error)) {
	t.Helper()
	replace(t, service.GitOutput, func(cmd *exec.Cmd) ([]byte, error) {
		if cmd.Args[1] == name {
			occurrence--
			if occurrence == 0 {
				return action(cmd)
			}
		}
		return cmd.Output()
	})
}

func failGit(*exec.Cmd) ([]byte, error) { return nil, os.ErrPermission }

func TestGitFailures(t *testing.T) {
	for _, tc := range []struct {
		name string
		n    int
	}{
		{"fast-import", 1}, {"ls-files", 1}, {"ls-files", 2}, {"diff", 1}, {"read-tree", 1}, {"write-tree", 1}, {"update-index", 1}, {"update-index", 2}, {"rev-parse", 2}, {"commit-tree", 1}, {"update-ref", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := repo(t, true)
			item := create(t, s, "One")
			before := git(t, s.Dir, "rev-parse", "HEAD")
			intercept(t, tc.name, tc.n, failGit)
			_, err := s.Edit(service.Edit{IDs: []string{item.ID}, Status: "todo"})
			require.ErrorIs(t, err, os.ErrPermission)
			assert.Equal(t, before, git(t, s.Dir, "rev-parse", "HEAD"))
			assert.NoFileExists(t, filepath.Join(s.Dir, ".git", "index.lock"))
			files, err := filepath.Glob(filepath.Join(s.Dir, ".git", "fury-index-*"))
			require.NoError(t, err)
			assert.Empty(t, files)
		})
	}
	for _, name := range []string{"symbolic-ref", "show-ref"} {
		t.Run(name, func(t *testing.T) {
			s := repo(t, true)
			intercept(t, name, 1, failGit)
			_, err := s.Create(service.CreateTaskInput{Title: "New"})
			require.Error(t, err)
		})
	}
	for _, n := range []int{2, 3} {
		t.Run("discover", func(t *testing.T) {
			s := repo(t, false)
			intercept(t, "rev-parse", n, failGit)
			_, err := service.Open(s.Dir)
			require.Error(t, err)
		})
	}
}

func TestIndexConflicts(t *testing.T) {
	input := service.CreateTaskInput{Title: "New"}
	t.Run("staged missing file", func(t *testing.T) {
		s := repo(t, true)
		t.Setenv("GIT_PREFIX", "elsewhere")
		item := create(t, s, "First")
		name := filepath.Join(s.Dir, item.Path())
		require.NoError(t, os.WriteFile(name, []byte("staged"), 0600))
		git(t, s.Dir, "add", item.Path())
		require.NoError(t, os.Remove(name))
		_, err := s.Create(input)
		require.ErrorContains(t, err, "staged")
		assert.ErrorIs(t, err, service.ErrConflict)
	})
	t.Run("staged folder named like a task", func(t *testing.T) {
		s := repo(t, true)
		create(t, s, "First")
		blob := git(t, s.Dir, "rev-parse", "HEAD:tasks/TASK-1.md")
		git(t, s.Dir, "update-index", "--add", "--cacheinfo", "100644,"+blob+",tasks/TASK-2.md/note")
		_, err := s.Create(input)
		require.ErrorContains(t, err, "staged")
		assert.ErrorIs(t, err, service.ErrConflict)
	})
	t.Run("external staging", func(t *testing.T) {
		s := repo(t, true)
		intercept(t, "commit-tree", 1, func(cmd *exec.Cmd) ([]byte, error) {
			git(t, s.Dir, "add", "tasks/TASK-1.md")
			return cmd.Output()
		})
		_, err := s.Create(input)
		require.ErrorContains(t, err, "staging changed")
		assert.ErrorIs(t, err, service.ErrConflict)
		assert.Equal(t, "tasks/TASK-1.md", git(t, s.Dir, "diff", "--cached", "--name-only"))
	})
	t.Run("after save", func(t *testing.T) {
		s := repo(t, true)
		intercept(t, "commit-tree", 1, func(cmd *exec.Cmd) ([]byte, error) {
			require.NoError(t, os.WriteFile(filepath.Join(s.Dir, "tasks", "TASK-1.md"), []byte("external"), 0600))
			return cmd.Output()
		})
		_, err := s.Create(input)
		require.ErrorContains(t, err, "changed externally")
		assert.ErrorIs(t, err, service.ErrConflict)
	})
	t.Run("locked", func(t *testing.T) {
		s := repo(t, true)
		lock := filepath.Join(s.Dir, ".git", "index.lock")
		require.NoError(t, os.WriteFile(lock, nil, 0600))
		_, err := s.Create(input)
		require.ErrorContains(t, err, "files saved")
		assert.NotErrorIs(t, err, service.ErrConflict)
		assert.FileExists(t, lock)
	})
	t.Run("close lock", func(t *testing.T) {
		s := repo(t, true)
		replace(t, service.CloseLock, func(f *os.File) error { _ = f.Close(); return os.ErrPermission })
		_, err := s.Create(input)
		require.ErrorIs(t, err, os.ErrPermission)
	})
	for _, after := range []bool{false, true} {
		t.Run("index rename", func(t *testing.T) {
			s := repo(t, true)
			replace(t, service.InstallIndex, func(from, to string) error {
				if strings.HasSuffix(from, "index.lock") == after {
					return os.ErrPermission
				}
				return os.Rename(from, to)
			})
			_, err := s.Create(input)
			require.ErrorIs(t, err, os.ErrPermission)
			if after {
				assert.ErrorContains(t, err, "HEAD committed")
				assert.Contains(t, git(t, s.Dir, "show", "HEAD:tasks/TASK-1.md"), "New")
			}
		})
	}
}

func TestConcurrentMove(t *testing.T) {
	for _, when := range []string{"before", "after", "remove"} {
		t.Run(when, func(t *testing.T) {
			s := repo(t, true)
			item := create(t, s, "First")
			path := filepath.Join(s.Dir, item.Path())
			defer os.Chmod(filepath.Dir(path), 0755)
			if when == "before" {
				intercept(t, "diff", 1, func(cmd *exec.Cmd) ([]byte, error) {
					require.NoError(t, os.WriteFile(path, nil, 0600))
					return cmd.Output()
				})
			} else {
				replace(t, service.PublishNew, func(tmp, dst string) error {
					if when == "after" {
						require.NoError(t, os.WriteFile(path, nil, 0600))
					} else {
						require.NoError(t, os.Chmod(filepath.Dir(path), 0555))
					}
					return os.Link(tmp, dst)
				})
			}
			_, err := s.Edit(service.Edit{IDs: []string{item.ID}, Status: "done"})
			require.ErrorContains(t, err, "stopped before commit")
			assert.FileExists(t, path)
		})
	}
}

func TestGitIO(t *testing.T) {
	for _, stage := range []string{"temp", "read", "write"} {
		t.Run(stage, func(t *testing.T) {
			s := repo(t, true)
			create(t, s, "First")
			gitdir := filepath.Join(s.Dir, ".git")
			index := filepath.Join(gitdir, "index")
			defer os.Chmod(gitdir, 0755)
			defer os.Chmod(index, 0600)
			var tmp string
			if stage == "temp" {
				intercept(t, "diff", 1, func(cmd *exec.Cmd) ([]byte, error) {
					require.NoError(t, os.Chmod(gitdir, 0555))
					return cmd.Output()
				})
			} else {
				intercept(t, "ls-files", 2, func(cmd *exec.Cmd) ([]byte, error) {
					out, err := cmd.Output()
					if stage == "read" {
						require.NoError(t, os.Chmod(index, 0))
					} else {
						dirs, e := filepath.Glob(filepath.Join(gitdir, "fury-index-*"))
						require.NoError(t, e)
						require.Len(t, dirs, 1)
						tmp = dirs[0]
						require.NoError(t, os.Chmod(tmp, 0555))
					}
					return out, err
				})
			}
			_, err := s.Create(service.CreateTaskInput{Title: "Second"})
			if tmp != "" {
				_ = os.Chmod(tmp, 0755)
			}
			require.ErrorIs(t, err, os.ErrPermission)
		})
	}
}

func TestPostCommitHook(t *testing.T) {
	hook := func(t *testing.T, dir, script string) {
		t.Helper()
		require.NoError(t, os.MkdirAll(dir, 0755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "post-commit"), []byte("#!/bin/sh\n"+script), 0755)) //nolint:gosec // G306: hooks must be executable
	}
	t.Run("hooks dir", func(t *testing.T) {
		s := repo(t, true)
		hook(t, filepath.Join(s.Dir, ".git", "hooks"), "git rev-parse HEAD >> .git/ran\n")
		create(t, s, "One")
		ran, err := os.ReadFile(filepath.Join(s.Dir, ".git", "ran"))
		require.NoError(t, err)
		assert.Equal(t, git(t, s.Dir, "rev-parse", "HEAD"), strings.TrimSpace(string(ran)))
	})
	t.Run("core.hooksPath", func(t *testing.T) {
		s := repo(t, true)
		git(t, s.Dir, "config", "core.hooksPath", ".hooks")
		hook(t, filepath.Join(s.Dir, ".hooks"), "touch .git/ran\n")
		create(t, s, "One")
		assert.FileExists(t, filepath.Join(s.Dir, ".git", "ran"))
	})
	t.Run("failure keeps commit", func(t *testing.T) {
		s := repo(t, true)
		hook(t, filepath.Join(s.Dir, ".git", "hooks"), "exit 1\n")
		create(t, s, "One")
		assert.Contains(t, git(t, s.Dir, "show", "HEAD:tasks/TASK-1.md"), "One")
	})
	t.Run("not without auto_commit", func(t *testing.T) {
		s := repo(t, false)
		hook(t, filepath.Join(s.Dir, ".git", "hooks"), "touch .git/ran\n")
		create(t, s, "One")
		assert.NoFileExists(t, filepath.Join(s.Dir, ".git", "ran"))
	})
}

func TestCommitMany(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			git(t, dir, "init", "-q", "--object-format="+format)
			git(t, dir, "config", "user.email", "test@example.com")
			git(t, dir, "config", "user.name", "Test")
			s, err := service.Open(dir)
			require.NoError(t, err)
			writeConfig(t, s, "git:\n  auto_commit: true\n")
			var ids []string
			for _, title := range []string{"One", "Two", "Three"} {
				ids = append(ids, create(t, s, title).ID)
			}
			calls := 0
			replace(t, service.GitOutput, func(cmd *exec.Cmd) ([]byte, error) {
				calls++
				return cmd.Output()
			})
			_, err = s.Edit(service.Edit{IDs: ids[:1], Status: "todo"})
			require.NoError(t, err)
			single := calls
			calls = 0
			_, err = s.Edit(service.Edit{IDs: ids, Status: "done"})
			require.NoError(t, err)
			assert.Equal(t, single, calls, "git runs do not grow with the number of tasks")
			for _, id := range ids {
				data, err := os.ReadFile(filepath.Join(dir, "done", id+".md"))
				require.NoError(t, err)
				assert.Equal(t, strings.TrimSpace(string(data)), git(t, dir, "show", "HEAD:done/"+id+".md"))
			}
			assert.Equal(t, "?? fury.yaml", git(t, dir, "status", "--porcelain"))
		})
	}
}
