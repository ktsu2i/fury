package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/cli/output"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/query"
	"github.com/ktsu2i/fury/internal/service"
)

func newTaskCmd(a *app) *cobra.Command {
	c := &cobra.Command{Use: "task", Short: "Manage Markdown tasks", GroupID: groupTask}
	c.AddCommand(newList(a), newCreate(a), newEdit(a, false), newEdit(a, true), newView(a))
	return c
}

func newList(a *app) *cobra.Command {
	var f service.Filter
	var status string
	var all bool
	c := &cobra.Command{Use: "list", Short: "Search open tasks (is:open,closed includes archived tasks)", Args: cobra.NoArgs}
	flags := c.Flags()
	flags.StringVarP(&f.Query, "query", "q", "", "words, quoted phrases and filters such as status:todo -type:bug updated:<3d")
	flags.StringVarP(&status, "status", "s", "", "comma-separated statuses")
	flags.StringVar(&f.Sort, "sort", "", "created, updated or priority")
	flags.IntVar(&f.Limit, "limit", 0, "maximum results (0 for all)")
	flags.BoolVar(&f.Any, "any", false, "match any positive word")
	flags.StringVar(&f.File, "file", "", "path mentioned in body or notes")
	flags.BoolVar(&all, "all-repos", false, "include every repository")
	format := output.Flags(c)
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		svc, err := a.service(cmd.Context())
		if err != nil {
			return err
		}
		if status != "" {
			f.Query += " status:" + status
		}
		q, err := query.Parse(f.Query)
		if err != nil {
			return err
		}
		if !q.HasKey("repo") || a.repoFlag != "" {
			f.Repo, err = a.scope(cmd, all)
			if err != nil {
				return err
			}
		}
		items, warnings, err := svc.List(f)
		if err != nil {
			return err
		}
		a.warn(warnings)
		return output.Tasks(a.stdout, format(), items, f.Repo == "")
	}
	return c
}

func newView(a *app) *cobra.Command {
	c := &cobra.Command{Use: "view ID", Short: "Read one task and its notes", Args: cobra.ExactArgs(1)}
	format := output.Flags(c)
	c.RunE = func(cmd *cobra.Command, args []string) error {
		svc, err := a.service(cmd.Context())
		if err != nil {
			return err
		}
		id, err := domain.ParseTaskID(args[0])
		if err != nil {
			return err
		}
		repo, err := a.flagRepo()
		if err != nil {
			return err
		}
		items, warnings, err := svc.List(service.Filter{Query: "id:" + domain.FormatTaskID(id), Repo: repo})
		if err != nil {
			return err
		}
		a.warn(warnings)
		if len(items) == 0 {
			return errors.New("task not found")
		}
		t := items[0]
		switch format() {
		case output.JSON:
			return output.WriteJSON(a.stdout, t)
		case output.Compact:
			return output.Tasks(a.stdout, output.Compact, items, true)
		case output.MD:
			fmt.Fprint(a.stdout, "# ")
		}
		fmt.Fprintf(a.stdout, "%s  %s\n%s · %s · %s · %s\nCreated %s · Updated %s\n\n%s\n", t.ID, t.Title, t.Repository, output.Status(t), t.Priority, strings.Join(t.Labels, ", "), t.CreatedAt, t.UpdatedAt, t.Body)
		if t.Notes != "" {
			fmt.Fprintln(a.stdout, "## Notes\n\n"+t.Notes)
		}
		return nil
	}
	return c
}

