package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common"
	"example.com/app/shared/common/toolsock"
	"example.com/app/worker/daemon"
)

// mainVar makes the test binary the daemon command itself: main runs with the arguments it was given.
const mainVar = "DAEMON_TEST_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(mainVar) != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// daemonCmd runs the command with stdin and returns what it printed and its exit code.
func daemonCmd(t *testing.T, stdin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), mainVar+"=1", "DAEMON_STATE_DIR="+t.TempDir())
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
	case err != nil:
		t.Fatalf("daemon %v: %v", args, err)
	}
	return out.String(), errb.String(), code
}

func TestDefaultStateIsTheVariableOrAFolderUnderTheUsersConfig(t *testing.T) {
	t.Setenv("DAEMON_STATE_DIR", "/somewhere/else")
	if got := defaultState(); got != "/somewhere/else" {
		t.Fatalf("defaultState = %q with the variable set", got)
	}
	t.Setenv("DAEMON_STATE_DIR", "")
	if got := defaultState(); filepath.Base(got) != "app-daemon" {
		t.Fatalf("defaultState = %q, want a folder named app-daemon", got)
	}
}

func TestVersionPrintsTheBuiltVersion(t *testing.T) {
	t.Parallel()
	out, _, code := daemonCmd(t, "", "version")
	if code != 0 || out != "daemon "+common.Version+"\n" {
		t.Fatalf("version exited %d and printed %q", code, out)
	}
}

func TestCommandsThatAreNotOnesPrintTheUsage(t *testing.T) {
	t.Parallel()
	for name, args := range map[string][]string{
		"no command":               nil,
		"an unknown command":       {"start"},
		"pair without a code":      {"pair", "https://broker.example"},
		"pair with too much":       {"pair", "a", "b", "c"},
		"reach without an address": {"reach"},
		"reach with two":           {"reach", "a", "b"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out, stderr, code := daemonCmd(t, "", args...)
			if code != 2 || !strings.Contains(stderr, "usage:") || out != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
			}
		})
	}
}

func TestRunFailsOnACommandsFileItCannotRead(t *testing.T) {
	t.Parallel()
	_, stderr, code := daemonCmd(t, "", "run", "-commands", filepath.Join(t.TempDir(), "missing.json"))
	if code != 1 || !strings.Contains(stderr, "error:") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}

