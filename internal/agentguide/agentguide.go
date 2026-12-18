// Package agentguide renders the Markdown that fury agent-guide prints and
// the prompt that fury task view --for-agent hands to a cloud session.
package agentguide

import (
	_ "embed"
	"fmt"
	"strings"
	"text/template"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/service"
)

//go:embed guide.md
var guideSrc string

var guideTmpl = template.Must(template.New("guide").Parse(guideSrc))

// Guide renders the guide for a repository ("" when outside one).
func Guide(repo string, cfg *config.Config) string {
	if repo == "" {
		repo = "(outside a repository; choose one with --repo owner/name)"
	}
	var labels strings.Builder
	if len(cfg.Labels) == 0 {
		labels.WriteString("(none defined)\n")
	}
	for _, g := range cfg.Labels {
		fmt.Fprintf(&labels, "- **%s**", g.Name)
		if g.Description != "" {
			fmt.Fprintf(&labels, " %s", g.Description)
		}
		if g.Single {
			labels.WriteString(" (single)")
		}
		labels.WriteString("\n")
		for _, v := range g.Values {
			fmt.Fprintf(&labels, "  - `%s:%s` %s\n", g.Name, v.Name, v.Description)
		}
	}
	var b strings.Builder
	// A parsed template over a map of strings cannot fail to execute.
	_ = guideTmpl.Execute(&b, map[string]string{
		"Repository":      repo,
		"Labels":          strings.TrimRight(labels.String(), "\n"),
		"Priorities":      strings.Join(cfg.Priorities.Values, " > "),
		"DefaultPriority": cfg.Priorities.Default,
	})
	return b.String()
}

// Prompt is what a cloud session gets to implement a task.
func Prompt(t service.Task) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are implementing task %s of %s.\n\n", t.ID, t.Repository)
	fmt.Fprintf(&b, "# %s\n\n", t.Title)
	meta := []string{"Priority: " + t.Priority}
	if len(t.Labels) > 0 {
		meta = append(meta, "Labels: "+strings.Join(t.Labels, ", "))
	}
	fmt.Fprintf(&b, "%s\n\n", strings.Join(meta, " · "))
	if body := strings.TrimSpace(t.Body); body != "" {
		fmt.Fprintf(&b, "%s\n\n", body)
	}
	if len(t.Notes) > 0 {
		b.WriteString("## Notes so far\n\n")
		for _, n := range t.Notes {
			who := ""
			if n.Author != "" {
				who = " (" + n.Author + ")"
			}
			fmt.Fprintf(&b, "- %s%s\n", strings.ReplaceAll(strings.TrimSpace(n.Body), "\n", "\n  "), who)
		}
		b.WriteString("\n")
	}
	b.WriteString("## How to work\n\n")
	branch := service.BranchName(t.Number, t.Title)
	if t.Run != nil && t.Run.Branch != "" {
		branch = t.Run.Branch
	}
	fmt.Fprintf(&b, "1. Work on a new branch named `%s`.\n", branch)
	b.WriteString("2. Add tests that fit the change, and make sure the existing tests and linters pass.\n")
	fmt.Fprintf(&b, "3. Open a pull request. End its body with this line, which links the PR to the task:\n\n   Task-ID: %s\n\n", t.ID)
	b.WriteString("4. Keep to the task. Note problems outside its scope in the PR body instead of fixing them.\n")
	return b.String()
}
