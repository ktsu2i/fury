package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/service"
)

func newTaskCreateCmd(a *app) *cobra.Command {
	var (
		in       service.CreateTaskInput
		stdin    bool
		file     string
		jsonOut  bool
		bodyFile string
		isArray  bool
	)
	cmd := &cobra.Command{
		Use:   "create [title]",
		Short: "Create tasks",
		Long: `Creates tasks in one of three ways.

  1. flags: the title as the argument, the body and labels as flags
  2. --stdin: JSON on stdin, one object or an array of objects
     {"title": "...", "body": "...", "labels": ["type:bug"], "priority": "high", "status": "inbox"}
  3. --file: a Markdown file; the title comes from YAML front matter or the first "# heading"

The status is inbox (default: found by a Scout, awaiting triage) or todo (decided to do).`,
		Example: `  fury task create "Show RSS dates in JST" --label type:bug --priority high
  fury task create "Test OG image generation" --body "OG image generation has no tests"
  echo '{"title":"Remove unused exports","labels":["type:refactor"]}' | fury task create --stdin --json
  fury task create --file ./task.md`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			var inputs []service.CreateTaskInput
			switch {
			case stdin && file != "":
				return errors.New("--stdin and --file cannot be used together")
			case stdin:
				data, err := io.ReadAll(a.stdin)
				if err != nil {
					return err
				}
				if inputs, isArray, err = parseCreateJSON(data); err != nil {
					return err
				}
			case file != "":
				data, err := os.ReadFile(file)
				if err != nil {
					return err
				}
				md, err := parseTaskMarkdown(data)
				if err != nil {
					return fmt.Errorf("%s: %w", file, err)
				}
				inputs = []service.CreateTaskInput{md}
			default:
				if len(args) == 0 {
					return errors.New("a title is required (or use --stdin / --file)")
				}
				in.Title = args[0]
				if bodyFile != "" {
					b, err := readFileOrStdin(a, bodyFile)
					if err != nil {
						return err
					}
					in.Body = b
				}
				inputs = []service.CreateTaskInput{in}
			}
			// Flags given alongside --stdin/--file fill in what the input leaves out.
			for i := range inputs {
				if len(args) > 0 && inputs[i].Title == "" {
					inputs[i].Title = args[0]
				}
				if inputs[i].Priority == "" {
					inputs[i].Priority = in.Priority
				}
				if inputs[i].Status == "" {
					inputs[i].Status = in.Status
				}
				if stdin || file != "" {
					inputs[i].Labels = append(inputs[i].Labels, in.Labels...)
				}
			}

			repo, cfg, err := a.currentRepo(ctx)
			if err != nil {
				return err
			}
			svc, _ := a.service(ctx)
			var created []service.Task
			for _, x := range inputs {
				t, err := svc.CreateTask(ctx, repo, cfg, x, actor())
				if err != nil {
					if len(inputs) > 1 {
						return fmt.Errorf("%q: %w (created %d of %d)", x.Title, err, len(created), len(inputs))
					}
					return err
				}
				created = append(created, t)
			}
			if jsonOut {
				if len(created) == 1 && !isArray {
					return output.WriteJSON(a.stdout, created[0])
				}
				return output.WriteJSON(a.stdout, created)
			}
			for _, t := range created {
				fmt.Fprintf(a.stdout, "%s\t%s\n", t.ID, t.Title)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVarP(&in.Body, "body", "b", "", "body (Markdown)")
	f.StringVar(&bodyFile, "body-file", "", "read the body from a file (- for stdin)")
	f.StringSliceVarP(&in.Labels, "label", "l", nil, "label (group:value); repeatable")
	f.StringVarP(&in.Priority, "priority", "p", "", "priority (default: priorities.default in fury.yaml)")
	f.StringVarP(&in.Status, "status", "s", "", "inbox (default) or todo")
	f.BoolVar(&stdin, "stdin", false, "read JSON from stdin")
	f.StringVarP(&file, "file", "f", "", "create from a Markdown file")
	f.BoolVar(&jsonOut, "json", false, "print the created tasks as JSON")
	return cmd
}

func parseCreateJSON(data []byte) ([]service.CreateTaskInput, bool, error) {
	data = bytes.TrimSpace(data)
	dec := func(b []byte, v any) error {
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		return d.Decode(v)
	}
	if len(data) > 0 && data[0] == '[' {
		var list []service.CreateTaskInput
		if err := dec(data, &list); err != nil {
			return nil, true, fmt.Errorf("parse JSON from stdin: %w", err)
		}
		if len(list) == 0 {
			return nil, true, errors.New("stdin holds an empty array")
		}
		return list, true, nil
	}
	var one service.CreateTaskInput
	if err := dec(data, &one); err != nil {
		return nil, false, fmt.Errorf("parse JSON from stdin: %w", err)
	}
	return []service.CreateTaskInput{one}, false, nil
}

// parseTaskMarkdown reads an optional YAML front matter (title, labels,
// priority, status) and the body. Without a title in front matter, the first
// "# heading" becomes the title and is removed from the body.
func parseTaskMarkdown(data []byte) (service.CreateTaskInput, error) {
	var in service.CreateTaskInput
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if strings.HasPrefix(text, "---\n") {
		end := strings.Index(text[4:], "\n---")
		if end < 0 {
			return in, errors.New("front matter is not closed with ---")
		}
		front := text[4 : 4+end]
		rest := text[4+end+4:]
		rest = strings.TrimPrefix(rest, "\n")
		var fm struct {
			Title    string   `yaml:"title"`
			Labels   []string `yaml:"labels"`
			Priority string   `yaml:"priority"`
			Status   string   `yaml:"status"`
		}
		if err := yaml.UnmarshalWithOptions([]byte(front), &fm, yaml.Strict()); err != nil {
			return in, fmt.Errorf("front matter: %w", err)
		}
		in.Title, in.Labels, in.Priority, in.Status = fm.Title, fm.Labels, fm.Priority, fm.Status
		text = rest
	}
	if in.Title == "" {
		lines := strings.Split(text, "\n")
		for i, l := range lines {
			if strings.TrimSpace(l) == "" {
				continue
			}
			if strings.HasPrefix(l, "# ") {
				in.Title = strings.TrimSpace(l[2:])
				text = strings.Join(lines[i+1:], "\n")
			}
			break
		}
	}
	in.Body = strings.TrimSpace(text)
	if in.Body != "" {
		in.Body += "\n"
	}
	return in, nil
}

func readFileOrStdin(a *app, path string) (string, error) {
	if path == "-" {
		b, err := io.ReadAll(a.stdin)
		return string(b), err
	}
	b, err := os.ReadFile(path)
	return string(b), err
}
