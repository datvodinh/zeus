// Command daemon runs on every machine: pair, run (agent runs and the turns of the coordinators it hosts), keep and desk
// (an agent's program and its desktop, while daemons come and go), and the hook and mcp helpers each session starts.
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

	"example.com/app/shared/common"
	"example.com/app/shared/common/mcpstdio"
	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon"
	"example.com/app/worker/daemon/coordinator"
	"example.com/app/worker/daemon/desktops/holder"
	"example.com/app/worker/daemon/editor"
	"example.com/app/worker/daemon/egress"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/adapters"
	"example.com/app/worker/daemon/hook"
	"example.com/app/worker/daemon/keeper"
	"example.com/app/worker/daemon/mcp"
	"example.com/app/worker/daemon/runenv"
	"example.com/app/worker/daemon/settings"
	"example.com/app/worker/daemon/setup"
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
  daemon paired                                       exit 0 when this computer is paired (the install script asks)
  daemon setup [-install-url <url>]                   print what is left to finish on this computer
  daemon artifact <publish|list|get|rows> ...          a run's artifacts, from its scripts
  daemon version`)
	os.Exit(2)
}

// exitRestart (EX_TEMPFAIL) tells a service manager to start the binary again: it is the new version now.
const exitRestart = 75

// noSignIn is what git's user reads when the broker gives no sign-in for a repository.
const noSignIn = "The app gave no sign-in for this repository. If it is the project's own, try again in a minute. If it is another: " +
	"the coordinator can ask the person to let this project read it: tell it the owner/name. A change to it is work for the project that has it."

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
	fs.Var(&repos, "repo", "name=path of a checkout threads may work in (repeatable; with one, those on this computer's page are not used)")
	fs.Var(&apps, "app", "an app this computer can drive (repeatable)")
	fs.Var(&bins, "harness-bin", "harness=path overriding a harness executable (repeatable)")
	work := fs.String("work", "", "folder for per-thread work (default <state>/work)")
	sidecarCmd := fs.String("sidecar", os.Getenv("DAEMON_SIDECAR"), "command that starts the sandbox sidecar (unset: sandbox-sidecar where it is installed with Docker or Podman, and its owner did not turn desktops off on this computer's page; empty: no desktops)")
	hostScreen := fs.String("host-screen", os.Getenv("DAEMON_HOST_SCREEN"), "command that starts the sidecar on this computer's real screen, e.g. sandbox-sidecar host --display :0 (off unless set)")
	remoteHelper := fs.String("remote-helper", os.Getenv("DAEMON_REMOTE_HELPER"), "the capture helper for the remote desktop (off unless set; macOS and Windows)")
	remoteSunshine := fs.String("remote-sunshine", os.Getenv("DAEMON_REMOTE_SUNSHINE"), "the encoder the capture helper starts (the Sunshine fork)")
	editorCmd := fs.String("editor", os.Getenv("DAEMON_EDITOR"), "command of an editor server you may open from the web app, e.g. \"code serve-web --accept-server-license-terms\", openvscode-server or code-server (unset: the one its owner chose on this computer's page)")
	editorDownloads := fs.String("editor-downloads", os.Getenv("DAEMON_EDITOR_DOWNLOADS"), "where VS Code is downloaded from when its owner chooses it on this computer's page and it is not here (default: Microsoft's update service); off installs nothing")
	idle := fs.Duration("idle", settings.DefaultIdle, "close a session's process this long after its last turn (unset: the time chosen on this computer's page)")
	lockSettings := fs.Bool("lock-settings", os.Getenv("DAEMON_LOCK_SETTINGS") == "1", "take no setting from this computer's page in the apps")
	sock := fs.String("sock", "", "session socket (hook, mcp)")
	computer := fs.Bool("computer", false, "offer computer tools (mcp)")
	commands := fs.String("commands", "", "a capability node's commands file (JSON)")
	envFile := fs.String("file", "", "a run's file of connector values (redact)")
	releaseKey := fs.String("release-key", common.ReleaseKey, "the release public key to pin at install (base64 ed25519)")
	health := fs.Duration("update-health", daemon.HealthAfter, "how long a new version has to connect before it is rolled back")
	signInLook := fs.Duration("signin-look", time.Minute, "how often to look at which agents are signed in on this computer")
	recordsURL := fs.String("records-url", os.Getenv("DAEMON_RECORDS_URL"), "a Postgres database for the records of the projects this computer hosts (default: the daemon runs its own in <state>/records)")
	recordsBin := fs.String("records-bin", os.Getenv("DAEMON_RECORDS_BIN"), "folder with initdb, pg_ctl and postgres to run in place of the pinned download")
	rclone := fs.String("rclone", os.Getenv("DAEMON_RCLONE"), "rclone to mount the projects' assets with in place of the pinned download; off mounts nothing")
	rcloneDir := fs.String("rclone-dir", os.Getenv("DAEMON_RCLONE_DIR"), "folder the pinned rclone is downloaded to (default <state>/bin)")
	cfg := func() daemon.Config {
		c := daemon.Config{
			WorkDir: *work, Repos: pairs(repos), Apps: apps, HarnessBins: pairs(bins), SidecarCmd: strings.Fields(*sidecarCmd), HostScreenCmd: strings.Fields(*hostScreen), RemoteHelper: *remoteHelper, RemoteSunshine: *remoteSunshine,
			Local:       settings.Local{Editor: strings.Fields(*editorCmd), EditorSet: *editorCmd != "", Idle: *idle, Lock: *lockSettings},
			HealthAfter: *health, SignInLook: *signInLook, RecordsURL: *recordsURL, RecordsBin: *recordsBin,
			Rclone: *rclone, RcloneDir: *rcloneDir, EditorDownloads: *editorDownloads,
			Service: os.Getenv("DAEMON_SERVICE"),
		}
		fs.Visit(func(f *flag.Flag) {
			c.Local.EditorSet = c.Local.EditorSet || f.Name == "editor"
			c.Local.SidecarSet = c.Local.SidecarSet || f.Name == "sidecar"
			c.Local.IdleSet = c.Local.IdleSet || f.Name == "idle"
		})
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
	case "paired":
		_ = fs.Parse(args)
		check(daemon.PairedIn(*state))
	case "setup":
		installURL := fs.String("install-url", "", "the broker's public address, for the command that installs the service")
		_ = fs.Parse(args)
		setup.Print(os.Stdout, setup.List(setup.Probe(daemon.HarnessCLIs(cfg()), *installURL)))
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
		if err == nil {
			err = d.Run(ctx)
		}
		if errors.Is(err, daemon.ErrRemoved) && os.Getenv("DAEMON_SERVICE") != "" {
			// A service manager would start it again and again: it stays, and does nothing until it pairs again.
			log.Warn(err.Error())
			<-ctx.Done()
			return
		}
		if errors.Is(err, daemon.ErrRestart) {
			os.Exit(exitRestart)
		}
		if !errors.Is(err, daemon.ErrUpdated) {
			check(err)
		}
	case "keep":
		// Has an agent's program, apart from the daemon that started it.
		box := fs.String("dir", "", "the keeper's box")
		_ = fs.Parse(args)
		check(keeper.Keep(ctx, *box, adapters.Get, log))
	case "desk":
		// Has an agent's desktop, apart from the daemon that started it.
		box := fs.String("dir", "", "the desktop's box")
		_ = fs.Parse(args)
		check(holder.Keep(ctx, *box, log))
	case "hook":
		_ = fs.Parse(args)
		in, _ := io.ReadAll(os.Stdin)
		res, err := toolsock.Call(ctx, *sock, toolsock.Request{Op: "hook", Hook: in}, harness.HookWait)
		if err == nil && len(res.Hook) == 0 {
			err = fmt.Errorf("it said %q", res.Error)
		}
		if err != nil {
			_, _ = os.Stdout.Write(hook.Output(false, "The approval service is unreachable: "+err.Error()))
			return
		}
		_, _ = os.Stdout.Write(res.Hook)
	case "redact":
		_ = fs.Parse(args)
		vals, err := runenv.ReadFile(*envFile)
		if err != nil {
			_, _ = io.Copy(io.Discard, os.Stdin)
			fmt.Println("[output withheld: the run's file of values could not be read]")
			return
		}
		check(runenv.NewRedactor(vals).Stream(os.Stdout, os.Stdin))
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
		res, err := toolsock.Call(ctx, *sock, toolsock.Request{Op: "git_credential", Args: q}, time.Minute)
		if err != nil || res.Error != "" {
			return
		}
		var c pb.GitCredential
		if json.Unmarshal([]byte(res.Text), &c) != nil {
			return
		}
		if c.Password == "" {
			// git shows this above its own words, which only say that there is no password.
			fmt.Fprintln(os.Stderr, noSignIn)
			return
		}
		fmt.Printf("username=%s\npassword=%s\n", c.Username, c.Password)
		if c.ExpiresMs > 0 {
			fmt.Printf("password_expiry_utc=%d\n", c.ExpiresMs/1000)
		}
	case "editor-hook":
		// A git hook of an editor session: the daemon says whether the commit or push may go on. No answer refuses.
		_ = fs.Parse(args)
		if err := editor.Hook(*sock, fs.Arg(0), fs.Arg(1), os.Stdin); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "egress-bridge":
		listen := fs.String("listen", "127.0.0.1:3128", "address inside the sandbox")
		to := fs.String("to", "", "the egress proxy's unix socket")
		_ = fs.Parse(args)
		os.Exit(egress.RunBridged(ctx, *listen, *to, fs.Args()))
	case "mcp":
		_ = fs.Parse(args)
		check(mcpstdio.Serve(ctx, "agent", mcp.AgentTools(*computer), *sock))
	case "artifact":
		os.Exit(artifactCLI(os.Getenv("DAEMON_SOCK"), args, os.Stdout, os.Stderr))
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
