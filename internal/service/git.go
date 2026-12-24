package service

import (
	"bytes"
	"context"
	"crypto/sha1" //nolint:gosec // G505: Git names objects with SHA-1
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ktsu2i/fury/internal/config"
)

// Boundaries used to test failures on either side of the HEAD update.
var (
	gitOutput    = (*exec.Cmd).Output
	installIndex = os.Rename
	closeLock    = (*os.File).Close
)

func (s *Service) git(args ...string) (string, error) { return s.runGit("", nil, args...) }
func (s *Service) command(args ...string) *exec.Cmd {
	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = s.Dir
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		switch key {
		case "GIT_INDEX_FILE", "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_PREFIX":
			continue
		}
		cmd.Env = append(cmd.Env, v)
	}
	return cmd
}

func (s *Service) runGit(index string, input []byte, args ...string) (string, error) {
	cmd := s.command(args...)
	cmd.Env = append(cmd.Env, "GIT_OPTIONAL_LOCKS=0")
	if index != "" {
		cmd.Env = append(cmd.Env, "GIT_INDEX_FILE="+index)
	}
	cmd.Stdin = bytes.NewReader(input)
	out, err := gitOutput(cmd)
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return "", fmt.Errorf("git %s: %s: %w", args[0], strings.TrimSpace(string(exit.Stderr)), err)
	}
	return strings.TrimSpace(string(out)), err
}

type change struct {
	before, after document
}

type snapshot struct {
	head, entries string
	paths         []string
}

func (s *Service) head() (string, error) {
	head, err := s.git("rev-parse", "--verify", "HEAD")
	if err == nil {
		return head, nil
	}
	ref, e := s.git("symbolic-ref", "HEAD")
	if e != nil {
		return "", err
	}
	if _, e = s.git("show-ref", "--verify", "--quiet", ref); e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) && exit.ExitCode() == 1 {
			return "", nil
		}
	}
	return "", err
}

