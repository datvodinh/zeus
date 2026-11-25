package e2e

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// The pairing command works as printed: the install script downloads the daemon from the broker, pairs it with
// the setup code once you allow it in the Inbox, and starts it. Downloads serve only daemon binaries.
func TestInstallScriptPairsAComputer(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the shell installer runs on Linux and macOS")
	}
	dl := t.TempDir()
	name := "daemon-" + runtime.GOOS + "-" + runtime.GOARCH
	bin, err := os.ReadFile(stack.Bin(t, "daemon"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dl, name), bin, 0o755); err != nil {
		t.Fatal(err)
	}
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl}})
	_, app := b.Owner()
	newProject(t, app, "Ops")

	// 1. Downloads: the daemon only, nothing else from the folder or outside it.
	_ = os.WriteFile(filepath.Join(dl, "notes.txt"), []byte("private"), 0o600)
	get := func(path string) (int, []byte) {
		r, err := http.Get(b.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Body.Close() }()
		body, _ := io.ReadAll(r.Body)
		return r.StatusCode, body
	}
	if st, body := get("/v1/download/" + name); st != 200 || len(body) != len(bin) {
		t.Fatalf("daemon download %d, %d bytes", st, len(body))
	}
	for _, p := range []string{"/v1/download/notes.txt", "/v1/download/..%2Fnotes.txt", "/v1/download/daemon-plan9-amd64", "/v1/download/daemon-Linux-amd64", "/v1/download/daemon-linux-amd64.sh"} {
		if st, _ := get(p); st != 404 {
			t.Fatalf("%s: %d", p, st)
		}
	}

	// 2. Run the printed command, with curl's output piped into sh exactly as on the pairing screen.
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "new-laptop", Role: "code", Env: "dev"}}).GetSetupCode()
	if !strings.HasPrefix(sc.Command, "curl -fsSL "+b.URL+"/v1/install.sh | sh -s -- ") {
		t.Fatalf("pairing command %q", sc.Command)
	}
	// The script installs a login service (systemd --user, or launchd on macOS). Stand-ins record the calls and start
	// the daemon the way the service manager would, so the test never touches this computer's own services.
	home := t.TempDir()
	fakes, svcLog := t.TempDir(), filepath.Join(t.TempDir(), "calls.log")
	writeExe := func(name, body string) {
		if err := os.WriteFile(filepath.Join(fakes, name), []byte("#!/bin/sh\necho \""+name+" $*\" >>\""+svcLog+"\"\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeExe("systemctl", `case "$*" in
*"enable --now daemon.service"*)
  u="$XDG_CONFIG_HOME/systemd/user/daemon.service"
  eval "set -- $(sed -n 's/^Environment=//p' "$u" | tr '\n' ' ')"
  env -i HOME="$HOME" "$@" nohup $(sed -n 's/^ExecStart=//p' "$u") >/dev/null 2>&1 & ;;
esac
exit 0
`)
	writeExe("loginctl", "exit 1\n")
	writeExe("launchctl", `case "$1" in
bootstrap) DAEMON_SERVICE=1 nohup $(sed -n 's/.*<array><string>\([^<]*\)<\/string><string>run.*/\1/p' "$3") run >/dev/null 2>&1 & ;;
esac
exit 0
`)
	// A harness CLI in a folder only the user's shell has on PATH, as with ~/.local/bin or nvm: the service must still
	// find it, so a server paired this way can run agents.
	tools := filepath.Join(home, ".local", "tools")
	if err := os.MkdirAll(tools, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tools, "claude"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "-c", sc.Command)
	cmd.Env = append(os.Environ(), "HOME="+home, "XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "INSTALL_DIR="+filepath.Join(home, "bin"),
		"PATH="+fakes+":"+tools+":/usr/local/bin:/usr/bin:/bin")
	out := &strings.Builder{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = exec.Command("pkill", "-f", filepath.Join(home, "bin", "daemon")).Run()
	})
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	b.ApprovePairing(app, "new-laptop")
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("install: %v\n%s", err, out)
		}
	case <-time.After(60 * time.Second):
		t.Fatalf("install did not finish\n%s", out)
	}
	if !strings.Contains(out.String(), "Daemon running") {
		t.Fatalf("install output %s", out)
	}
	app.Wait("fleet", 30*time.Second, "new-laptop online with its claude CLI", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.GetName() == "new-laptop" && c.Machine.Online && slices.Contains(c.Machine.Harnesses, "claude-code")
	})
	if _, err := os.Stat(filepath.Join(home, "bin", "daemon")); err != nil {
		t.Fatal("daemon not installed in INSTALL_DIR")
	}
	// It comes back after a reboot: a service that restarts it, started now.
	calls, _ := os.ReadFile(svcLog)
	if runtime.GOOS == "linux" {
		unit, err := os.ReadFile(filepath.Join(home, ".config", "systemd", "user", "daemon.service"))
		if err != nil || !strings.Contains(string(unit), "ExecStart="+filepath.Join(home, "bin", "daemon")+" run") ||
			!strings.Contains(string(unit), "Restart=always") || !strings.Contains(string(unit), "WantedBy=default.target") {
			t.Fatalf("systemd unit %v:\n%s", err, unit)
		}
		if !strings.Contains(string(calls), "systemctl --user enable --now daemon.service") || !strings.Contains(string(calls), "loginctl enable-linger") {
			t.Fatalf("service calls:\n%s", calls)
		}
		if !strings.Contains(out.String(), "sudo loginctl enable-linger") {
			t.Fatalf("without linger the script should say how to start at boot:\n%s", out)
		}
	} else {
		plist, err := os.ReadFile(filepath.Join(home, "Library", "LaunchAgents", "daemon.agent.plist"))
		if err != nil || !strings.Contains(string(plist), "<key>KeepAlive</key><true/>") || !strings.Contains(string(calls), "launchctl bootstrap") {
			t.Fatalf("launch agent %v:\n%s\n%s", err, plist, calls)
		}
	}
	// The setup code was used up.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd2 := exec.CommandContext(ctx, "sh", "-c", sc.Command)
	cmd2.Env = append(os.Environ(), "HOME="+t.TempDir())
	if o, err := cmd2.CombinedOutput(); err == nil || ctx.Err() != nil {
		t.Fatalf("a used setup code paired again: %s", o)
	}
}
