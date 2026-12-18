package domain

import "go.yaml.in/yaml/v3"

// Task stores the Markdown body separately from the YAML header.
type Task struct {
	ID         string               `yaml:"id" json:"id"`
	Title      string               `yaml:"title" json:"title"`
	Repository string               `yaml:"repo" json:"repo"`
	Status     string               `yaml:"status" json:"status"`
	Priority   string               `yaml:"priority" json:"priority"`
	Labels     []string             `yaml:"labels,flow" json:"labels"`
	CreatedAt  string               `yaml:"created_at" json:"created_at"`
	UpdatedAt  string               `yaml:"updated_at" json:"updated_at"`
	Extra      map[string]yaml.Node `yaml:",inline" json:"-"`
	Body       string               `yaml:"-" json:"body"`
	Notes      string               `yaml:"-" json:"notes"`
	Revision   string               `yaml:"-" json:"revision"`
}

func (t Task) Closed() bool { return t.Status == "done" || t.Status == "dismissed" }
func (t Task) Path() string {
	folder := "tasks"
	if t.Closed() {
		folder = t.Status
	}
	return folder + "/" + t.ID + ".md"
}
