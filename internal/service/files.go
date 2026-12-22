package service

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/gofrs/flock"

	"github.com/ktsu2i/fury/internal/config"
	"github.com/ktsu2i/fury/internal/domain"
	"github.com/ktsu2i/fury/internal/query"
)

// File operations that can fail after a successful scan.
var (
	marshalHeader = yaml.MarshalWithOptions
	writeTemp     = (*os.File).Write
	publishNew    = os.Link
)

type Task = domain.Task
type Service struct {
	Dir            string
	common, gitdir string

	// parsed keeps the last scan's files by name, so that a running server opens
	// again only the files that changed. A scan replaces the whole map and never
	// modifies one it has published.
	mu     sync.Mutex
	parsed map[string]parsedFile
}

var Folders = []string{"tasks", "done", "dismissed"}

func Open(dir string) (*Service, error) {
	s := &Service{Dir: dir}
	// Git resolves symlinks and appends a nonempty prefix for subdirectories.
	location, err := s.git("rev-parse", "--show-toplevel", "--show-prefix")
	if err != nil {
		return nil, err
	}
	root, prefix, _ := strings.Cut(location, "\n")
	if prefix != "" {
		return nil, fmt.Errorf("use the repository root %s", root)
	}
	s.Dir = filepath.FromSlash(root)
	s.common, err = s.git("rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil, err
	}
	s.gitdir, err = s.git("rev-parse", "--absolute-git-dir")
	if err != nil {
		return nil, err
	}
	_, err = s.Config()
	return s, err
}

// Config rereads fury.yaml on every call so a running server follows edits
// and pulls without a restart.
func (s *Service) Config() (*config.Config, error) { return config.Load(s.Dir) }

// Reads share the lock so that the Web UI's parallel requests do not queue
// behind one another; writes still exclude everything else.
func (s *Service) lock(shared bool) (func(), error) {
	l := flock.New(filepath.Join(s.common, "fury.lock"))
	take := l.Lock
	if shared {
		take = l.RLock
	}
	if err := take(); err != nil {
		return nil, err
	}
	return func() { _ = l.Unlock() }, nil
}

type document struct {
	Task
	raw      []byte
	marker   string
	comments yaml.CommentMap
}

// headerKeys are the YAML keys Task stores in its own fields. The decoder
// also copies them into the inline Extra map, so parse removes them there.
var headerKeys = func() []string {
	var keys []string
	for field := range reflect.TypeFor[Task]().Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		if name != "" && name != "-" {
			keys = append(keys, name)
		}
	}
	return keys
}()

var delimiter = regexp.MustCompile(`(?m)^---\r?(?:\n|$)`)
var notesLine = regexp.MustCompile(`(?m)^<!-- fury:notes -->\r?(?:\n|$)`)

func parse(data []byte) (document, error) {
	d := document{raw: data, comments: yaml.CommentMap{}}
	matches := delimiter.FindAllIndex(data, 2)
	if len(matches) != 2 || matches[0][0] != 0 {
		return d, errors.New("expected YAML between --- lines")
	}
	if err := yaml.UnmarshalWithOptions(data[matches[0][1]:matches[1][0]], &d.Task, yaml.CommentToMap(d.comments)); err != nil {
		return d, err
	}
	for _, key := range headerKeys {
		delete(d.Extra, key)
	}
	id, err := domain.ParseTaskID(d.ID)
	if err != nil || domain.FormatTaskID(id) != d.ID {
		return d, fmt.Errorf("invalid id %q", d.ID)
	}
	st, err := domain.ParseStatus(d.Status)
	if err != nil || string(st) != d.Status {
		return d, fmt.Errorf("invalid status %q", d.Status)
	}
	if strings.TrimSpace(d.Title) == "" || domain.ParseTime(d.CreatedAt).IsZero() || domain.ParseTime(d.UpdatedAt).IsZero() {
		return d, errors.New("title and RFC3339 created_at and updated_at required")
	}
	d.Body = string(data[matches[1][1]:])
	if i := notesLine.FindStringIndex(d.Body); i != nil {
		d.Body, d.marker, d.Notes = d.Body[:i[0]], d.Body[i[0]:i[1]], d.Body[i[1]:]
	}
	d.Revision = fmt.Sprintf("%x", sha256.Sum256(data))
	return d, nil
}

func (d document) render() ([]byte, error) {
	front, err := marshalHeader(d.Task, yaml.WithComment(d.comments))
	if err != nil {
		return nil, err
	}
	return []byte("---\n" + string(front) + "---\n" + d.Body + d.marker + d.Notes), nil
}

type parsedFile struct {
	document
	info    os.FileInfo
	settled bool
}

// settleTime exceeds the coarsest modification time a file system keeps. A
// file read sooner than that after a change can change again unnoticed.
var settleTime = 3 * time.Second

type loaded struct {
	parsedFile
	readErr, parseErr error
}

func (s *Service) loadFile(name string, entry os.DirEntry, previous map[string]parsedFile) (f loaded) {
	old, ok := previous[name]
	if f.info, f.readErr = entry.Info(); f.readErr != nil {
		return f
	}
	if ok && old.settled && old.info.Size() == f.info.Size() && old.info.ModTime().Equal(f.info.ModTime()) && os.SameFile(old.info, f.info) {
		f.parsedFile = old
		return f
	}
	f.settled = time.Since(f.info.ModTime()) > settleTime
	data, err := os.ReadFile(filepath.Join(s.Dir, name))
	if err != nil {
		f.readErr = err
		return f
	}
	if ok && bytes.Equal(old.raw, data) {
		f.document = old.document
		return f
	}
	f.document, f.parseErr = parse(data)
	return f
}

// More workers only contend for the kernel's file locks.
const loadWorkers = 4

