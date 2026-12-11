package fleet

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// scriptBroker is a broker whose downloads hold this computer's daemon, signed, with one project.
func scriptBroker(t *testing.T) (*stack.Broker, *stack.App) {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the shell installer runs on Linux and macOS")
	}
	dl := t.TempDir()
	bin, err := os.ReadFile(stack.Bin(t, "daemon"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dl, "daemon-"+runtime.GOOS+"-"+runtime.GOARCH), bin, 0o755); err != nil { //nolint:gosec // G306: the daemon download must be executable
		t.Fatal(err)
	}
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", signDownloads(t, dl)}})
	_, app := b.Owner()
	app.Subscribe("fleet")
	return b, app
}

// installer runs one install command in a home of its own. INSTALL_SERVICE=none keeps every run away from the
// launchd or systemd of the person running the tests; the service files themselves are tested in userservice.
type installer struct {
	t    *testing.T
	home string
}

func newInstaller(t *testing.T) *installer {
	t.Helper()
	i := &installer{t: t, home: t.TempDir()}
	t.Cleanup(func() { _ = exec.Command("pkill", "-f", i.bin()).Run() })
	return i
}

func (i *installer) bin() string { return filepath.Join(i.home, "bin", "daemon") }

// start runs command as `sh -c`; wait returns what it printed once it ends.
func (i *installer) start(command string) func() (string, error) {
	i.t.Helper()
	cmd := exec.Command("sh", "-c", command)
	cmd.Env = append(os.Environ(), "HOME="+i.home, "XDG_CONFIG_HOME="+filepath.Join(i.home, ".config"), "INSTALL_DIR="+filepath.Join(i.home, "bin"),
		"INSTALL_SERVICE=none", "PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin")
	out := &strings.Builder{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		i.t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	return func() (string, error) {
		select {
		case err := <-done:
			return out.String(), err
		case <-time.After(60 * time.Second):
			_ = cmd.Process.Kill()
			i.t.Fatalf("install did not finish\n%s", out)
			return "", nil
		}
	}
}

// pair runs the printed command for a new setup code named name, and allows it in the Inbox unless the computer
// was allowed before (its key pairs again without asking).
func (i *installer) pair(b *stack.Broker, app *stack.App, name string, allow bool) string {
	i.t.Helper()
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: name, Role: "code"}}).GetSetupCode()
	wait := i.start(sc.Command)
	if allow {
		b.ApprovePairing(app, name)
	}
	out, err := wait()
	if err != nil {
		i.t.Fatalf("install: %v\n%s", err, out)
	}
	return out
}

// daemons counts the `daemon run` processes of this install's binary.
func (i *installer) daemons() int {
	out, _ := exec.Command("pgrep", "-f", "^"+i.bin()+" run").Output()
	return len(strings.Fields(string(out)))
}

func waitOnline(t *testing.T, app *stack.App, name string) {
	t.Helper()
	stack.Eventually(t, 30*time.Second, name+" online", func() bool { return online(app, name) })
}

// Running the printed command again on the same computer stops the daemon it started before: one daemon, not two.
func TestInstallScriptTwiceLeavesOneDaemon(t *testing.T) {
	b, app := scriptBroker(t)
	i := newInstaller(t)
	i.pair(b, app, "twice", true)
	waitOnline(t, app, "twice")
	if n := i.daemons(); n != 1 {
		t.Fatalf("%d daemons after the first install", n)
	}
	out := i.pair(b, app, "twice", false)
	if !strings.Contains(out, "The daemon is running.") {
		t.Fatalf("second install:\n%s", out)
	}
	waitOnline(t, app, "twice")
	stack.Eventually(t, 10*time.Second, "one daemon", func() bool { return i.daemons() == 1 })
	time.Sleep(2 * time.Second)
	if n := i.daemons(); n != 1 {
		t.Fatalf("%d daemons after the second install", n)
	}
}

