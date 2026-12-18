package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/goccy/go-yaml"
	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/service"
)

// taskConfig loads a task and fury.yaml of the repository it belongs to.
func (a *app) taskConfig(ctx context.Context, id int64) (*service.Service, service.Task, *config.Config, error) {
	svc, err := a.service(ctx)
	if err != nil {
		return nil, service.Task{}, nil, err
	}
	t, err := svc.GetTask(ctx, id)
	if err != nil {
		return nil, t, nil, err
	}
	repo, err := svc.GetRepository(ctx, t.RepositoryID)
	if err != nil {
		return nil, t, nil, err
	}
	cfg, err := a.repoConfig(repo)
	return svc, t, cfg, err
}

func newTaskEditCmd(a *app) *cobra.Command {
	var (
		title, body, bodyFile, priority string
		addLabels, removeLabels         []string
		format                          func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit a task",
		Long: `Edits a task's title, body, priority and labels.

Without flags, the task opens as Markdown in $VISUAL or $EDITOR: the front matter
holds title, priority and labels, and the body follows it.
With flags, only those fields change and no editor opens (for Agents).`,
		Example: `  fury task edit TASK-142
  fury task edit TASK-142 --title "Split refresh token validation errors" --priority high
  fury task edit TASK-142 --add-label area:auth --remove-label type:bug
  fury task edit TASK-142 --body-file ./body.md`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			id, err := domain.ParseTaskID(args[0])
			if err != nil {
				return err
			}
			svc, before, cfg, err := a.taskConfig(ctx, id)
			if err != nil {
				return err
			}
			var in service.UpdateTaskInput
			f := cmd.Flags()
			if f.Changed("title") {
				in.Title = &title
			}
			if f.Changed("body") {
				in.Body = &body
			}
			if bodyFile != "" {
				b, err := readFileOrStdin(a, bodyFile)
				if err != nil {
					return err
				}
				in.Body = &b
			}
			if f.Changed("priority") {
				in.Priority = &priority
			}
			in.AddLabels, in.RemoveLabels = addLabels, removeLabels
			interactive := in.Title == nil && in.Body == nil && in.Priority == nil && len(addLabels) == 0 && len(removeLabels) == 0
			if interactive {
				edited, err := editInEditor(cmd.Context(), a, taskEditDoc(before))
				if err != nil {
					return err
				}
				md, err := parseTaskMarkdown([]byte(edited))
				if err != nil {
					return err
				}
				if md.Status != "" {
					return errors.New("status cannot be changed with edit; use approve or dismiss")
				}
				in.Title, in.Body, in.Labels = &md.Title, &md.Body, &md.Labels
				if md.Priority != "" {
					in.Priority = &md.Priority
				}
				if md.Labels == nil {
					empty := []string{}
					in.Labels = &empty
				}
			}
			t, err := svc.UpdateTask(ctx, id, cfg, in, actor())
			if err != nil {
				return err
			}
			if format() != output.Text {
				return output.Task(a.stdout, format(), t)
			}
			if t.UpdatedAt == before.UpdatedAt {
				fmt.Fprintf(a.stdout, "%s: nothing changed\n", t.ID)
				return nil
			}
			fmt.Fprintf(a.stdout, "Updated %s\n", t.ID)
			return nil
		},
	}
	format = output.Flags(cmd)
	fl := cmd.Flags()
	fl.StringVarP(&title, "title", "t", "", "title")
	fl.StringVarP(&body, "body", "b", "", "body (Markdown)")
	fl.StringVar(&bodyFile, "body-file", "", "read the body from a file (- for stdin)")
	fl.StringVarP(&priority, "priority", "p", "", "priority")
	fl.StringSliceVar(&addLabels, "add-label", nil, "add a label (group:value)")
	fl.StringSliceVar(&removeLabels, "remove-label", nil, "remove a label (group:value)")
	return cmd
}

// taskEditDoc renders the document opened in the editor.
func taskEditDoc(t service.Task) string {
	fm := struct {
		Title    string   `yaml:"title"`
		Priority string   `yaml:"priority"`
		Labels   []string `yaml:"labels,flow"`
	}{t.Title, t.Priority, t.Labels}
	b, _ := yaml.Marshal(fm)
	return "---\n" + string(b) + "---\n" + t.Body
}

// createTemp makes the file the editor opens (tests replace it).
var createTemp = os.CreateTemp

// editInEditor opens content in $VISUAL / $EDITOR and returns the saved text.
func editInEditor(ctx context.Context, a *app, content string) (string, error) {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "vi"
	}
	f, err := createTemp("", "fury-*.md")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, werr := f.WriteString(content)
	if err := errors.Join(werr, f.Close()); err != nil {
		return "", err
	}
	// The editor value may carry arguments, e.g. "code --wait".
	cmd := exec.CommandContext(ctx, "sh", "-c", editor+` "$1"`, "fury-editor", f.Name())
	if in, ok := a.stdin.(*os.File); ok {
		cmd.Stdin = in
	} else {
		cmd.Stdin = os.Stdin
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, a.stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("editor %q: %w", editor, err)
	}
	b, err := os.ReadFile(f.Name())
	if err != nil {
		return "", err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return "", errors.New("the edited file is empty; nothing changed")
	}
	return string(b), nil
}

func newTaskAppendCmd(a *app) *cobra.Command {
	var (
		bodyFile string
		format   func() output.Format
	)
	cmd := &cobra.Command{
		Use:   "append <id> [note]",
		Short: "Append a note to a task",
		Long: `Appends a note to an existing task. The body stays as it is; notes keep the history.
A Scout that finds a duplicate should append here instead of filing a new task.
Pass the note as an argument, with --body-file, or on stdin (pass -).`,
		Example: `  fury task append TASK-142 "src/auth/refresh.ts has the same problem"
  git diff --stat | fury task append TASK-142 -
  FURY_ACTOR=scout fury task append TASK-142 --body-file ./finding.md`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			id, err := domain.ParseTaskID(args[0])
			if err != nil {
				return err
			}
			var note string
			switch {
			case bodyFile != "":
				if note, err = readFileOrStdin(a, bodyFile); err != nil {
					return err
				}
			case len(args) == 2 && args[1] == "-":
				b, err := io.ReadAll(a.stdin)
				if err != nil {
					return err
				}
				note = string(b)
			case len(args) == 2:
				note = args[1]
			default:
				return errors.New("pass the note as an argument, with --body-file, or as - to read stdin")
			}
			svc, err := a.service(ctx)
			if err != nil {
				return err
			}
			t, err := svc.AppendNote(ctx, id, note, actor())
			if err != nil {
				return err
			}
			if format() != output.Text {
				return output.Task(a.stdout, format(), t)
			}
			fmt.Fprintf(a.stdout, "Appended a note to %s\n", t.ID)
			return nil
		},
	}
	format = output.Flags(cmd)
	cmd.Flags().StringVar(&bodyFile, "body-file", "", "read the note from a file (- for stdin)")
	return cmd
}
