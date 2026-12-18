package cli

import (
	"io"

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
