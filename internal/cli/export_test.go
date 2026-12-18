package cli

import (
	"context"
	"io"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/service"
)

// Hooks the external tests replace.
var (
	Listen      = &listen
	WebUI       = &webUI
	OpenBrowser = &openBrowser
	CreateTemp  = &createTemp
)

const ExitNothingToClaim = exitNothingToClaim

type (
	ExitError = exitError
	LabelList = labelList
)

// Code is the process exit code of e.
func (e *exitError) Code() int { return e.code }

// TestApp is what NewTestRootCmd sets on the app.
type TestApp struct {
	Out     io.Writer // stdout and stderr
	Dir     string
	Stdin   io.Reader
	GitHub  service.PRFetcher
	Service *service.Service // nil: commands open $FURY_DB themselves
}

// NewTestRootCmd builds the root command on an app set up from o; done
// releases what the app opened.
func NewTestRootCmd(o TestApp) (cmd *cobra.Command, done func()) {
	a := newApp(o.Out, o.Out)
	a.dir, a.stdin, a.gh, a.svc = o.Dir, o.Stdin, o.GitHub, o.Service
	return newRootCmd(a), a.close
}

// DefaultGitHub is the GitHub client of an app that was given none.
func DefaultGitHub() service.PRFetcher { return (&app{}).github() }

func IsFury(ctx context.Context, base string) bool { return isFury(ctx, base) }

func BrowserCmd(ctx context.Context, goos, u string) *exec.Cmd { return browserCmd(ctx, goos, u) }

// EditInEditor runs editInEditor for an app reading stdin.
func EditInEditor(ctx context.Context, stdin io.Reader, content string) (string, error) {
	return editInEditor(ctx, &app{stdin: stdin}, content)
}
