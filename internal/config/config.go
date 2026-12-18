// Package config loads and validates fury.yaml and detects the repository.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/goccy/go-yaml"

	"github.com/ktsu2i/fury/internal/query"
)

// FileName is the config file. One fury.yaml, kept in the directory that
// fury init registered (typically a repository for task management), applies
// to every repository.
const FileName = "fury.yaml"

// Config is the content of fury.yaml.
type Config struct {
	Repos      []Repo       `yaml:"-"`
	Labels     []LabelGroup `yaml:"-"`
	Priorities Priorities   `yaml:"priorities"`
	Views      []View       `yaml:"views"`
	PRSync     PRSync       `yaml:"pr_sync"`
	Template   string       `yaml:"template"`
}

// LabelGroup is one group of labels, written in tasks as group:value.
type LabelGroup struct {
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Single      bool         `json:"single"`
	Values      []LabelValue `json:"values"`
}

// LabelValue is one allowed value of a label group.
type LabelValue struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Priorities lists the priority levels, highest first.
type Priorities struct {
	Values  []string `yaml:"values" json:"values"`
	Default string   `yaml:"default" json:"default"`
}

// View is a saved query shown in the Web UI sidebar.
type View struct {
	Name  string `yaml:"name" json:"name"`
	Query string `yaml:"query" json:"query"`
}

// PRSync configures periodic PR synchronization in fury browser.
type PRSync struct {
	Interval time.Duration `yaml:"interval"`
}

// Default returns the config used when fury.yaml has no value for a key.
func Default() *Config {
	return &Config{
		Priorities: Priorities{Values: []string{"high", "medium", "low"}, Default: "medium"},
		PRSync:     PRSync{Interval: DefaultPRSyncInterval},
	}
}

// raw mirrors the YAML layout. labels is a mapping, so it is decoded as an
// ordered MapSlice to keep the order the user wrote.
type raw struct {
	Repos      []string      `yaml:"repos"`
	Labels     yaml.MapSlice `yaml:"labels"`
	Priorities *Priorities   `yaml:"priorities"`
	Views      []View        `yaml:"views"`
	PRSync     *struct {
		Interval string `yaml:"interval"`
	} `yaml:"pr_sync"`
	Template string `yaml:"template"`
}

type rawGroup struct {
	Description string `yaml:"description"`
	Single      bool   `yaml:"single"`
	Values      []any  `yaml:"values"`
}

