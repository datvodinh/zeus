package fleet

import (
	"fmt"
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

func runOut(t *testing.T, bin string, args ...string) string {
	t.Helper()
	out, err := exec.Command(bin, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", filepath.Base(bin), args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// A daemon updates itself from the broker's downloads folder, but only to a release signed with the key it pinned at
// install: it refuses a downgrade, another key and a binary that does not match, and when a new version does not
// connect in time it puts the previous binary back and never tries that version again. The previous binary is kept
// as daemon.old.
func TestDaemonSelfUpdate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the broken release is a shell script")
	}
	rel := stack.Bin(t, "release")
	keys := t.TempDir()
	key, other := filepath.Join(keys, "release.key"), filepath.Join(keys, "other.key")
	pub := runOut(t, rel, "keygen", "-out", key)
	otherPub := runOut(t, rel, "keygen", "-out", other)
	if b, _ := os.ReadFile(key); strings.Contains(string(b), pub) {
		t.Fatal("the key file holds the public key, not the private one")
	}

	installed := t.TempDir()
	self := stack.DaemonAt(t, "1.0.0", installed, "daemon")
	t.Cleanup(func() { _ = exec.Command("pkill", "-f", installed).Run() })
	dl := t.TempDir()
	name := "daemon-" + runtime.GOOS + "-" + runtime.GOARCH
	stack.DaemonAt(t, "1.1.0", dl, name)
	if out := runOut(t, rel, "sign", "-key", key, "-version", "1.1.0", dl); out != "signed 1 binaries as 1.1.0" {
		t.Fatalf("sign: %s", out)
	}

	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", pub}})
	br, app := b.Owner()
	app.Subscribe("fleet")
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Daemon: self, Args: []string{"-release-key", pub, "-update-health", "5s"}})
	machine := func(a *stack.App) *pb.Machine {
		for _, mc := range a.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if mc.Name == "box" {
				return mc
			}
		}
		return nil
	}
	log := func() string { return m.Proc.Output() }

	// 1. The newer signed release takes over; the old process exits and its binary stays as daemon.old.
	stack.Eventually(t, 60*time.Second, "box on 1.1.0", func() bool {
		mc := machine(app)
		return mc != nil && mc.Online && mc.Version == "1.1.0"
	})
	if err := m.Proc.Wait(15 * time.Second); err != nil {
		t.Fatalf("the old daemon did not exit cleanly: %v\n%s", err, log())
	}
	if v := runOut(t, self, "version"); v != "daemon 1.1.0" {
		t.Fatalf("installed binary %q", v)
	}
	if v := runOut(t, self+".old", "version"); v != "daemon 1.0.0" {
		t.Fatalf("kept binary %q", v)
	}
	if pinned, _ := os.ReadFile(filepath.Join(m.State, "release.pub")); strings.TrimSpace(string(pinned)) != pub {
		t.Fatalf("pinned key %q", pinned)
	}
	if !strings.Contains(log(), `msg=updated from=1.0.0 to=1.1.0`) {
		t.Fatalf("log:\n%s", log())
	}

	// The number is this test's own: another suite can run on the same computer.
	never := fmt.Sprintf("sleep %d", 100_000+os.Getpid())
	// offer replaces the downloads folder with one release and restarts the broker, with brokerFlags from then on,
	// so the daemon is offered it.
	offer := func(version, signWith string, tamper, broken bool, brokerFlags ...string) *stack.App {
		t.Helper()
		_ = os.Remove(filepath.Join(dl, name))
		if broken {
			if err := os.WriteFile(filepath.Join(dl, name), []byte("#!/bin/sh\n"+never+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		} else {
			stack.DaemonAt(t, version, dl, name)
		}
		runOut(t, rel, "sign", "-key", signWith, "-version", version, dl)
		if tamper {
			f, err := os.OpenFile(filepath.Join(dl, name), os.O_APPEND|os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = f.WriteString("tampered")
			_ = f.Close()
		}
		b.RestartWith(brokerFlags...)
		a := br.Open()
		stack.Eventually(t, 60*time.Second, "box back online", func() bool { mc := machine(a); return mc != nil && mc.Online })
		return a
	}
	expectLog := func(what, want string) {
		t.Helper()
		stack.Eventually(t, 30*time.Second, what, func() bool { return strings.Contains(log(), want) })
	}

	// 2. A downgrade, another key and a binary that does not match the signature are refused. The broker checks the
	// release too: one signed by another key is offered only by a broker that trusts that key, and the daemon still
	// refuses it; a binary that does not match is never served or offered.
	offer("1.0.0", key, false, false)
	expectLog("downgrade refused", `msg="update refused: refusing to downgrade" from=1.1.0 to=1.0.0`)
	offer("1.2.0", other, false, false, "-release-key", otherPub)
	expectLog("wrong key refused", `msg="update refused: not signed by the release key"`)
	a := offer("1.2.0", key, true, false, "-release-key", pub)
	stack.Eventually(t, 30*time.Second, "the broker refuses the tampered binary", func() bool {
		return strings.Contains(b.Proc.Output(), "does not match the signed release")
	})
	if mc := machine(a); mc.Version != "1.1.0" {
		t.Fatalf("version after refusals %q", mc.Version)
	}

	// 3. A release that never connects is rolled back after the health window, and not tried again.
	a = offer("1.3.0", key, false, true)
	expectLog("rolled back", `msg="update rolled back" version=1.3.0 why="no healthy connection within 5s"`)
	stack.Eventually(t, 60*time.Second, "box back on 1.1.0", func() bool {
		mc := machine(a)
		l := log()
		i := strings.Index(l, "update rolled back")
		return mc != nil && mc.Online && mc.Version == "1.1.0" && i >= 0 && strings.Contains(l[i:], "msg=connected")
	})
	if v := runOut(t, self, "version"); v != "daemon 1.1.0" {
		t.Fatalf("binary after rollback %q", v)
	}
	if out, _ := exec.Command("pgrep", "-f", never).Output(); len(out) > 0 {
		t.Fatalf("the broken release still runs: %s", out)
	}
	b.Restart()
	br.Open()
	expectLog("not retried", `msg="update skipped: this version failed here before" version=1.3.0`)
}

const workerHoldsAnUpdate = `{"rules":[{"match":["start: command"],"steps":[
 {"tool":"Bash","input":{"command":"echo began >> ran.txt; while [ ! -e ../go ]; do sleep 0.1; done; echo ended >> ran.txt","description":"Run it"}},
 {"text":"It ran."}]}]}`

// A run of today's core ends with its daemon, so an update waits until there is none.
func TestAnUpdateWaitsForARun(t *testing.T) {
	rel, key := stack.Bin(t, "release"), filepath.Join(t.TempDir(), "release.key")
	pub := runOut(t, rel, "keygen", "-out", key)
	installed, dl := t.TempDir(), t.TempDir()
	self := stack.DaemonAt(t, "1.0.0", installed, "daemon")
	t.Cleanup(func() { _ = exec.Command("pkill", "-f", installed).Run() })
	offer := func(version string) {
		stack.DaemonAt(t, version, dl, "daemon-"+runtime.GOOS+"-"+runtime.GOARCH)
		runOut(t, rel, "sign", "-key", key, "-version", version, dl)
	}
	offer("1.0.0")
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", pub}})
	br, app := b.Owner()
	b.StartCoordinator(kit.CoordStart)
	p := kit.NewProject(t, app, "Update")
	m := b.Pair(app, stack.MachineOpts{
		Name: "box", Role: "code", Daemon: self, Args: []string{"-release-key", pub}, Idle: 2 * time.Second,
		Scenario: workerHoldsAnUpdate, ExtraEnv: []string{"AGENT_CORE=0"},
	})
	version := func(a *stack.App) string {
		for _, mc := range a.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if mc.Name == "box" && mc.Online {
				return mc.Version
			}
		}
		return ""
	}
	th := kit.StartThread(t, app, p.Id, "start: command")
	ran := func() string {
		out, _ := os.ReadFile(filepath.Join(m.State, "work", th.Id, "ran.txt"))
		return string(out)
	}
	stack.Eventually(t, 30*time.Second, "the command runs", func() bool { return ran() == "began\n" })

	offer("1.1.0")
	b.Restart()
	app = br.Open()
	stack.Eventually(t, 60*time.Second, "the new version is here", func() bool {
		_, err := os.Stat(self + ".new")
		return err == nil && version(app) != ""
	})
	time.Sleep(2 * time.Second)
	if v := version(app); v != "1.0.0" || ran() != "began\n" {
		t.Fatalf("in the middle of the command it is on %q, and the command wrote %q", v, ran())
	}
	if err := os.WriteFile(filepath.Join(m.State, "work", "go"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 60*time.Second, "box on 1.1.0", func() bool { return version(app) == "1.1.0" })
	if ran() != "began\nended\n" {
		t.Errorf("the command wrote %q", ran())
	}
}
