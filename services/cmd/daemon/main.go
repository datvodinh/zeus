// Command daemon runs on every machine: pair, run (agent runs and the turns of the coordinators it hosts), and the
// hook and mcp helpers each harness session starts.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	pb "example.com/app/services/gen/protocolv1"
	"example.com/app/services/internal/common"
	"example.com/app/services/internal/common/mcpstdio"
	"example.com/app/services/internal/common/toolsock"
	"example.com/app/services/internal/daemon"
	"example.com/app/services/internal/daemon/coordinator"
	"example.com/app/services/internal/daemon/egress"
	"example.com/app/services/internal/daemon/hook"
	"example.com/app/services/internal/daemon/mcp"
	_ "example.com/app/services/internal/harness/adapters/acp"
	_ "example.com/app/services/internal/harness/adapters/claudecode"
	_ "example.com/app/services/internal/harness/adapters/codex"
	_ "example.com/app/services/internal/harness/adapters/computeruse"
	_ "example.com/app/services/internal/harness/adapters/script"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func pairs(m multi) map[string]string {
	out := map[string]string{}
	for _, kv := range m {
		if k, v, ok := strings.Cut(kv, "="); ok {
			out[k] = v
		}
	}
	return out
}

func defaultState() string {
	if v := os.Getenv("DAEMON_STATE_DIR"); v != "" {
		return v
	}
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "app-daemon")
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  daemon pair <daemon-url> <setup-code#fingerprint>   pair this machine (approve it in the Inbox)
  daemon run                                          connect and take work
  daemon reach <daemon-url>                           change the URL this machine reaches the broker at (then restart it)
  daemon version`)
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	sub, args := os.Args[1], os.Args[2:]
	fs := flag.NewFlagSet(sub, flag.ExitOnError)
	state := fs.String("state", defaultState(), "state directory (machine key, certificate)")
	var repos, apps, bins multi
	fs.Var(&repos, "repo", "name=path of a checkout threads may work in (repeatable)")
	fs.Var(&apps, "app", "an app this computer can drive (repeatable)")
	fs.Var(&bins, "harness-bin", "harness=path overriding a harness executable (repeatable)")
	work := fs.String("work", "", "folder for per-thread work (default <state>/work)")
	sidecarCmd := fs.String("sidecar", os.Getenv("DAEMON_SIDECAR"), "command that starts the sandbox sidecar")
	hostScreen := fs.String("host-screen", os.Getenv("DAEMON_HOST_SCREEN"), "command that starts the sidecar on this computer's real screen, e.g. sandbox-sidecar host --display :0 (off unless set)")
	editorCmd := fs.String("editor", os.Getenv("DAEMON_EDITOR"), "command of an editor server you may open from the web app, e.g. \"code serve-web --accept-server-license-terms\", openvscode-server or code-server (off unless set: it is a terminal on this computer)")
	idle := fs.Duration("idle", 10*time.Minute, "close a session's process this long after its last turn")
	sock := fs.String("sock", "", "session socket (hook, mcp)")
	computer := fs.Bool("computer", false, "offer computer tools (mcp)")
	commands := fs.String("commands", "", "a capability node's commands file (JSON)")
	releaseKey := fs.String("release-key", common.ReleaseKey, "the release public key to pin at install (base64 ed25519)")
	health := fs.Duration("update-health", time.Minute, "how long a new version has to connect before it is rolled back")
	setupPage := fs.Duration("setup-page", 30*time.Minute, "how long a Claude sign-in page waits for its code before a fresh one replaces it")
	recordsURL := fs.String("records-url", os.Getenv("DAEMON_RECORDS_URL"), "a Postgres database for the records of the projects this computer hosts (default: the daemon runs its own in <state>/records)")
	recordsBin := fs.String("records-bin", os.Getenv("DAEMON_RECORDS_BIN"), "folder with initdb, pg_ctl and postgres to run in place of the pinned download")
	cfg := func() daemon.Config {
		c := daemon.Config{
			WorkDir: *work, Repos: pairs(repos), Apps: apps, HarnessBins: pairs(bins), SidecarCmd: strings.Fields(*sidecarCmd), HostScreenCmd: strings.Fields(*hostScreen), IdleAfter: *idle, EditorCmd: strings.Fields(*editorCmd),
			HealthAfter: *health, SetupPage: *setupPage, RecordsURL: *recordsURL, RecordsBin: *recordsBin,
		}
		if *commands != "" {
			cmds, err := daemon.LoadCommands(*commands)
			check(err)
			c.Commands = cmds
		}
		return c
	}
	switch sub {
	case "version":
		fmt.Println("daemon", common.Version)
	case "pair":
		_ = fs.Parse(args)
		if fs.NArg() != 2 {
			usage()
		}
		st, err := daemon.Open(*state)
		check(err)
		check(st.PinReleaseKey(*releaseKey))
		check(daemon.Pair(ctx, st, fs.Arg(0), fs.Arg(1), daemon.Facts(cfg()), func(s string) { fmt.Println(s) }))
	case "reach":
		_ = fs.Parse(args)
		if fs.NArg() != 1 {
			usage()
		}
		st, err := daemon.Open(*state)
		check(err)
		check(st.Reach(fs.Arg(0)))
	case "run":
		_ = fs.Parse(args)
		st, err := daemon.Open(*state)
		check(err)
		check(st.PinReleaseKey(*releaseKey))
		d, err := daemon.New(st, cfg(), log)
		check(err)
		if err := d.Run(ctx); err != nil && !errors.Is(err, daemon.ErrUpdated) {
			check(err)
		}
	case "hook":
		_ = fs.Parse(args)
		in, _ := io.ReadAll(os.Stdin)
		res, err := toolsock.Call(*sock, toolsock.Request{Op: "hook", Hook: in}, 31*time.Minute)
		if err != nil {
			_, _ = os.Stdout.Write(hook.Output(false, "The approval service is unreachable: "+err.Error()))
			return
		}
		_, _ = os.Stdout.Write(res.Hook)
	case "api-key":
		_ = fs.Parse(args)
		res, err := toolsock.Call(*sock, toolsock.Request{Op: "api_key"}, time.Minute)
		if err != nil || res.Error != "" || res.Text == "" {
			fmt.Fprintln(os.Stderr, "no API key for this run")
			stop()
			os.Exit(1)
		}
		fmt.Println(res.Text)
	case "git-credential":
		_ = fs.Parse(args)
		if fs.Arg(0) != "get" {
			return
		}
		in := map[string]string{}
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() && sc.Text() != "" {
			if k, v, ok := strings.Cut(sc.Text(), "="); ok {
				in[k] = v
			}
		}
		q, _ := json.Marshal(&pb.GitCredentialGet{Protocol: in["protocol"], Host: in["host"], Path: in["path"]})
		res, err := toolsock.Call(*sock, toolsock.Request{Op: "git_credential", Args: q}, time.Minute)
		if err != nil || res.Error != "" {
			return
		}
		var c pb.GitCredential
		if json.Unmarshal([]byte(res.Text), &c) != nil || c.Password == "" {
			return
		}
		fmt.Printf("username=%s\npassword=%s\n", c.Username, c.Password)
		if c.ExpiresMs > 0 {
			fmt.Printf("password_expiry_utc=%d\n", c.ExpiresMs/1000)
		}
	case "egress-bridge":
		listen := fs.String("listen", "127.0.0.1:3128", "address inside the sandbox")
		to := fs.String("to", "", "the egress proxy's unix socket")
		_ = fs.Parse(args)
		os.Exit(egress.RunBridged(ctx, *listen, *to, fs.Args()))
	case "mcp":
		_ = fs.Parse(args)
		check(mcpstdio.Serve(ctx, "agent", mcp.AgentTools(*computer), *sock))
	case "coordinator-mcp":
		_ = fs.Parse(args)
		check(mcpstdio.Serve(ctx, "coordinator", coordinator.Tools(), *sock))
	default:
		usage()
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
