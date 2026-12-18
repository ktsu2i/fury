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

	"github.com/ktsu2i/fury/internal/service"
)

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
			Repo     string   `yaml:"repo"`
			Title    string   `yaml:"title"`
			Labels   []string `yaml:"labels"`
			Priority string   `yaml:"priority"`
			Status   string   `yaml:"status"`
		}
		if err := yaml.UnmarshalWithOptions([]byte(front), &fm, yaml.Strict()); err != nil {
			return in, fmt.Errorf("front matter: %w", err)
		}
		in.Repo = fm.Repo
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
