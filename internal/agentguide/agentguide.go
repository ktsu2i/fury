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
func Guide(repo string, cfg *config.Config) (string, error) {
	if repo == "" {
		repo = "（リポジトリの外。--repo owner/name で指定できます）"
	}
	var labels strings.Builder
	if len(cfg.Labels) == 0 {
		labels.WriteString("（定義なし）\n")
	}
	for _, g := range cfg.Labels {
		fmt.Fprintf(&labels, "- **%s**", g.Name)
		if g.Description != "" {
			fmt.Fprintf(&labels, " %s", g.Description)
		}
		if g.Single {
			labels.WriteString("（1つだけ）")
		}
		labels.WriteString("\n")
		for _, v := range g.Values {
			fmt.Fprintf(&labels, "  - `%s:%s` %s\n", g.Name, v.Name, v.Description)
		}
	}
	var b strings.Builder
	err := guideTmpl.Execute(&b, map[string]string{
		"Repository":      repo,
		"Labels":          strings.TrimRight(labels.String(), "\n"),
		"Priorities":      strings.Join(cfg.Priorities.Values, " > "),
		"DefaultPriority": cfg.Priorities.Default,
	})
	return b.String(), err
}

// Prompt is what a cloud session gets to implement a task.
func Prompt(t service.Task) string {
	var b strings.Builder
	fmt.Fprintf(&b, "あなたは %s のタスク %s を実装します。\n\n", t.Repository, t.ID)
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
		b.WriteString("## これまでのメモ\n\n")
		for _, n := range t.Notes {
			who := ""
			if n.Author != "" {
				who = "（" + n.Author + "）"
			}
			fmt.Fprintf(&b, "- %s%s\n", strings.ReplaceAll(strings.TrimSpace(n.Body), "\n", "\n  "), who)
		}
		b.WriteString("\n")
	}
	b.WriteString("## 進め方\n\n")
	branch := service.BranchName(t.Number, t.Title)
	if t.Run != nil && t.Run.Branch != "" {
		branch = t.Run.Branch
	}
	fmt.Fprintf(&b, "1. ブランチ `%s` を作って作業する\n", branch)
	b.WriteString("2. 変更に見合うテストを書き、既存のテストとリンターが通ることを確かめる\n")
	fmt.Fprintf(&b, "3. PRを出す。PRの本文の最後に次の行を入れる（タスクとPRを紐付けるため）\n\n   Task-ID: %s\n\n", t.ID)
	b.WriteString("4. タスクの範囲を超える変更は入れない。範囲外の問題を見つけたら、PRの本文に書く\n")
	return b.String()
}
