package cli

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
)

// palette colors text with ANSI escapes when on is set.
type palette struct{ on bool }

// newPalette colors output to w only when w is a terminal, NO_COLOR is unset
// and TERM is not dumb.
func newPalette(w io.Writer) palette {
	f, ok := w.(*os.File)
	if !ok || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return palette{}
	}
	st, err := f.Stat()
	return palette{err == nil && st.Mode()&os.ModeCharDevice != 0}
}

func (p palette) wrap(code, s string) string {
	if !p.on {
		return s
	}
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

func (p palette) bold(s string) string   { return p.wrap("1", s) }
func (p palette) dim(s string) string    { return p.wrap("2", s) }
func (p palette) cyan(s string) string   { return p.wrap("36", s) }
func (p palette) green(s string) string  { return p.wrap("32", s) }
func (p palette) yellow(s string) string { return p.wrap("33", s) }
func (p palette) red(s string) string    { return p.wrap("31", s) }

// logHandler writes slog records as short lines: time, level, message and
// key=value attributes.
type logHandler struct {
	w      io.Writer
	p      palette
	level  slog.Leveler
	mu     *sync.Mutex
	attrs  []slog.Attr
	prefix string // the open groups, joined with dots
}

func newLogHandler(w io.Writer, level slog.Leveler) *logHandler {
	return &logHandler{w: w, p: newPalette(w), level: level, mu: &sync.Mutex{}}
}

func (h *logHandler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= h.level.Level()
}

func (h *logHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString("  " + h.p.dim(r.Time.Format("15:04:05")) + " ")
	level := fmt.Sprintf("%-5s", r.Level)
	switch {
	case r.Level >= slog.LevelError:
		level = h.p.red(level)
	case r.Level >= slog.LevelWarn:
		level = h.p.yellow(level)
	default:
		level = h.p.dim(level)
	}
	b.WriteString(level + " " + r.Message)
	write := func(prefix string, a slog.Attr) {
		v := a.Value.Resolve().String()
		if v == "" || strings.ContainsAny(v, " \"=\n") {
			v = strconv.Quote(v)
		}
		b.WriteString(" " + h.p.dim(prefix+a.Key+"=") + v)
	}
	for _, a := range h.attrs {
		write("", a)
	}
	r.Attrs(func(a slog.Attr) bool { write(h.prefix, a); return true })
	b.WriteString("\n")
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, b.String())
	return err
}

func (h *logHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	c := *h
	c.attrs = append([]slog.Attr(nil), h.attrs...)
	for _, a := range attrs {
		a.Key = h.prefix + a.Key
		c.attrs = append(c.attrs, a)
	}
	return &c
}

func (h *logHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	c := *h
	c.prefix = h.prefix + name + "."
	return &c
}
