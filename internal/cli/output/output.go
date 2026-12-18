// Package output renders tasks and other records in fury's output formats:
// text for people, compact (one line per record) for Agents, JSON, and Markdown.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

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

		labels := strings.Join(t.Labels, ",")
		if labels == "" {
			labels = "-"
		}
		if showRepo {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", t.ID, t.Repository, t.Status, t.Priority, labels, t.Title)
		} else {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", t.ID, t.Status, t.Priority, labels, t.Title)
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
	return b.String()
}