func TestHookDeniesWithoutAnAnswer(t *testing.T) {
	t.Parallel()
	dir, err := os.MkdirTemp("", "hook") //nolint:usetesting // t.TempDir is too long a path for a unix socket on macOS
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := func(name string, says toolsock.Response) string {
		s, err := toolsock.Listen(t.Context(), filepath.Join(dir, name), func(context.Context, toolsock.Request) toolsock.Response { return says })
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		return filepath.Join(dir, name)
	}
	for name, at := range map[string]string{
		"nobody is there":   filepath.Join(dir, "none"),
		"it is an error":    sock("error", toolsock.Response{Error: "unknown op"}),
		"it says something": sock("text", toolsock.Response{Text: "yes"}),
	} {
		out, _, code := daemonCmd(t, `{"tool_name":"Bash","tool_input":{"command":"rm -rf /"}}`, "hook", "-sock", at)
		var res struct {
			H struct {
				Decision string `json:"permissionDecision"`
				Reason   string `json:"permissionDecisionReason"`
			} `json:"hookSpecificOutput"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
			t.Fatalf("%s: the hook exited with %d and printed %q: %v", name, code, out, err)
		}
		if res.H.Decision != "deny" || !strings.HasPrefix(res.H.Reason, "The approval service is unreachable: ") {
			t.Fatalf("%s: the hook answered %+v: with no one to ask, a tool call must be denied", name, res.H)
		}
	}
}

func TestGitCredentialPrintsNothingWhenThereIsNoCredential(t *testing.T) {
	t.Parallel()
	sock := filepath.Join(t.TempDir(), "none.sock")
	for name, c := range map[string]struct {
		stdin string
		args  []string
	}{
		"the socket is unreachable": {"protocol=https\nhost=github.com\n\n", []string{"git-credential", "-sock", sock, "get"}},
		"git stores a credential":   {"protocol=https\nhost=github.com\npassword=x\n\n", []string{"git-credential", "-sock", sock, "store"}},
		"git erases a credential":   {"", []string{"git-credential", "-sock", sock, "erase"}},
		"no operation":              {"", []string{"git-credential", "-sock", sock}},
		"input that is no request":  {strings.Repeat("x", 1<<20), []string{"git-credential", "-sock", sock, "get"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out, _, code := daemonCmd(t, c.stdin, c.args...)
			if code != 0 || out != "" {
				t.Fatalf("exit %d, printed %q: git must be left to ask elsewhere", code, out)
			}
		})
	}
}

func TestGitIsToldWhyARepositoryHasNoSignIn(t *testing.T) {
	t.Parallel()
	dir, err := os.MkdirTemp("", "cred") //nolint:usetesting // t.TempDir is too long a path for a unix socket on macOS
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	for name, c := range map[string]struct{ says, out, stderr string }{
		"none":  {`{}`, "", noSignIn},
		"given": {`{"username":"x","password":"p"}`, "username=x\npassword=p\n", ""},
	} {
		at := filepath.Join(dir, name)
		s, err := toolsock.Listen(t.Context(), at, func(context.Context, toolsock.Request) toolsock.Response { return toolsock.Response{Text: c.says} })
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		out, stderr, code := daemonCmd(t, "protocol=https\nhost=github.com\npath=other/repo.git\n\n", "git-credential", "-sock", at, "get")
		if code != 0 || out != c.out || strings.TrimSpace(stderr) != c.stderr {
			t.Errorf("%s: exit %d, printed %q and said %q", name, code, out, stderr)
		}
	}
}

// `daemon paired` answers the install script's --service: a sentence and exit 1 on a computer that has not paired,
// and no key made there; exit 0 once machine.json and the certificate are in place.
func TestPairedAnswersWithoutMakingAKey(t *testing.T) {
	t.Setenv("DAEMON_SERVICE", "")
	dir := t.TempDir()
	_, stderr, code := daemonCmd(t, "", "paired", "-state", dir)
	if code != 1 || !strings.Contains(stderr, daemon.ErrNotPaired.Error()) {
		t.Fatalf("unpaired: exit %d, %q", code, stderr)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("asking made files: %v", entries)
	}
	if err := os.WriteFile(filepath.Join(dir, "machine.json"), []byte(`{"machine_id":"m_1","daemon_url":"wss://x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, code := daemonCmd(t, "", "paired", "-state", dir); code != 1 {
		t.Fatalf("without a certificate: exit %d", code)
	}
	if err := os.WriteFile(filepath.Join(dir, "cert.pem"), []byte("cert"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, stderr, code := daemonCmd(t, "", "paired", "-state", dir); code != 0 {
		t.Fatalf("paired: exit %d %s", code, stderr)
	}
	if err := os.WriteFile(filepath.Join(dir, "machine.json"), []byte(`{"machine_id":"m_1","daemon_url":"wss://x","removed":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"paired", "run"} {
		if _, stderr, code := daemonCmd(t, "", sub, "-state", dir); code != 1 || !strings.Contains(stderr, daemon.ErrRemoved.Error()) {
			t.Fatalf("%s on a removed computer: exit %d %s", sub, code, stderr)
		}
	}
}

// A service manager would start a removed computer's daemon again each time it ended, so there it stays.
func TestUnderAServiceARemovedComputersDaemonStays(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "machine.json"), []byte(`{"machine_id":"m_1","removed":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "run", "-state", dir)
	cmd.Env = append(os.Environ(), mainVar+"=1", "DAEMON_SERVICE=systemd")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	select {
	case err := <-ended:
		t.Fatalf("it ended: %v", err)
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
		if err := <-ended; err == nil {
			t.Error("it had ended by itself before it was killed")
		}
	}
}

// `daemon setup` is how the install script ends: outside a service it names the command that installs one, with
// the address the script passed; under one it does not.
func TestSetupPrintsTheServiceCommandOutsideAService(t *testing.T) {
	t.Setenv("DAEMON_SERVICE", "")
	out, stderr, code := daemonCmd(t, "", "setup", "-install-url", "https://b.example.com")
	if code != 0 || !strings.Contains(out, "Finish setup:\n  - It won't come back after a reboot.") ||
		!strings.Contains(out, "curl -fsSL https://b.example.com/v1/install.sh | sh -s -- --service") {
		t.Fatalf("exit %d\n%s%s", code, out, stderr)
	}
	t.Setenv("DAEMON_SERVICE", "launchd")
	if out, _, _ := daemonCmd(t, "", "setup", "-install-url", "https://b.example.com"); strings.Contains(out, "--service") {
		t.Fatalf("under a service:\n%s", out)
	}
}
