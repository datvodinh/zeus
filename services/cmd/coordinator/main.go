// Command coordinator is the coordinator service: it runs each wake on a host harness with the coordinator MCP tools.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"example.com/app/services/internal/common"
	"example.com/app/services/internal/common/mcpstdio"
	"example.com/app/services/internal/coordinator"
	_ "example.com/app/services/internal/harness/adapters/acp"
	_ "example.com/app/services/internal/harness/adapters/claudecode"
	_ "example.com/app/services/internal/harness/adapters/codex"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		fs := flag.NewFlagSet("mcp", flag.ExitOnError)
		sock := fs.String("sock", "", "wake socket")
		_ = fs.Parse(os.Args[2:])
		if err := mcpstdio.Serve(ctx, "coordinator", coordinator.Tools(), *sock); err != nil {
			fmt.Fprintln(os.Stderr, err)
			stop()
			os.Exit(1)
		}
		return
	}
	broker := flag.String("broker", envOr("COORDINATOR_BROKER_URL", "http://127.0.0.1:8080"), "broker app URL")
	tokenFile := flag.String("token-file", os.Getenv("COORDINATOR_TOKEN_FILE"), "file holding the coordinator token (the broker writes <data>/coordinator-token)")
	var bins multi
	flag.Var(&bins, "harness-bin", "harness=path overriding a host executable (repeatable)")
	home := flag.String("home", os.Getenv("COORDINATOR_HOME"), "folder for the hosts' own logins and config")
	version := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *version {
		fmt.Println("coordinator", common.Version)
		return
	}
	token := os.Getenv("COORDINATOR_TOKEN")
	if *tokenFile != "" {
		b, err := os.ReadFile(*tokenFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, "read token:", err)
			os.Exit(1)
		}
		token = strings.TrimSpace(string(b))
	}
	hb := map[string]string{}
	for _, kv := range bins {
		if k, v, ok := strings.Cut(kv, "="); ok {
			hb[k] = v
		}
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	s := coordinator.New(coordinator.Config{BrokerURL: *broker, Token: token, HarnessBins: hb, Home: *home}, log)
	if err := s.Run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
