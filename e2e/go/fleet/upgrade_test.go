package fleet

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// An upgraded broker fetches the signed daemons of its own version and has its computers take them, with nothing put in
// its downloads folder. A computer whose update fails gets no new agents, says why on its page, and works again with the
// next version.
func TestComputersFollowAnUpgradedBroker(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the broken release is a shell script")
	}
	rel, key := stack.Bin(t, "release"), filepath.Join(t.TempDir(), "release.key")
	pub := runOut(t, rel, "keygen", "-out", key)
	name := "daemon-" + runtime.GOOS + "-" + runtime.GOARCH
	releases, dl, installed := t.TempDir(), t.TempDir(), t.TempDir()
	srv := httptest.NewServer(http.FileServer(http.Dir(releases)))
	t.Cleanup(srv.Close)
	release := func(version string, broken bool) {
		t.Helper()
		at := filepath.Join(releases, "v"+version)
		if err := os.MkdirAll(at, 0o700); err != nil {
			t.Fatal(err)
		}
		if !broken {
			stack.DaemonAt(t, version, at, name)
		} else if err := os.WriteFile(filepath.Join(at, name), []byte("#!/bin/sh\nexit 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		runOut(t, rel, "sign", "-key", key, "-version", version, at)
	}

	self := stack.DaemonAt(t, "1.0.0", installed, "daemon")
	t.Cleanup(func() { _ = exec.Command("pkill", "-f", installed).Run() })
	stack.DaemonAt(t, "1.0.0", dl, name)
	runOut(t, rel, "sign", "-key", key, "-version", "1.0.0", dl)
	b := stack.StartBroker(t, stack.Options{Args: []string{"-downloads", dl, "-release-key", pub}})
	br, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repository: "acme/web"}}).GetProject().GetProject()
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{
		Name: "box", Role: "code", Daemon: self, Args: []string{"-release-key", pub, "-update-health", "10s"},
		Scenario: `{"rules":[{"match":["start:"],"steps":[{"text":"Done."}]}]}`,
	})
	upgrade := func(version string) {
		t.Helper()
		b.Upgrade(version, "-release-url", srv.URL+"/v{version}")
		app = br.Open()
		app.Subscribe("fleet", "inbox", "chat:"+pr.Id)
	}
	// becomes waits until every computer is back and box is on a version, held back or not.
	becomes := func(version string, held bool) {
		t.Helper()
		stack.Eventually(t, 90*time.Second, "box on "+version, func() bool {
			is := false
			for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
				if !mc.Online {
					return false
				}
				if mc.Name == "box" {
					says := slices.ContainsFunc(mc.Setup, func(it *pb.SetupItem) bool { return it.Key == "update" })
					is = mc.Version == version && says == held
				}
			}
			return is
		})
	}

	release("1.1.0", false)
	upgrade("1.1.0")
	becomes("1.1.0", false)

	release("1.2.0", true)
	upgrade("1.2.0")
	stack.Eventually(t, 90*time.Second, "1.2.0 given up", func() bool {
		return strings.Contains(m.Proc.Output(), "update rolled back")
	})
	becomes("1.1.0", true)
	th := kit.StartThread(t, app, pr.Id, "start: one")
	if s := kit.WaitState(t, app, pr.Id, th.Id, "paused"); !strings.Contains(s.Reason, "older version of the app") {
		t.Fatalf("the thread waits because: %s", s.Reason)
	}

	release("1.3.0", false)
	upgrade("1.3.0")
	becomes("1.3.0", false)
	app.Subscribe("thread:" + th.Id)
	kit.WaitFinished(t, app, th.Id, 1)
}
