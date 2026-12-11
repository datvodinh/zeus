package fleet

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// The pairing command works as printed: the install script downloads the signed daemon from the broker, checks it,
// pairs it with the setup code once you allow it in the Inbox, and starts it (here without a service, as where no
// service manager is reachable). Downloads serve only the release.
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
	pub := signDownloads(t, dl)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", pub}})
	_, app := b.Owner()
	kit.NewProject(t, app, "Ops")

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
	if st, body := get("/v1/download/release.json"); st != 200 || !strings.Contains(string(body), name) {
		t.Fatalf("release.json %d %s", st, body)
	}
	for _, p := range []string{"/v1/download/notes.txt", "/v1/download/..%2Fnotes.txt", "/v1/download/daemon-plan9-amd64", "/v1/download/daemon-Linux-amd64", "/v1/download/daemon-linux-amd64.sh"} {
		if st, _ := get(p); st != 404 {
			t.Fatalf("%s: %d", p, st)
		}
	}

	// 2. Run the printed command, with curl's output piped into sh exactly as on the pairing screen.
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "new-laptop", Role: "code"}}).GetSetupCode()
	if !strings.HasPrefix(sc.Command, "curl -fsSL "+b.URL+"/v1/install.sh | sh -s -- ") {
		t.Fatalf("pairing command %q", sc.Command)
	}
	home := t.TempDir()
	cmd := exec.Command("sh", "-c", sc.Command)
	cmd.Env = append(os.Environ(), "HOME="+home, "XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "INSTALL_DIR="+filepath.Join(home, "bin"),
		"INSTALL_SERVICE=none", "PATH=/usr/local/bin:/usr/bin:/bin")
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
	if !strings.Contains(out.String(), "The daemon is running.") || !strings.Contains(out.String(), "Finish setup:\n  - It won't come back after a reboot.") ||
		!strings.Contains(out.String(), "curl -fsSL "+b.URL+"/v1/install.sh | sh -s -- --service") {
		t.Fatalf("install output %s", out)
	}
	app.Wait("fleet", 30*time.Second, "new-laptop online", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.GetName() == "new-laptop" && c.Machine.Online
	})
	if _, err := os.Stat(filepath.Join(home, "bin", "daemon")); err != nil {
		t.Fatal("daemon not installed in INSTALL_DIR")
	}
	// INSTALL_SERVICE=none: the daemon runs as before, and no service file was written.
	for _, f := range []string{"Library/LaunchAgents", ".config/systemd"} {
		if _, err := os.Stat(filepath.Join(home, f)); err == nil {
			t.Fatalf("%s written with INSTALL_SERVICE=none", f)
		}
	}
	// The setup code was used up.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd2 := exec.CommandContext(ctx, "sh", "-c", sc.Command)
	cmd2.Env = append(os.Environ(), "HOME="+t.TempDir(), "INSTALL_SERVICE=none")
	if o, err := cmd2.CombinedOutput(); err == nil || ctx.Err() != nil {
		t.Fatalf("a used setup code paired again: %s", o)
	}
}
