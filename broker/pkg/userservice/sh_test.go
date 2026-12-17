package userservice

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeManager records each call to a service manager in $HOME/calls instead of making one.
const fakeManager = "#!/bin/sh\necho \"$(basename \"$0\") $*\" >>\"$HOME/calls\"\n[ \"$*\" != \"--user show-environment\" ] || [ -z \"${NO_USER_MANAGER:-}\" ]\n"

type shell struct {
	home, bin string
	env       []string
}

// newShell is a home of its own and a PATH whose launchctl, systemctl and loginctl are fakes.
func newShell(t *testing.T) *shell {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("install.sh runs on Linux and macOS")
	}
	s := &shell{home: t.TempDir(), bin: t.TempDir()}
	for _, tool := range []string{"launchctl", "systemctl", "loginctl"} {
		if err := os.WriteFile(filepath.Join(s.bin, tool), []byte(fakeManager), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	s.env = []string{"HOME=" + s.home, "PATH=" + s.bin + ":/usr/bin:/bin"}
	return s
}

// run defines the fragment with $os set, then runs script; it returns stdout and stderr together.
func (s *shell) run(t *testing.T, osName, script string, env ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", "set -eu\nos="+osName+"\n"+Sh()+script)
	cmd.Env = append(append([]string{}, s.env...), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (s *shell) calls() string {
	b, _ := os.ReadFile(filepath.Join(s.home, "calls"))
	return string(b)
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUserUnitRestartsAlways(t *testing.T) {
	s := newShell(t)
	cfg := filepath.Join(s.home, "config")
	bin := filepath.Join(s.home, "my bin", "daemon")
	out, err := s.run(t, "linux", `svc_install systemd "$BIN"; svc_linger`, "BIN="+bin, "XDG_CONFIG_HOME="+cfg)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	unit := read(t, filepath.Join(cfg, "systemd", "user", Unit))
	for _, want := range []string{
		"\nExecStart=\"" + bin + "\" run\n",
		"\nRestart=always\n",
		"\nRestartSec=5\n",
		"\nEnvironment=\"PATH=" + s.bin + ":/usr/bin:/bin\"\n",
		"\nEnvironment=DAEMON_SERVICE=systemd\n",
		"\nEnvironment=\"XDG_CONFIG_HOME=" + cfg + "\"\n",
		"\nWantedBy=default.target\n",
	} {
		if !strings.Contains(unit, want) {
			t.Errorf("the unit lacks %q:\n%s", want, unit)
		}
	}
	user, _ := exec.Command("id", "-un").Output()
	want := "systemctl --user daemon-reload\nsystemctl --user enable " + Unit + "\nsystemctl --user restart " + Unit +
		"\nloginctl enable-linger " + strings.TrimSpace(string(user)) + "\n"
	if got := s.calls(); got != want {
		t.Fatalf("calls %q, want %q", got, want)
	}
}

// The names are neutral: only tools/rename moves the product's bundle prefix into the label.
func TestTheNamesAreNeutral(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "product.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p struct{ Name string }
	if err := json.Unmarshal(b, &p); err != nil || p.Name == "" {
		t.Fatalf("product.json: %v", err)
	}
	for _, text := range []string{sh, ps1, Unit, Task} {
		if strings.Contains(strings.ToLower(text), strings.ToLower(p.Name)) {
			t.Fatalf("the product's name is in %q", text)
		}
	}
}