func (s *Service) load(dir string, entries []os.DirEntry, previous map[string]parsedFile) []loaded {
	files := make([]loaded, len(entries))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range loadWorkers {
		wg.Go(func() {
			for i := int(next.Add(1)) - 1; i < len(entries); i = int(next.Add(1)) - 1 {
				files[i] = s.loadFile(dir+"/"+entries[i].Name(), entries[i], previous)
			}
		})
	}
	wg.Wait()
	return files
}

func (s *Service) scan() (map[string]document, []error, error) {
	docs, parsed := map[string]document{}, map[string]parsedFile{}
	s.mu.Lock()
	previous := s.parsed
	s.mu.Unlock()
	var problems []error
	for _, dir := range Folders {
		path := filepath.Join(s.Dir, dir)
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		if !info.IsDir() {
			return nil, nil, fmt.Errorf("expected directory %s", path)
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, nil, err
		}
		var regular []os.DirEntry
		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			name := dir + "/" + entry.Name()
			if !entry.Type().IsRegular() {
				problems = append(problems, fmt.Errorf("%s: expected regular file", name))
				continue
			}
			regular = append(regular, entry)
		}
		for i, f := range s.load(dir, regular, previous) {
			name, d := dir+"/"+regular[i].Name(), f.document
			if f.readErr != nil {
				return nil, nil, f.readErr
			}
			if f.parseErr != nil {
				problems = append(problems, fmt.Errorf("%s: %w", name, f.parseErr))
				continue
			}
			parsed[name] = f.parsedFile
			if _, ok := docs[d.ID]; ok {
				problems = append(problems, fmt.Errorf("%s: duplicate %s", name, d.ID))
			}
			if d.Path() != name {
				problems = append(problems, fmt.Errorf("%s: expected %s", name, d.Path()))
			}
			docs[d.ID] = d
		}
	}
	s.mu.Lock()
	s.parsed = parsed
	s.mu.Unlock()
	return docs, problems, nil
}

type Filter struct {
	Repo, Query, Sort, File string
	Any                     bool
	Limit                   int
}

// List skips the files scan cannot trust and returns their problems as
// warnings, so one broken file does not hide every other task.
func (s *Service) List(f Filter) ([]Task, []string, error) {
	q, err := query.Parse(f.Query)
	if err != nil {
		return nil, nil, err
	}
	match, err := q.Compile(time.Now(), f.Any)
	if err != nil {
		return nil, nil, err
	}
	order := cmp.Or(f.Sort, q.Sort(), "updated")
	if !slices.Contains([]string{"created", "updated", "priority"}, order) || f.Limit < 0 {
		return nil, nil, errors.New("invalid sort or limit")
	}
	cfg, err := s.Config()
	if err != nil {
		return nil, nil, err
	}
	unlock, err := s.lock(true)
	if err != nil {
		return nil, nil, err
	}
	defer unlock()
	docs, problems, err := s.scan()
	if err != nil {
		return nil, nil, err
	}
	warnings := []string{}
	for _, p := range problems {
		warnings = append(warnings, p.Error())
	}
	result := []Task{}
	for _, d := range docs {
		if (f.Repo == "" || strings.EqualFold(f.Repo, d.Repository)) && match(d.Task) && (f.File == "" || strings.Contains(d.Body+d.Notes, f.File)) {
			result = append(result, d.Task)
		}
	}
	slices.SortFunc(result, func(a, b Task) int {
		if order == "priority" {
			priorities := cfg.Priorities.Values
			if c := cmp.Compare(slices.Index(priorities, a.Priority), slices.Index(priorities, b.Priority)); c != 0 {
				return c
			}
		}
		x, y := a.UpdatedAt, b.UpdatedAt
		if order == "created" {
			x, y = a.CreatedAt, b.CreatedAt
		}
		if c := domain.ParseTime(y).Compare(domain.ParseTime(x)); c != 0 {
			return c
		}
		return cmp.Or(cmp.Compare(len(b.ID), len(a.ID)), strings.Compare(b.ID, a.ID))
	})
	if f.Limit > 0 && len(result) > f.Limit {
		result = result[:f.Limit]
	}
	return result, warnings, nil
}

// Get reads the files named for id before falling back to a full scan, so
// that showing one task does not parse every other. It looks in the folders
// from last to first because scan keeps the last of duplicate IDs.
func (s *Service) Get(id string) (Task, error) {
	n, err := domain.ParseTaskID(id)
	if err != nil {
		return Task{}, invalid(err)
	}
	if domain.FormatTaskID(n) != id {
		return Task{}, notFound(fmt.Errorf("%s not found", id))
	}
	unlock, err := s.lock(true)
	if err != nil {
		return Task{}, err
	}
	defer unlock()
	for _, dir := range slices.Backward(Folders) {
		path := filepath.Join(s.Dir, dir, id+".md")
		if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return Task{}, err
		}
		if d, err := parse(data); err == nil && d.ID == id {
			return d.Task, nil
		}
	}
	docs, _, err := s.scan()
	if err != nil {
		return Task{}, err
	}
	if d, ok := docs[id]; ok {
		return d.Task, nil
	}
	return Task{}, notFound(fmt.Errorf("%s not found", id))
}

// For new files link publishes a fully written inode without replacing a
// competing creator. For edits recheck the original immediately before rename.
func save(path string, old, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".fury-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = writeTemp(tmp, data)
	if e := tmp.Close(); err != nil || e != nil {
		return errors.Join(err, e)
	}
	if old == nil {
		return publishNew(tmp.Name(), path)
	}
	if err := unchanged(path, old); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func unchanged(path string, old []byte) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(old, b) {
		return conflict(fmt.Errorf("%s changed externally, reload first", path))
	}
	return nil
}
