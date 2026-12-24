package desktops

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func box(app *stack.App) *pb.Machine {
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == "box" {
			return m
		}
	}
	return nil
}

func set(t *testing.T, app *stack.App, s *pb.MachineSettings) {
	t.Helper()
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: box(app).Id, Decision: "update", Settings: s}})
}

// A computer with the sidecar and Docker offers desktops with no flag. Turned off on its page, the next agent has
// none, while the one that has one keeps it to the end; on again, the next has one.
func TestDesktopsFollowThePage(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Web")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerDesktop, NoSidecarFlag: true, ExtraEnv: []string{stack.SidecarOnPath(t)}})
	offers := func(on bool) {
		t.Helper()
		stack.Eventually(t, 20*time.Second, "box offers desktops or not", func() bool {
			r := box(app)
			return r.GetScreen().GetSandbox() == on && r.Settings.GetApplied().GetDesktops() == on
		})
	}
	typed := func() int {
		n := 0
		for _, c := range kit.Calls(m.Calls(), "mcp") {
			if images, _ := c["images"].(float64); c["tool"] == "computer_type" && images == 1 {
				n++
			}
		}
		return n
	}
	offers(true)
	if s := box(app).Settings; !s.DesktopsFound || s.Chosen.Desktops != nil {
		t.Fatalf("before a choice: %v", s)
	}

	first := kit.StartThread(t, app, pr.Id, "start: browse")
	desktopEvent(app, "the first agent's desktop", func(c *pb.DesktopChanged) bool { return c.Desktop.Thread == first.Id && c.Desktop.State == "ready" })
	on, off := true, false
	set(t, app, &pb.MachineSettings{Desktops: &off})
	offers(false)
	kit.WaitFinished(t, app, first.Id, 1)
	if n := typed(); n != 1 {
		t.Fatalf("the agent that had a desktop typed on it %d times, want 1", n)
	}

	second := kit.StartThread(t, app, pr.Id, "start: browse again")
	kit.WaitFinished(t, app, second.Id, 1)
	if n := typed(); n != 1 {
		t.Fatal("an agent had a desktop after they were turned off")
	}

	set(t, app, &pb.MachineSettings{Desktops: &on})
	offers(true)
	third := kit.StartThread(t, app, pr.Id, "start: browse once more")
	kit.WaitFinished(t, app, third.Id, 1)
	if n := typed(); n != 2 {
		t.Fatalf("typed %d times, want the third agent on a desktop again", n)
	}
}

// A sandboxed script sees a checkout given on the page, read only, and not the folder beside it.
func TestASandboxedScriptSeesACheckoutFromThePageOnly(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Ops")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code"})
	if !box(app).Sandbox {
		if os.Getenv("E2E_SANDBOX") != "" {
			t.Fatal("no sandbox in tools/verify/sandbox.sh's container")
		}
		t.Skip("bubblewrap cannot make a sandbox on this computer")
	}
	parent := t.TempDir()
	checkout, beside := filepath.Join(parent, "web"), filepath.Join(parent, "beside")
	if out, err := exec.Command("git", "init", "-q", checkout).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	for _, f := range []string{filepath.Join(checkout, "words.txt"), filepath.Join(beside, "words.txt")} {
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("from "+filepath.Base(filepath.Dir(f))), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	app.StepUp()
	set(t, app, &pb.MachineSettings{Checkouts: &pb.MachineCheckouts{Checkouts: []*pb.MachineCheckout{{Path: checkout}}}})
	stack.Eventually(t, 20*time.Second, "box offers the checkout", func() bool { return slices.Equal(box(app).Repos, []string{"web"}) })

	sc := kit.SetSchedule(t, app, &pb.Schedule{
		Project: pr.Id, Name: "Look", Every: "6h", Kind: "script", Notify: "never",
		Run: "cat " + checkout + "/words.txt; echo; cat " + beside + "/words.txt || echo beside-hidden; touch " + checkout + "/x || echo read-only",
	})
	_, _ = kit.ActSchedule(app, sc.Id, "run_now")
	log := kit.WaitRuns(t, app, sc.Id, "the script ran", func(r []*pb.ScheduleRun) bool { return len(r) == 1 && r[0].State == "succeeded" })[0].Log
	if !strings.Contains(log, "from web") || !strings.Contains(log, "beside-hidden") || !strings.Contains(log, "read-only") {
		t.Fatalf("the script saw:\n%s", log)
	}
}