// Parse parses and validates fury.yaml content.
func Parse(data []byte) (*Config, error) {
	var r raw
	if err := yaml.UnmarshalWithOptions(data, &r, yaml.Strict()); err != nil {
		return nil, fmt.Errorf("%s: %w", FileName, err)
	}
	c := Default()
	seenRepo := map[string]bool{}
	for _, ref := range r.Repos {
		repo, err := ParseRepoRef(ref)
		if err != nil {
			return nil, fmt.Errorf("%s: repos: %w", FileName, err)
		}
		if seenRepo[repo.RemoteURL] {
			return nil, fmt.Errorf("%s: repos: duplicate repository %q", FileName, ref)
		}
		seenRepo[repo.RemoteURL] = true
		c.Repos = append(c.Repos, repo)
	}
	for _, item := range r.Labels {
		name, ok := item.Key.(string)
		if !ok {
			return nil, fmt.Errorf("%s: labels: group name must be a string", FileName)
		}
		b, _ := yaml.Marshal(item.Value) // re-encoding a decoded value cannot fail
		var g rawGroup
		if err := yaml.UnmarshalWithOptions(b, &g, yaml.Strict()); err != nil {
			return nil, fmt.Errorf("%s: labels.%s: %w", FileName, name, err)
		}
		group := LabelGroup{Name: name, Description: g.Description, Single: g.Single}
		for _, v := range g.Values {
			switch v := v.(type) {
			case string:
				group.Values = append(group.Values, LabelValue{Name: v})
			case map[string]any:
				lv := LabelValue{}
				for k, x := range v {
					s, _ := x.(string)
					switch k {
					case "name":
						lv.Name = s
					case "description":
						lv.Description = s
					default:
						return nil, fmt.Errorf("%s: labels.%s.values: unknown key %q", FileName, name, k)
					}
				}
				group.Values = append(group.Values, lv)
			default:
				return nil, fmt.Errorf("%s: labels.%s.values: each value must be a string or {name, description}", FileName, name)
			}
		}
		c.Labels = append(c.Labels, group)
	}
	if r.Priorities != nil {
		if len(r.Priorities.Values) > 0 {
			c.Priorities.Values = r.Priorities.Values
			if r.Priorities.Default == "" {
				c.Priorities.Default = r.Priorities.Values[len(r.Priorities.Values)/2]
			}
		}
		if r.Priorities.Default != "" {
			c.Priorities.Default = r.Priorities.Default
		}
	}
	c.Views = r.Views
	if r.PRSync != nil && r.PRSync.Interval != "" {
		d, err := time.ParseDuration(r.PRSync.Interval)
		if err != nil {
			return nil, fmt.Errorf("%s: pr_sync.interval: %w", FileName, err)
		}
		c.PRSync.Interval = d
	}
	c.Template = r.Template
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*$`)

// Validate checks the whole config and reports every problem at once.
func (c *Config) Validate() error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(FileName+": "+format, a...)) }

	groups := map[string]bool{}
	for _, g := range c.Labels {
		if !namePattern.MatchString(g.Name) {
			add("labels: group %q must be lower case letters, digits, '-', '_' or '.'", g.Name)
		}
		if groups[g.Name] {
			add("labels: duplicate group %q", g.Name)
		}
		groups[g.Name] = true
		if len(g.Values) == 0 {
			add("labels.%s: values must not be empty", g.Name)
		}
		seen := map[string]bool{}
		for _, v := range g.Values {
			if !namePattern.MatchString(v.Name) {
				add("labels.%s: value %q must be lower case letters, digits, '-', '_' or '.'", g.Name, v.Name)
			}
			if seen[v.Name] {
				add("labels.%s: duplicate value %q", g.Name, v.Name)
			}
			seen[v.Name] = true
		}
	}

	if len(c.Priorities.Values) == 0 {
		add("priorities.values must not be empty")
	}
	seen := map[string]bool{}
	for _, p := range c.Priorities.Values {
		if !namePattern.MatchString(p) {
			add("priorities: value %q must be lower case letters, digits, '-', '_' or '.'", p)
		}
		if seen[p] {
			add("priorities: duplicate value %q", p)
		}
		seen[p] = true
	}
	if !seen[c.Priorities.Default] {
		add("priorities.default %q is not one of priorities.values", c.Priorities.Default)
	}

	for i, v := range c.Views {
		if strings.TrimSpace(v.Name) == "" {
			add("views[%d]: name is required", i)
		}
		if strings.TrimSpace(v.Query) == "" {
			add("views[%d]: query is required", i)
		} else if _, err := query.Parse(v.Query); err != nil {
			add("views[%d] (%s): %v", i, v.Name, err)
		}
	}

	if c.PRSync.Interval < MinPRSyncInterval || c.PRSync.Interval > MaxPRSyncInterval {
		add("pr_sync.interval must be between %s and %s, got %s", MinPRSyncInterval, MaxPRSyncInterval, c.PRSync.Interval)
	}
	return errors.Join(errs...)
}

// Load reads fury.yaml from dir. A missing file yields the defaults.
func Load(dir string) (*Config, error) {
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// LabelGroup returns the group with the given name.
func (c *Config) LabelGroup(name string) (LabelGroup, bool) {
	for _, g := range c.Labels {
		if g.Name == name {
			return g, true
		}
	}
	return LabelGroup{}, false
}

// CheckLabel reports whether group:value is defined in the config.
func (c *Config) CheckLabel(group, value string) error {
	g, ok := c.LabelGroup(group)
	if !ok {
		return fmt.Errorf("label group %q is not defined in %s", group, FileName)
	}
	for _, v := range g.Values {
		if v.Name == value {
			return nil
		}
	}
	return fmt.Errorf("label %s:%s is not defined in %s", group, value, FileName)
}

// HasPriority reports whether p is a configured priority.
func (c *Config) HasPriority(p string) bool {
	return slices.Contains(c.Priorities.Values, p)
}
