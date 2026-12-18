package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
		Short: "Web UIをlocalhostで起動して開く",
		Long: `127.0.0.1 でWeb UIのサーバーを起動し、既定のブラウザで開きます。止めるときは Ctrl+C です。

リポジトリの中で実行するとそのリポジトリの画面を、外で実行するとすべてのリポジトリの画面を開きます。
ポートがfury自身に使われていればそのURLを開くだけにし、別のプログラムに使われていればエラーにします。
起動中は fury.yaml の pr_sync.interval（既定3分）ごとにGitHubとPRを同期します。`,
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

			ln, err := net.Listen("tcp", addr)
			if err != nil {
				if isFury(base) {
					fmt.Fprintf(a.stdout, "fury browser はすでに %s で動いています\n", base)
					if !noOpen {
						return openBrowser(base + page)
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
			if web.Built() {
				opts.Static = web.Dist()
			} else {
				fmt.Fprintln(a.stderr, "このビルドにはWeb UIが含まれていません（go install 版）。APIだけを起動します")
			}
			server.Version = Version
			srv := server.New(svc, opts)
			go srv.Run(ctx)
			hs := &http.Server{Handler: srv, ReadHeaderTimeout: 10 * time.Second}
			errc := make(chan error, 1)
			go func() { errc <- hs.Serve(ln) }()

			fmt.Fprintf(a.stdout, "fury browser: %s （Ctrl+C で終了）\n", base)
			if !noOpen {
				if err := openBrowser(base + page); err != nil {
					fmt.Fprintf(a.stderr, "ブラウザを開けませんでした: %v\n", err)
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
	cmd.Flags().IntVar(&port, "port", DefaultPort, "待ち受けるポート")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "ブラウザを開かない")
	return cmd
}

// isFury reports whether a fury browser answers at base.
func isFury(base string) bool {
	c := &http.Client{Timeout: 2 * time.Second}
	res, err := c.Get(base + "/api/health")
	if err != nil {
		return false
	}
	defer func() { _ = res.Body.Close() }()
	var h server.HealthResponse
	return json.NewDecoder(res.Body).Decode(&h) == nil && h.App == "fury"
}

func openBrowser(u string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", u)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	return cmd.Start()
}
