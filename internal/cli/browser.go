package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/ktsu2i/fury/internal/server"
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
While running, it syncs pull requests with GitHub every pr_sync.interval of fury.yaml (default 3m).`,
		Example: `  fury browser
  fury browser --port 4848 --no-open`,
		Args:    cobra.NoArgs,
		GroupID: groupSetup,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			page := "/"
			if r, ok, err := a.optionalRepo(ctx); err != nil {
				return err
			} else if ok {
				page = "/?repo=" + url.QueryEscape(r.FullName)
			}
			addr := fmt.Sprintf("127.0.0.1:%d", port)
			base := "http://" + addr

			ln, err := listen("tcp", addr)
			if err != nil {
				if isFury(ctx, base) {
					fmt.Fprintf(a.stdout, "fury browser is already running at %s\n", base)
					if !noOpen {
						return openBrowser(ctx, base+page)
					}
					return nil
				}
				return fmt.Errorf("port %d is in use by another program; choose another with --port", port)
			}

			svc, err := a.service(ctx)
			if err != nil {
				_ = ln.Close()
				return err
			}
			opts := server.Options{Port: port, GitHub: a.github(), Logger: slog.New(slog.NewTextHandler(a.stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))}
			if static, ok := webUI(); ok {
				opts.Static = static
			} else {
				fmt.Fprintln(a.stderr, "This build has no Web UI (installed with go install); serving the API only")
			}
			server.Version = Version
			srv := server.New(svc, opts)
			// Stop the background work before returning, so it does not
			// outlive the command (and the database a.close shuts).
			runCtx, stop := context.WithCancel(ctx)
			ran := make(chan struct{})
			go func() { srv.Run(runCtx); close(ran) }()
			defer func() { stop(); <-ran }()
			hs := &http.Server{Handler: srv, ReadHeaderTimeout: 10 * time.Second}
			errc := make(chan error, 1)
			go func() { errc <- hs.Serve(ln) }()

			fmt.Fprintf(a.stdout, "fury browser: %s (Ctrl+C to stop)\n", base)
			if !noOpen {
				if err := openBrowser(ctx, base+page); err != nil {
					fmt.Fprintf(a.stderr, "Could not open the browser: %v\n", err)
				}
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
			return hs.Shutdown(shutdown)
		},
	}
	cmd.Flags().IntVar(&port, "port", DefaultPort, "port to listen on")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "do not open the browser")
	return cmd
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
