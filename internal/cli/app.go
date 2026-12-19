package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/github"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/internal/version"
)

var writeTemplate = (*os.File).WriteString

type app struct {
	stdout, stderr io.Writer
	stdin          io.Reader
	repoFlag       string
	svc            *service.Service
}

func newApp(out, err io.Writer) *app     { return &app{stdout: out, stderr: err, stdin: os.Stdin} }
func (a *app) github() service.PRFetcher { return github.New(version.UserAgent()) }

func (a *app) warn(warnings []string) {
	for _, w := range warnings {
		fmt.Fprintln(a.stderr, "Warning: skipped", w)
	}
}

type personal struct {
	Dir string `yaml:"dir"`
}

func localPath() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".config", "fury", "config.yaml"), err
}

func directory() (string, error) {
	dir := os.Getenv("FURY_DIR")
	if dir == "" {
		path, err := localPath()
		if err != nil {
			return "", err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("run fury init or set FURY_DIR: %w", err)
		}
		var p personal
		if err = yaml.UnmarshalWithOptions(data, &p, yaml.Strict()); err != nil {
			return "", err
		}
		dir = p.Dir
	}
	if dir == "" {
		return "", errors.New("missing dir in personal config")
	}
	if strings.HasPrefix(dir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, dir[2:])
	}
	return filepath.Abs(dir)
}

func (a *app) service(context.Context) (*service.Service, error) {
	if a.svc == nil {
		dir, err := directory()
		if err != nil {
			return nil, err
		}
		svc, err := service.Open(dir)
		if err != nil {
			return nil, err
		}
		a.svc = svc
	}
	return a.svc, nil
}

func (a *app) config(ctx context.Context) (*config.Config, error) {
	s, err := a.service(ctx)
	if err != nil {
		return nil, err
	}
	return s.Config, nil
}

type selection struct{ FullName string }

func (a *app) optionalRepo(ctx context.Context) (selection, bool, error) {
	if _, err := a.service(ctx); err != nil {
		return selection{}, false, err
	}
	if a.repoFlag != "" {
		name, err := a.flagRepo()
		return selection{name}, true, err
	}
	r, err := config.DetectRepo(ctx, ".")
	if err != nil || r.Root == a.svc.Dir {
		return selection{}, false, nil
	}
	return selection{r.FullName()}, true, nil
}

func (a *app) flagRepo() (string, error) {
	if a.repoFlag == "" {
		return "", nil
	}
	r, err := config.ParseRepoRef(a.repoFlag)
	return r.FullName(), err
}

func (a *app) scope(cmd *cobra.Command, all bool) (string, error) {
	if all {
		if a.repoFlag != "" {
			return "", errors.New("choose --repo or --all-repos")
		}
		return "", nil
	}
	repo, _, err := a.optionalRepo(cmd.Context())
	return repo.FullName, err
}

func newInitCmd(a *app) *cobra.Command {
	return &cobra.Command{Use: "init", Short: "Use this local Git repository for tasks", GroupID: groupSetup, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		dir := "."
		if os.Getenv("FURY_DIR") != "" {
			d, err := directory()
			if err != nil {
				return err
			}
			dir = d
		}
		root, err := config.RepoRoot(cmd.Context(), dir)
		if err != nil {
			return err
		}
		for _, name := range service.Folders {
			if err = os.MkdirAll(filepath.Join(root, name), 0755); err != nil {
				return err
			}
		}
		f, err := os.OpenFile(filepath.Join(root, config.FileName), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err == nil {
			_, err = writeTemplate(f, config.InitTemplate)
			if e := f.Close(); e != nil || err != nil {
				return errors.Join(err, e)
			}
		} else if !errors.Is(err, os.ErrExist) {
			return err
		}
		if _, err = service.Open(root); err != nil {
			return err
		}
		path, err := localPath()
		if err != nil {
			return err
		}
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		data, _ := yaml.Marshal(personal{root}) // a single string is always encodable
		if err = os.WriteFile(path, data, 0600); err != nil {
			return err
		}
		fmt.Fprintln(a.stdout, root)
		return nil
	}}
}

func newDoctorCmd(a *app) *cobra.Command {
	return &cobra.Command{Use: "doctor", Short: "Check Markdown IDs, paths and front matter", GroupID: groupSetup, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		s, err := a.service(cmd.Context())
		if err != nil {
			return err
		}
		items, warnings, err := s.List(service.Filter{Query: "is:open,closed"})
		if err != nil {
			return err
		}
		if len(warnings) > 0 {
			return errors.New(strings.Join(warnings, "\n"))
		}
		fmt.Fprintf(a.stdout, "OK (%d tasks)\n", len(items))
		return nil
	}}
}

var readGuideConfig = os.ReadFile

func newAgentGuideCmd(a *app) *cobra.Command {
	return &cobra.Command{Use: "agent-guide", Short: "Print the CLI and configuration as Markdown", GroupID: groupSetup, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		s, err := a.service(cmd.Context())
		if err != nil {
			return err
		}
		data, err := readGuideConfig(filepath.Join(s.Dir, config.FileName))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		fmt.Fprintf(a.stdout, `# fury

Task directory %s

~~~yaml
%s
~~~

Use --repo owner/name or --all-repos for lists. Status values are inbox, todo, in-progress, in-review, done and dismissed. Search titles, bodies and notes with -q. Include closed tasks with is:open,closed. Git synchronization is manual.

~~~sh
fury task create 'Title' --status todo
fury task list -q 'status:todo' --json
fury task view TASK-1
fury task edit TASK-1 --status in-progress
fury task append TASK-1 'Note'
fury label list
fury doctor
~~~

## Query syntax

-q, saved views in fury.yaml and the Web UI search share this syntax. Terms are ANDed; a leading - negates a term.

~~~text
repo:blog repo:ktsu2i/blog      repository by name or owner/name
status:inbox status:todo,in-progress
priority:high
type:bug area:auth              any other key:value is a label
created:today created:yesterday created:7d created:>2026-12-01
created:2026-12-01..2026-12-10 updated:<3d
is:open is:closed
id:TASK-142
refresh "refresh token"         free text: full-text search
TASK-142 142                    free text also matches a task by its number
~~~

Open pull requests assigned to you are on the Web UI's Pull Requests page (fury browser).
`, s.Dir, data)
		return nil
	}}
}