// only filters here because Git compares every path with every pathspec, which
// takes seconds for thousands of tasks. An index can also hold files under a
// folder named like a task, so it compares the folder and file name alone.
func only(lines string, paths []string) string {
	wanted := make(map[string]bool, len(paths))
	for _, path := range paths {
		wanted[path] = true
	}
	var kept []string
	for line := range strings.SplitSeq(lines, "\n") {
		path := strings.SplitN(line[strings.LastIndex(line, "\t")+1:], "/", 3)
		if wanted[strings.Join(path[:min(len(path), 2)], "/")] {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func (s *Service) entries(paths []string) (string, error) {
	out, err := s.git("ls-files", "--stage")
	return only(out, paths), err
}

// isBlob hashes in process because starting git once per task dominates large
// edits. A repository uses either SHA-1 or SHA-256 object IDs.
func isBlob(entry string, data []byte) bool {
	blob := append(fmt.Appendf(nil, "blob %d\x00", len(data)), data...)
	return entry == fmt.Sprintf("100644 %x 0", sha1.Sum(blob)) || //nolint:gosec // G401: Git names objects with SHA-1
		entry == fmt.Sprintf("100644 %x 0", sha256.Sum256(blob))
}

// writeBlobs uses fast-import because it stores every document with a single
// git process, and packs a large edit rather than writing a file per object.
func (s *Service) writeBlobs(changes []change) ([]string, error) {
	var input bytes.Buffer
	for _, c := range changes {
		fmt.Fprintf(&input, "blob\nmark :1\ndata %d\n%s\nget-mark :1\n", len(c.after.raw), c.after.raw)
	}
	out, err := s.runGit("", input.Bytes(), "fast-import", "--quiet")
	return strings.Fields(out), err
}

func (s *Service) prepare(head string, changes []change) (snapshot, error) {
	base := snapshot{head: head}
	var existing []document
	for _, c := range changes {
		path := c.after.Path()
		if c.before.ID != "" {
			existing = append(existing, c.before)
			if old := c.before.Path(); old != path {
				base.paths = append(base.paths, old)
			}
		}
		base.paths = append(base.paths, path)
	}
	// Compare exact blobs, including untracked files and staged deletions.
	entries, err := s.entries(base.paths)
	if err != nil {
		return base, err
	}
	staged := map[string]string{}
	for line := range strings.Lines(entries) {
		entry, path, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		staged[path] = entry
	}
	for _, d := range existing {
		if !isBlob(staged[d.Path()], d.raw) {
			return base, conflict(fmt.Errorf("review and commit manual changes first: %v", base.paths))
		}
	}
	if entries != "" && strings.Count(entries, "\n")+1 != len(existing) {
		return base, conflict(fmt.Errorf("commit staged changes first: %v", base.paths))
	}
	args := []string{"diff", "--cached", "--name-only", "--no-renames", "--no-ext-diff"}
	if head != "" {
		args = append(args, head)
	}
	changed, err := s.git(append(args, "--")...)
	if err != nil {
		return base, err
	}
	if only(changed, base.paths) != "" {
		return base, conflict(fmt.Errorf("review staged changes first: %v", base.paths))
	}
	base.entries = entries
	return base, nil
}

// Apply identical index-info records first to a private tree, then to a
// locked copy of the real index. Unrelated staged blobs never enter the tree.
func (s *Service) commit(base snapshot, changes []change, message string) error {
	dir, err := os.MkdirTemp(s.gitdir, "fury-index-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	index := filepath.Join(dir, "candidate")
	tree := base.head
	if tree == "" {
		tree = "--empty"
	}
	if _, err = s.runGit(index, nil, "read-tree", tree); err != nil {
		return err
	}
	hashes, err := s.writeBlobs(changes)
	if err != nil {
		return err
	}
	var records bytes.Buffer
	for i, c := range changes {
		hash := hashes[i]
		if c.before.ID != "" && c.before.Path() != c.after.Path() {
			fmt.Fprintf(&records, "0 %s\t%s\n", strings.Repeat("0", len(hash)), c.before.Path())
		}
		fmt.Fprintf(&records, "100644 %s\t%s\n", hash, c.after.Path())
	}
	update := func(path string) error {
		_, e := s.runGit(path, records.Bytes(), "update-index", "--index-info")
		return e
	}
	if err = update(index); err != nil {
		return err
	}
	tree, err = s.runGit(index, nil, "write-tree")
	if err != nil {
		return err
	}
	// Sign as git commit would, following commit.gpgSign.
	sign, err := s.git("config", "--type=bool", "--default=false", "--get", "commit.gpgSign")
	if err != nil {
		return err
	}
	args := []string{"commit-tree", tree}
	if sign == "true" {
		args = append(args, "-S")
	}
	reflog := "commit (initial): "
	if base.head != "" {
		reflog = "commit: "
		previous, e := s.git("rev-parse", base.head+"^{tree}")
		if e != nil || previous == tree {
			return e
		}
		args = append(args, "-p", base.head)
	}
	oid, err := s.runGit("", []byte(message), args...)
	if err != nil {
		return err
	}
	real := filepath.Join(s.gitdir, "index")
	lock := real + ".lock"
	f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	defer func() {
		if lock != "" {
			_ = os.Remove(lock)
		}
	}()
	if err = closeLock(f); err != nil {
		return err
	}
	entries, err := s.entries(base.paths)
	if err != nil {
		return err
	}
	if entries != base.entries {
		return conflict(errors.New("staging changed externally"))
	}
	// Prepare the replacement before moving HEAD to minimize recovery work.
	copyPath := filepath.Join(dir, "real")
	data, err := os.ReadFile(real)
	if err == nil {
		if err = os.WriteFile(copyPath, data, 0600); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err = update(copyPath); err != nil {
		return err
	}
	if err = installIndex(copyPath, lock); err != nil {
		return err
	}
	for _, c := range changes {
		if err = unchanged(filepath.Join(s.Dir, c.after.Path()), c.after.raw); err != nil {
			return err
		}
	}
	subject, _, _ := strings.Cut(message, "\n")
	if _, err = s.git("update-ref", "-m", reflog+subject, "HEAD", oid, base.head); err != nil {
		return err
	}
	if err = installIndex(lock, real); err != nil {
		return fmt.Errorf("HEAD committed %s, do not repeat, repair index for %v: %w", oid, base.paths, err)
	}
	lock = ""
	s.postCommit()
	return nil
}

// postCommit runs the post-commit hook, which update-ref alone never triggers.
// As with git commit, its exit status does not undo the commit. Its output goes
// to stderr so that machine-readable stdout stays intact.
func (s *Service) postCommit() {
	cmd := s.command("hook", "run", "--ignore-missing", "post-commit")
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	_ = cmd.Run()
}

var errCollision = errors.New("task created concurrently")

func (s *Service) persist(cfg *config.Config, head string, changes []change, message string) error {
	var base snapshot
	var err error
	if cfg.Git.AutoCommit {
		base, err = s.prepare(head, changes)
		if err != nil {
			return err
		}
	}
	var saved []string
	for _, c := range changes {
		old, newPath := filepath.Join(s.Dir, c.before.Path()), filepath.Join(s.Dir, c.after.Path())
		previous := c.before.raw
		moved := c.before.ID != "" && old != newPath
		if moved {
			if err = unchanged(old, previous); err != nil {
				break
			}
			previous = nil
		}
		if err = save(newPath, previous, c.after.raw); err != nil {
			if c.before.ID == "" && errors.Is(err, os.ErrExist) {
				return errCollision
			}
			break
		}
		saved = append(saved, c.after.Path())
		if moved {
			if err = unchanged(old, c.before.raw); err != nil {
				break
			}
			if err = os.Remove(old); err != nil {
				break
			}
		}
	}
	if err != nil {
		return fmt.Errorf("saved %v, stopped before commit: %w", saved, err)
	}
	if cfg.Git.AutoCommit {
		if err = s.commit(base, changes, message); err != nil {
			return fmt.Errorf("files saved %v, check HEAD and index: %w", saved, err)
		}
	}
	return nil
}
