package config

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Repo identifies a git repository by its normalized remote, so every
// worktree of the same repository maps to the same row.
type Repo struct {
	RemoteURL string // github.com/owner/name
	Host      string
	Owner     string
	Name      string
	Root      string // top-level directory of the working tree
}

// FullName is owner/name.
func (r Repo) FullName() string { return r.Owner + "/" + r.Name }

// ErrNotRepository means dir is not inside a git working tree.
var ErrNotRepository = errors.New("not inside a git repository")

// RepoRoot returns the top-level directory of the git working tree
// containing dir, or ErrNotRepository.
func RepoRoot(ctx context.Context, dir string) (string, error) {
	root, err := git(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", ErrNotRepository
	}
	return root, nil
}

// DetectRepo finds the repository containing dir from its git remote.
// It prefers the "origin" remote and falls back to the first one.
func DetectRepo(ctx context.Context, dir string) (Repo, error) {
	root, err := RepoRoot(ctx, dir)
	if err != nil {
		return Repo{}, err
	}
	remote, err := git(ctx, dir, "remote", "get-url", "origin")
	if err != nil {
		names, _ := git(ctx, dir, "remote")
		first := strings.Fields(names)
		if len(first) == 0 {
			return Repo{}, fmt.Errorf("repository %s has no git remote", root)
		}
		// A listed remote has a URL; if not, ParseRemote rejects the empty string.
		remote, _ = git(ctx, dir, "remote", "get-url", first[0])
	}
	r, err := ParseRemote(remote)
	if err != nil {
		return Repo{}, err
	}
	r.Root = root
	return r, nil
}

// ParseRepoRef parses a repository as written in fury.yaml repos: owner/name
// (on github.com) or any form ParseRemote accepts.
func ParseRepoRef(ref string) (Repo, error) {
	s := strings.TrimSpace(ref)
	if strings.Count(s, "/") == 1 && !strings.ContainsAny(s, ":@") {
		s = "github.com/" + s
	}
	return ParseRemote(s)
}

// ParseRemote normalizes git remote URLs such as
// git@github.com:owner/name.git, https://github.com/owner/name and
// ssh://git@github.com/owner/name.git to github.com/owner/name.
func ParseRemote(remote string) (Repo, error) {
	s := strings.TrimSpace(remote)
	orig := s
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
		if at := strings.LastIndex(strings.SplitN(s, "/", 2)[0], "@"); at >= 0 {
			s = s[at+1:]
		}
	} else if at := strings.Index(s, "@"); at >= 0 && strings.Contains(s, ":") {
		s = strings.Replace(s[at+1:], ":", "/", 1)
	}
	s = strings.TrimSuffix(strings.TrimSuffix(s, "/"), ".git")
	parts := strings.Split(s, "/")
	if len(parts) < 3 || parts[0] == "" || parts[len(parts)-1] == "" {
		return Repo{}, fmt.Errorf("cannot parse git remote %q", orig)
	}
	host := strings.ToLower(parts[0])
	if i := strings.Index(host, ":"); i >= 0 { // drop port
		host = host[:i]
	}
	owner := strings.Join(parts[1:len(parts)-1], "/")
	name := parts[len(parts)-1]
	return Repo{
		RemoteURL: host + "/" + owner + "/" + name,
		Host:      host,
		Owner:     owner,
		Name:      name,
	}, nil
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(out.String()), nil
}
