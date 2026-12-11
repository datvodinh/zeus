package userservice

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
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

func TestLaunchAgentRunsTheDaemonWithItsPath(t *testing.T) {
	s := newShell(t)
	bin := filepath.Join(s.home, ".local", "bin", "daemon")
	path := s.bin + ":/opt/homebrew/bin:" + filepath.Join(s.home, ".local", "bin") + ":/usr/bin:/bin"
	out, err := s.run(t, "darwin", `svc_install launchd "$BIN"`, "BIN="+bin, "PATH="+path, "DAEMON_STATE_DIR="+filepath.Join(s.home, "state"))
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	plist := read(t, filepath.Join(s.home, "Library", "LaunchAgents", Label+".plist"))
	for _, want := range []string{
		"<key>Label</key><string>" + Label + "</string>",
		"<key>ProgramArguments</key><array><string>" + bin + "</string><string>run</string></array>",
		"<key>PATH</key><string>" + path + "</string>",
		"<key>DAEMON_SERVICE</key><string>launchd</string>",
		"<key>DAEMON_STATE_DIR</key><string>" + filepath.Join(s.home, "state") + "</string>",
		"<key>RunAtLoad</key><true/>",
		"<key>KeepAlive</key><true/>",
		"<key>StandardErrorPath</key><string>" + filepath.Join(s.home, "Library", "Logs", "daemon.log") + "</string>",
	} {
		if !strings.Contains(plist, want) {
			t.Errorf("the plist lacks %s:\n%s", want, plist)
		}
	}
	if lint, err := exec.LookPath("plutil"); err == nil {
		if o, err := exec.Command(lint, "-lint", filepath.Join(s.home, "Library", "LaunchAgents", Label+".plist")).CombinedOutput(); err != nil {
			t.Fatalf("plutil: %v %s", err, o)
		}
	}
	want := "launchctl bootstrap gui/" + strconv.Itoa(os.Getuid()) + " " + filepath.Join(s.home, "Library", "LaunchAgents", Label+".plist") + "\n"
	if got := s.calls(); got != want {
		t.Fatalf("calls %q, want %q", got, want)
	}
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

func TestServiceTextRefusesAValueThatBreaksTheFile(t *testing.T) {
	s := newShell(t)
	for _, bad := range []string{"a\nb", `a"b`, `a\b`, "a<b", "a>b", "a&b", "a%b", "a$b"} {
		for _, where := range []string{"BIN", "PATH", "HOME", "DAEMON_STATE_DIR"} {
			for _, kind := range []string{"launchd", "systemd"} {
				env := []string{"BIN=/opt/daemon"}
				v := "/opt/" + bad
				if where == "PATH" {
					v = s.bin + ":" + v
				}
				env = append(env, where+"="+v)
				home := s.home
				if where == "HOME" {
					home = v
				}
				out, err := s.run(t, "linux", `svc_install `+kind+` "$BIN"`, env...)
				if err == nil || !strings.Contains(out, Refused) {
					t.Errorf("%s %s=%q: %v %s", kind, where, v, err, out)
				}
				if c := s.calls(); c != "" {
					t.Fatalf("%s %s=%q reached the manager: %s", kind, where, v, c)
				}
				for _, f := range []string{filepath.Join(home, "Library", "LaunchAgents", Label+".plist"), filepath.Join(home, ".config", "systemd", "user", Unit)} {
					if _, err := os.Stat(f); err == nil {
						t.Fatalf("%s %s=%q wrote %s", kind, where, v, f)
					}
				}
			}
		}
	}
	if out, err := s.run(t, "linux", `svc_ok "/home/a b/.local/bin:/usr/bin"`); err != nil {
		t.Fatalf("a space was refused: %s", out)
	}
}

func TestTheKindFollowsTheComputer(t *testing.T) {
	s := newShell(t)
	cases := []struct {
		os   string
		env  []string
		want string
	}{
		{"darwin", nil, "launchd"},
		{"linux", nil, "systemd"},
		{"linux", []string{"NO_USER_MANAGER=1"}, "none"},
		{"darwin", []string{"INSTALL_SERVICE=none"}, "none"},
		{"linux", []string{"INSTALL_SERVICE=none"}, "none"},
		{"freebsd", nil, "none"},
		{"darwin", []string{"PATH=/usr/bin/false-only"}, "none"},
	}
	for _, c := range cases {
		out, err := s.run(t, c.os, "svc_kind", c.env...)
		if err != nil || strings.TrimSpace(out) != c.want {
			t.Errorf("%s %v: %q %v, want %s", c.os, c.env, out, err, c.want)
		}
	}
}

// The script stops only a service it wrote, found by its file: run in a home of its own (a test's), it never
// reaches the launchd or systemd of the person running it.
func TestStopTouchesOnlyAServiceItWrote(t *testing.T) {
	s := newShell(t)
	if out, err := s.run(t, "darwin", `svc_stop /nowhere/daemon`); err != nil || s.calls() != "" {
		t.Fatalf("with no service file: %v %s calls %q", err, out, s.calls())
	}
	if _, err := s.run(t, "darwin", `svc_install launchd /opt/daemon && svc_install systemd /opt/daemon`); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(s.home, "calls"))
	if out, err := s.run(t, "darwin", `svc_stop /nowhere/daemon`); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	want := "launchctl bootout gui/" + strconv.Itoa(os.Getuid()) + "/" + Label + "\nsystemctl --user stop " + Unit + "\n"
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
