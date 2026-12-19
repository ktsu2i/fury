package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/server"
	"github.com/ktsu2i/fury/internal/service"
	"github.com/ktsu2i/fury/web"
)

// DefaultPort is where fury browser listens unless --port says otherwise.
const DefaultPort = 4747

func newBrowserCmd(a *app) *cobra.Command {
	var (
		port   int
		noOpen bool
	)
	cmd := &cobra.Command{
		Use:   "browser",
		Short: "Start the Web UI on localhost and open it",
		Long: `Starts the Web UI server on 127.0.0.1 and opens it in the default browser. Stop it with Ctrl+C.

Inside a repository it opens that repository; elsewhere it opens all repositories.
If fury already serves the port, it just opens that URL; if another program holds it, it fails.
Pull requests refresh on demand.`,
		Example: `  fury browser
  fury browser --port 4848 --no-open`,
		Args:    cobra.NoArgs,
		GroupID: groupSetup,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			page := "/"
			r, ok, err := a.optionalRepo(ctx)
			if err != nil {
				return err
			}
			if ok {
				page = "/?repo=" + url.QueryEscape(r.FullName)
			}
			p := newPalette(a.stdout)
			addr := fmt.Sprintf("127.0.0.1:%d", port)
			base := "http://" + addr

			ln, err := listen("tcp", addr)
			if err != nil {
				if isFury(ctx, base) {
					fmt.Fprintf(a.stdout, "🤐 fury is already running at %s\n", p.cyan(base+page))
					if !noOpen {
						return openBrowser(ctx, base+page)
					}
					return nil
				}
				return fmt.Errorf("port %d is in use by another program; choose another with --port", port)
			}

			svc, _ := a.service(ctx) // optionalRepo opened it
			opts := server.Options{Port: port, GitHub: a.github(), Logger: slog.New(newLogHandler(a.stderr, slog.LevelWarn))}
			if static, ok := webUI(); ok {
				opts.Static = static
			} else {
				fmt.Fprintf(a.stderr, "  %s This build has no Web UI (installed with go install); serving the API only\n", newPalette(a.stderr).yellow("!"))
			}
			server.Version = Version
			srv := server.New(svc, opts)
			runCtx, stop := context.WithCancel(ctx)
			ran := make(chan struct{})
			go func() { srv.Run(runCtx); close(ran) }()
			defer func() { stop(); <-ran }()
			hs := &http.Server{Handler: srv, ReadHeaderTimeout: 10 * time.Second}
			hs.RegisterOnShutdown(srv.CloseStreams)
			errc := make(chan error, 1)
			go func() { errc <- hs.Serve(ln) }()

			started := time.Now()
			writeBanner(a.stdout, p, svc, r.FullName, base+page)
			if noOpen {
				fmt.Fprintf(a.stdout, "  👉 %s\n", p.dim("Open the URL above · Ctrl+C to stop"))
			} else if err := openBrowser(ctx, base+page); err != nil {
				fmt.Fprintf(a.stderr, "  %s Could not open the browser: %v\n", newPalette(a.stderr).yellow("!"), err)
				fmt.Fprintf(a.stdout, "  👉 %s\n", p.dim("Open the URL above · Ctrl+C to stop"))
			} else {
				fmt.Fprintf(a.stdout, "  ✨ %s\n", p.dim("Opened in your browser · Ctrl+C to stop"))
			}
			select {
			case <-ctx.Done():
			case err := <-errc:
				if !errors.Is(err, http.ErrServerClosed) {
					return err
				}
			}
			shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			err = hs.Shutdown(shutdown)
			fmt.Fprintf(a.stdout, "\n  %s\n", "👋 "+p.dim("Stopped after "+time.Since(started).Round(time.Second).String()))
			return err
		},
	}
	cmd.Flags().IntVar(&port, "port", DefaultPort, "port to listen on")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "do not open the browser")
	return cmd
}

// writeBanner prints what fury browser serves: its URL, the repositories in
// scope and the open tasks there.
func writeBanner(w io.Writer, p palette, svc *service.Service, repo, u string) {
	scope := fmt.Sprintf("all repositories (%d)", len(svc.Config.Repos))
	if repo != "" {
		scope = repo
	}
	tasks := tildify(svc.Dir)
	if ts, err := svc.List(service.Filter{Repo: repo}); err == nil {
		tasks = fmt.Sprintf("%d open · %s", len(ts), tasks)
	}
	fmt.Fprintf(w, "\n  🤐 %s %s %s\n\n", p.bold("fury"), p.dim(Version), p.dim("· Web UI"))
	for _, row := range [][3]string{{"🔗", "url", p.cyan(u)}, {"📦", "scope", scope}, {"📝", "tasks", tasks}} {
		fmt.Fprintf(w, "  %s %s %s\n", row[0], p.dim(fmt.Sprintf("%-6s", row[1])), row[2])
	}
	fmt.Fprintln(w)
}

// tildify writes a path under the home directory as ~/...
func tildify(path string) string {
	home, err := os.UserHomeDir()
	if err == nil && strings.HasPrefix(path, home+string(os.PathSeparator)) {
		return "~" + path[len(home):]
	}
	return path
}

// Seams for tests: the listener, the built Web UI and the browser launcher.
var (
	listen = net.Listen
	webUI  = func() (fs.FS, bool) { return web.Dist(), web.Built() }
	// The launcher must outlive the command, so it ignores cancellation.
	openBrowser = func(ctx context.Context, u string) error {
		return browserCmd(context.WithoutCancel(ctx), runtime.GOOS, u).Start()
	}
)

// isFury reports whether a fury browser answers at base.
func isFury(ctx context.Context, base string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/health", http.NoBody)
	if err != nil {
		return false
	}
	c := &http.Client{Timeout: 2 * time.Second}
	res, err := c.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = res.Body.Close() }()
	var h server.HealthResponse
	return json.NewDecoder(res.Body).Decode(&h) == nil && h.App == "fury"
}

// browserCmd is the command that opens u in the default browser on goos.
func browserCmd(ctx context.Context, goos, u string) *exec.Cmd {
	switch goos {
	case "darwin":
		return exec.CommandContext(ctx, "open", u)
	case "windows":
		return exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", u)
	}
	return exec.CommandContext(ctx, "xdg-open", u)
}
