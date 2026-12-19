package cli_test

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ktsu2i/fury/internal/cli"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPalette(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	assert.False(t, cli.PaletteOn(&bytes.Buffer{}), "a buffer is not a terminal")

	tty, err := os.Open(os.DevNull) // a character device, like a terminal
	require.NoError(t, err)
	defer func() { _ = tty.Close() }()
	assert.True(t, cli.PaletteOn(tty), "a character device")

	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	require.NoError(t, err)
	assert.False(t, cli.PaletteOn(file), "a regular file")
	require.NoError(t, file.Close())
	assert.False(t, cli.PaletteOn(file), "a closed file cannot be checked")

	t.Setenv("TERM", "dumb")
	assert.False(t, cli.PaletteOn(tty), "TERM=dumb")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "1")
	assert.False(t, cli.PaletteOn(tty), "NO_COLOR")

	assert.Equal(t, []string{"x", "x", "x", "x", "x", "x"}, cli.Paint(false, "x"))
	assert.Equal(t, []string{
		"\x1b[1mx\x1b[0m", "\x1b[2mx\x1b[0m", "\x1b[36mx\x1b[0m",
		"\x1b[32mx\x1b[0m", "\x1b[33mx\x1b[0m", "\x1b[31mx\x1b[0m",
	}, cli.Paint(true, "x"))
}

// failingWriter rejects every write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestLogHandler(t *testing.T) {
	var out bytes.Buffer
	h := cli.NewLogHandler(&out, slog.LevelWarn)
	ctx := t.Context()
	assert.False(t, h.Enabled(ctx, slog.LevelInfo), "below the level")
	assert.True(t, h.Enabled(ctx, slog.LevelWarn), "at the level")

	at := time.Date(2026, 12, 19, 15, 4, 5, 0, time.Local)
	record := func(l slog.Level, msg string, attrs ...slog.Attr) slog.Record {
		r := slog.NewRecord(at, l, msg, 0)
		r.AddAttrs(attrs...)
		return r
	}
	log := h.WithAttrs([]slog.Attr{slog.String("port", "4747")}).WithGroup("").WithGroup("watch")
	require.NoError(t, log.Handle(ctx, record(slog.LevelWarn, "watch", slog.String("error", "too many files"))))
	require.NoError(t, log.WithAttrs([]slog.Attr{slog.String("path", "")}).Handle(ctx, record(slog.LevelError, "stop")))
	require.NoError(t, h.Handle(ctx, record(slog.LevelInfo, "ready", slog.Int("tasks", 3))))
	assert.Equal(t, `  15:04:05 WARN  watch port=4747 watch.error="too many files"
  15:04:05 ERROR stop port=4747 watch.path=""
  15:04:05 INFO  ready tasks=3
`, out.String())

	err := cli.NewLogHandler(failingWriter{}, slog.LevelWarn).Handle(ctx, record(slog.LevelWarn, "x"))
	assert.Error(t, err, "a failed write is returned")
}

func TestTildify(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	assert.Equal(t, filepath.Join("~", "notes"), cli.Tildify(filepath.Join(home, "notes")))
	assert.Equal(t, "/elsewhere", cli.Tildify("/elsewhere"))
}
