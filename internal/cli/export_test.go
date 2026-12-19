package cli

import (
	"io"
	"log/slog"
	"strings"

	"github.com/ktsu2i/fury/internal/service"

	"github.com/spf13/cobra"
)

var Listen = &listen
var WebUI = &webUI
var OpenBrowser = &openBrowser
var IsFury = isFury
var BrowserCmd = browserCmd

func WithInput(w io.Writer, r io.Reader) *cobra.Command {
	a := newApp(w, w)
	a.stdin = r
	return newRootCmd(a)
}

var WriteTemplate = &writeTemplate

var ReadGuideConfig = &readGuideConfig

func PaletteOn(w io.Writer) bool { return newPalette(w).on }

func Paint(on bool, s string) []string {
	p := palette{on}
	return []string{p.bold(s), p.dim(s), p.cyan(s), p.yellow(s), p.red(s)}
}

func NewLogHandler(w io.Writer, l slog.Leveler) slog.Handler { return newLogHandler(w, l) }

var Tildify = tildify

func Banner(svc *service.Service) string {
	var b strings.Builder
	writeBanner(&b, palette{}, svc, "", "")
	return b.String()
}
