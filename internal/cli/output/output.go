// Package output renders tasks and other records in fury's output formats:
// text for people, compact (one line per record) for Agents, JSON, and Markdown.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/service"
)

// Format is an output format.
type Format string

const (
	Text    Format = "text"
	Compact Format = "compact"
	JSON    Format = "json"
	MD      Format = "md"
)

// Flags adds --json, --compact and --md to cmd and returns a getter for the
// chosen format.
func Flags(cmd *cobra.Command) func() Format {
	var j, c, m bool
	cmd.Flags().BoolVar(&j, "json", false, "output JSON")
	cmd.Flags().BoolVar(&c, "compact", false, "one short line per record (for Agents)")
	cmd.Flags().BoolVar(&m, "md", false, "output Markdown")
	cmd.MarkFlagsMutuallyExclusive("json", "compact", "md")
	return func() Format {
		switch {
		case j:
			return JSON
		case c:
			return Compact
		case m:
			return MD
		}
		return Text
	}
}

// WriteJSON writes v as indented JSON.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// Tasks writes a task list. showRepo adds the repository column.
func Tasks(w io.Writer, f Format, ts []service.Task, showRepo bool) error {
	switch f {
	case JSON:
		return WriteJSON(w, ts)
	case Compact:
		for _, t := range ts {
			fmt.Fprintln(w, CompactTask(t, showRepo))
		}
		return nil
	case MD:
		for _, t := range ts {
			meta := []string{t.Status, t.Priority}
			if showRepo {
				meta = append([]string{t.Repository}, meta...)
			}
			meta = append(meta, t.Labels...)
			fmt.Fprintf(w, "- **%s** %s — %s\n", t.ID, t.Title, strings.Join(meta, ", "))
		}
		return nil
	}
	if len(ts) == 0 {
		fmt.Fprintln(w, "No matching tasks")
		return nil
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	head := "ID\tSTATUS\tPRIORITY\tLABELS\tTITLE"
	if showRepo {
		head = "ID\tREPOSITORY\tSTATUS\tPRIORITY\tLABELS\tTITLE"
	}
	fmt.Fprintln(tw, head)
	for _, t := range ts {
		mark := ""
		if t.Unseen {
			mark = "• "
		}
		if t.Stalled {
			mark += "⚠ "
		}
		labels := strings.Join(t.Labels, ",")
		if labels == "" {
			labels = "-"
		}
		if showRepo {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s%s\n", t.ID, t.Repository, t.Status, t.Priority, labels, mark, t.Title)
		} else {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s%s\n", t.ID, t.Status, t.Priority, labels, mark, t.Title)
		}
	}
	return tw.Flush()
}

// CompactTask is one task on one line: TASK-142 todo/high Title (type:bug).
func CompactTask(t service.Task, showRepo bool) string {
	var b strings.Builder
	b.WriteString(t.ID)
	if showRepo {
		b.WriteString(" " + t.Repository)
	}
	b.WriteString(" " + t.Status + "/" + t.Priority + " " + t.Title)
	if len(t.Labels) > 0 {
		b.WriteString(" (" + strings.Join(t.Labels, ", ") + ")")
	}
	if t.Stalled {
		b.WriteString(" [stalled]")
	}
	return b.String()
}

// Task writes one task in full.
func Task(w io.Writer, f Format, t service.Task) error {
	switch f {
	case JSON:
		return WriteJSON(w, t)
	case Compact:
		fmt.Fprintln(w, CompactTask(t, true))
		return nil
	case MD:
		fmt.Fprint(w, TaskMarkdown(t))
		return nil
	}
	fmt.Fprintf(w, "%s  %s\n", t.ID, t.Title)
	meta := []string{t.Repository, t.Status, t.Priority}
	meta = append(meta, t.Labels...)
	fmt.Fprintln(w, strings.Join(meta, " · "))
	fmt.Fprintf(w, "Created %s · Updated %s\n", LocalTime(t.CreatedAt), LocalTime(t.UpdatedAt))
	if t.Run != nil {
		fmt.Fprintf(w, "Run #%d %s · %s · %s", t.Run.ID, t.Run.State, t.Run.Agent, t.Run.Branch)
		if t.Run.SessionURL != "" {
			fmt.Fprintf(w, " · %s", t.Run.SessionURL)
		}
		fmt.Fprintln(w)
	}
	for _, pr := range t.PullRequests {
		fmt.Fprintf(w, "PR #%d %s (%s) %s\n", pr.Number, pr.Title, pr.State, pr.URL)
	}
	if strings.TrimSpace(t.Body) != "" {
		fmt.Fprintln(w)
		fmt.Fprintln(w, strings.TrimRight(t.Body, "\n"))
	}
	if len(t.Notes) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Notes")
		for _, n := range t.Notes {
			who := ""
			if n.Author != "" {
				who = " " + n.Author
			}
			fmt.Fprintf(w, "  %s%s\n", LocalTime(n.CreatedAt), who)
			for _, l := range strings.Split(strings.TrimRight(n.Body, "\n"), "\n") {
				fmt.Fprintf(w, "    %s\n", l)
			}
		}
	}
	return nil
}

// TaskMarkdown renders a task as a Markdown document.
func TaskMarkdown(t service.Task) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s\n\n", t.ID, t.Title)
	fmt.Fprintf(&b, "- Repository: %s\n- Status: %s\n- Priority: %s\n", t.Repository, t.Status, t.Priority)
	if len(t.Labels) > 0 {
		fmt.Fprintf(&b, "- Labels: %s\n", strings.Join(t.Labels, ", "))
	}
	for _, pr := range t.PullRequests {
		fmt.Fprintf(&b, "- PR: [#%d %s](%s) (%s)\n", pr.Number, pr.Title, pr.URL, pr.State)
	}
	if strings.TrimSpace(t.Body) != "" {
		fmt.Fprintf(&b, "\n%s\n", strings.TrimRight(t.Body, "\n"))
	}
	if len(t.Notes) > 0 {
		b.WriteString("\n## Notes\n")
		for _, n := range t.Notes {
			who := ""
			if n.Author != "" {
				who = " (" + n.Author + ")"
			}
			fmt.Fprintf(&b, "\n### %s%s\n\n%s\n", LocalTime(n.CreatedAt), who, strings.TrimRight(n.Body, "\n"))
		}
	}
	return b.String()
}

// LocalTime shows a stored time in the local zone.
func LocalTime(s string) string {
	t := domain.ParseTime(s)
	if t.IsZero() {
		return "-"
	}
	return t.In(time.Local).Format("2006-01-02 15:04")
}