// --service on a computer that never paired is refused with a sentence and installs nothing; on one that paired it
// needs no setup code and no approval, and leaves one daemon that connects.
func TestServiceOnlyNeedsAPairedComputer(t *testing.T) {
	b, app := scriptBroker(t)
	command := "curl -fsSL " + b.URL + "/v1/install.sh | sh -s -- --service"

	fresh := newInstaller(t)
	out, err := fresh.start(command)()
	if err == nil || !strings.Contains(out, "This computer is not paired yet: pair it with the command from Machines, then run this again") {
		t.Fatalf("--service on a computer that never paired: %v\n%s", err, out)
	}
	for _, f := range []string{fresh.bin(), fresh.bin() + ".tmp"} {
		if _, err := os.Stat(f); err == nil {
			t.Fatalf("%s left by a refused --service", f)
		}
	}

	i := newInstaller(t)
	i.pair(b, app, "svc", true)
	waitOnline(t, app, "svc")
	out, err = i.start(command)()
	if err != nil || !strings.Contains(out, "The daemon is running.") || strings.Contains(out, "Paired as") {
		t.Fatalf("--service on a paired computer: %v\n%s", err, out)
	}
	waitOnline(t, app, "svc")
	stack.Eventually(t, 10*time.Second, "one daemon", func() bool { return i.daemons() == 1 })
}

// Under a service manager a daemon updates to one process on the new version: the old one stops the healthy trial
// and exits 75, and the manager (here a shell loop) starts the binary at the same path, which is now the new one.
func TestSupervisedDaemonUpdates(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in manager is a shell loop")
	}
	rel := stack.Bin(t, "release")
	key := filepath.Join(t.TempDir(), "release.key")
	pub := runOut(t, rel, "keygen", "-out", key)
	installed := t.TempDir()
	self := stack.DaemonAt(t, "1.0.0", installed, "daemon")
	t.Cleanup(func() { _ = exec.Command("pkill", "-f", installed).Run() })
	dl := t.TempDir()
	name := "daemon-" + runtime.GOOS + "-" + runtime.GOARCH
	stack.DaemonAt(t, "1.0.0", dl, name)
	runOut(t, rel, "sign", "-key", key, "-version", "1.0.0", dl)

	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", pub}})
	br, app := b.Owner()
	app.Subscribe("fleet")
	m := b.Pair(app, stack.MachineOpts{Name: "svc-box", Role: "code", Daemon: self, Args: []string{"-release-key", pub, "-update-health", "5s"}})
	m.Proc.Stop()
	m.RunSupervised()
	waitOnline(t, app, "svc-box")
	count := func() int {
		out, _ := exec.Command("pgrep", "-f", "^"+self+" run").Output()
		return len(strings.Fields(string(out)))
	}

	stack.DaemonAt(t, "1.1.0", dl, name)
	runOut(t, rel, "sign", "-key", key, "-version", "1.1.0", dl)
	b.Restart()
	a := br.Open()
	stack.Eventually(t, 90*time.Second, "svc-box on 1.1.0 from one process", func() bool {
		for _, mc := range a.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if mc.Name == "svc-box" && mc.Online && mc.Version == "1.1.0" {
				return strings.Contains(m.Proc.Output(), "supervisor: exit 75") && count() == 1
			}
		}
		return false
	})
	if v := runOut(t, self, "version"); v != "daemon 1.1.0" {
		t.Fatalf("installed binary %q", v)
	}
	if strings.Contains(m.Proc.Output(), "update rolled back") {
		t.Fatalf("the update rolled back:\n%s", m.Proc.Output())
	}
	time.Sleep(3 * time.Second)
	if n := count(); n != 1 {
		t.Fatalf("%d daemons after the update", n)
	}
	if err := m.Proc.Wait(time.Millisecond); err == nil || !strings.Contains(err.Error(), "still running") {
		t.Fatalf("the manager stopped:\n%s", m.Proc.Output())
	}
}
