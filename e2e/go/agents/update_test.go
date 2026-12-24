package agents

import (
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

const workerUpdated = `{"rules":[
 {"match":["and one more thing"],"steps":[{"text":"That too."}]},
 {"match":["start: rests"],"steps":[{"text":"I rest."}]},
 {"match":["start: command"],"steps":[
   {"text":"I run it."},
   {"tool":"Bash","input":{"command":"echo began >> ran.txt; while [ ! -e ../go ]; do sleep 0.1; done; echo ended >> ran.txt","description":"Run it"}},
   {"text":"It ran."}]}
]}`

const download = "daemon-" + runtime.GOOS + "-" + runtime.GOARCH

// outdated is a computer on version 1.0.0 with two agents: one is in the middle of a command, and one rests.
type outdated struct {
	*durable
	works, rests       *pb.Thread
	releases, key, bin string
}

func release(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command(stack.Bin(t, "release"), args...).CombinedOutput()
	if err != nil {
		t.Fatalf("release %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newUpdated(t *testing.T, supervised bool, args ...string) *outdated {
	t.Helper()
	installed, releases, key := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "release.key")
	t.Cleanup(func() { _ = exec.Command("pkill", "-f", installed).Run() })
	pub := release(t, "keygen", "-out", key)
	stack.DaemonAt(t, "1.0.0", releases, download) // the broker pairs no computer without one
	release(t, "sign", "-key", key, "-version", "1.0.0", releases)
	y := newDurableWith(t, stack.Options{MoveAfter: time.Minute, Args: []string{"-downloads", releases, "-release-key", pub}}, stack.MachineOpts{
		Scenario: workerUpdated, Daemon: stack.DaemonAt(t, "1.0.0", installed, "daemon"), Args: append(args, "-release-key", pub),
	})
	if supervised {
		y.box.Proc.Stop()
		y.box.RunSupervised()
	}
	u := &outdated{durable: y, releases: releases, key: key, bin: filepath.Join(installed, "daemon")}
	var p *person
	u.rests, p = y.starts("start: rests")
	p.waits(1)
	u.works, _ = y.starts("start: command")
	stack.Eventually(t, 40*time.Second, "the command runs", func() bool { return has(y.box, u.works, "ran.txt") == "began\n" })
	return u
}

// offers has the broker offer version 1.1.0, whose binary make puts at a path.
func (u *outdated) offers(make func(path string)) {
	u.t.Helper()
	make(filepath.Join(u.releases, download))
	release(u.t, "sign", "-key", u.key, "-version", "1.1.0", u.releases)
	u.b.Restart()
	u.app = u.br.Open()
}

// on waits until the computer is there with a version.
func (u *outdated) on(version string) {
	u.t.Helper()
	stack.Eventually(u.t, 60*time.Second, "the computer on "+version, func() bool {
		for _, m := range u.app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if m.Name == u.box.Name {
				return m.Online && m.Version == version
			}
		}
		return false
	})
}

// goOn has both agents go on, and nobody can tell from their threads that anything happened.
func (u *outdated) goOn() {
	u.t.Helper()
	if ran := has(u.box, u.works, "ran.txt"); ran != "began\n" {
		u.t.Fatalf("the command did not go on meanwhile: %q", ran)
	}
	for _, th := range []*pb.Thread{u.works, u.rests} {
		u.app.Subscribe("thread:" + th.Id)
	}
	if err := os.WriteFile(filepath.Join(u.box.State, "work", "go"), nil, 0o600); err != nil {
		u.t.Fatal(err)
	}
	u.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: u.rests.Id, Text: "and one more thing"}})
	kit.WaitFinished(u.t, u.app, u.works.Id, 1)
	kit.WaitFinished(u.t, u.app, u.rests.Id, 2)
	u.one(u.app, u.works, "I run it.", "It ran.")
	u.one(u.app, u.rests, "I rest.", "That too.")
	if ran := has(u.box, u.works, "ran.txt"); ran != "began\nended\n" {
		u.t.Errorf("the command wrote %q", ran)
	}
	if starts := kit.Calls(u.box.Calls(), "start"); len(starts) != 2 {
		u.t.Errorf("the two agents had %d programs", len(starts))
	}
}

// A computer takes a new version while its agents are at it. They go on in the same programs, and nobody waits for them.
func TestAnUpdateWhileAgentsWork(t *testing.T) {
	for name, supervised := range map[string]bool{"by itself": false, "under a service manager": true} {
		t.Run(name, func(t *testing.T) {
			u := newUpdated(t, supervised)
			u.offers(func(path string) { stack.DaemonAt(t, "1.1.0", filepath.Dir(path), filepath.Base(path)) })
			u.on("1.1.0")
			if supervised {
				stack.Eventually(t, 30*time.Second, "a new process", func() bool { return strings.Contains(u.box.Proc.Output(), "supervisor: exit 75") })
				u.on("1.1.0")
			}
			u.goOn()
		})
	}
}

// A new version that does not connect is given up. The last one is back before the agents could go to another computer, and
// they work on.
func TestAnUpdateThatFailsWhileAgentsWork(t *testing.T) {
	u := newUpdated(t, false, "-update-health", "5s")
	u.offers(func(path string) {
		if err := os.WriteFile(path, []byte("#!/bin/sh\nsleep 300\n"), 0o700); err != nil { //nolint:gosec // G306: it is a program
			t.Fatal(err)
		}
	})
	stack.Eventually(t, 60*time.Second, "given up", func() bool { return strings.Contains(u.box.Proc.Output(), "update rolled back") })
	u.on("1.0.0")
	u.goOn()
}