func newCreate(a *app) *cobra.Command {
	c := &cobra.Command{Use: "create [title]", Short: "Create a task from a title, Markdown or stdin", Args: cobra.MaximumNArgs(1)}
	var in service.CreateTaskInput
	var file, bodyFile string
	var stdin bool
	f := c.Flags()
	f.StringVarP(&in.Body, "body", "b", "", "Markdown body")
	f.StringVar(&bodyFile, "body-file", "", "read body from file or -")
	f.StringVarP(&in.Priority, "priority", "p", "", "priority")
	f.StringVarP(&in.Status, "status", "s", "", "inbox or todo")
	f.StringSliceVarP(&in.Labels, "label", "l", nil, "group:value (repeatable)")
	f.StringVarP(&file, "file", "f", "", "Markdown file or -")
	f.BoolVar(&stdin, "stdin", false, "read JSON or Markdown from stdin")
	c.MarkFlagsMutuallyExclusive("body", "body-file", "file", "stdin")
	format := output.Flags(c)
	c.RunE = func(cmd *cobra.Command, args []string) error {
		repo, err := a.scope(cmd, false)
		if err != nil {
			return err
		}
		if len(args) > 0 {
			if file != "" || stdin {
				return errors.New("choose a title or an input document")
			}
			in.Title = args[0]
		}
		if bodyFile != "" {
			in.Body, err = readFileOrStdin(a, bodyFile)
			if err != nil {
				return err
			}
		}
		inputs := []service.CreateTaskInput{in}
		array := false
		if stdin {
			file = "-"
		}
		if file != "" {
			text, e := readFileOrStdin(a, file)
			if e != nil {
				return e
			}
			if stdin && strings.HasPrefix(strings.TrimSpace(text), "{") || stdin && strings.HasPrefix(strings.TrimSpace(text), "[") {
				inputs, array, err = parseCreateJSON([]byte(text))
			} else {
				inputs[0], err = parseTaskMarkdown([]byte(text))
			}
			if err != nil {
				return err
			}
		}
		var created []service.Task
		for _, item := range inputs {
			if item.Repo == "" || a.repoFlag != "" {
				item.Repo = repo
			}
			if item.Priority == "" {
				item.Priority = in.Priority
			}
			if item.Status == "" {
				item.Status = in.Status
			}
			if len(item.Labels) == 0 {
				item.Labels = in.Labels
			}
			t, err := a.svc.Create(item)
			if err != nil {
				return fmt.Errorf("created %d before failure: %w", len(created), err)
			}
			created = append(created, t)
		}
		if format() == output.JSON && !array {
			return output.WriteJSON(a.stdout, created[0])
		}
		return output.Tasks(a.stdout, format(), created, true)
	}
	return c
}

func newEdit(a *app, note bool) *cobra.Command {
	c := &cobra.Command{Use: "edit ID [ID...]", Short: "Edit a task or change status for multiple tasks", Args: cobra.MinimumNArgs(1)}
	var e service.Edit
	var title, body, path string
	f := c.Flags()
	f.StringVar(&path, "body-file", "", "read text from file or -")
	if note {
		c.Use = "append ID [note]"
		c.Short = "Append a Markdown note"
		c.Args = cobra.RangeArgs(1, 2)
		f.StringVar(&e.Author, "author", "", "name to show in the note heading")
	} else {
		f.StringVar(&title, "title", "", "new title")
		f.StringVarP(&body, "body", "b", "", "new Markdown body")
		c.MarkFlagsMutuallyExclusive("body", "body-file")
		f.StringVarP(&e.Status, "status", "s", "", "inbox, todo, in-progress, in-review, done or dismissed")
		f.StringVarP(&e.Priority, "priority", "p", "", "new priority")
		f.StringSliceVar(&e.Add, "add-label", nil, "label to add")
		f.StringSliceVar(&e.Remove, "remove-label", nil, "label to remove")
	}
	format := output.Flags(c)
	c.RunE = func(cmd *cobra.Command, args []string) error {
		svc, err := a.service(cmd.Context())
		if err != nil {
			return err
		}
		e.IDs = args
		if e.Repo, err = a.flagRepo(); err != nil {
			return err
		}
		if path != "" {
			body, err = readFileOrStdin(a, path)
			if err != nil {
				return err
			}
		}
		if note {
			if len(args) == 2 {
				if path != "" {
					return errors.New("choose note or --body-file")
				}
				body = args[1]
			}
			if strings.TrimSpace(body) == "" {
				return errors.New("note required")
			}
			e.IDs = args[:1]
			e.Note = body
		} else {
			if f.Changed("title") {
				e.Title = &title
			}
			if f.Changed("body") || path != "" {
				e.Body = &body
			}
			if e.Title == nil && e.Body == nil && e.Status == "" && e.Priority == "" && len(e.Add)+len(e.Remove) == 0 {
				return errors.New("specify an edit")
			}
		}
		items, err := svc.Edit(e)
		if err != nil {
			return err
		}
		if format() == output.JSON && len(items) == 1 {
			return output.WriteJSON(a.stdout, items[0])
		}
		return output.Tasks(a.stdout, format(), items, true)
	}
	return c
}
