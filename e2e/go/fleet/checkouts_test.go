package fleet

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// A checkout given on the page is where a thread in its repository works; taken away, the next thread works in the
// computer's own clone. The daemon says which repository a folder is, and why it refuses one.
func TestACheckoutAddedOnThePageIsUsed(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	pr := app.Do(&pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Web", Repository: "acme/web"}}).GetProject().GetProject()
	app.Subscribe("chat:" + pr.Id)
	b.StartCoordinator(kit.CoordStart)
	box := b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: `{"rules":[{"match":["start:"],"steps":[{"text":"Done."}]}]}`})
	id := machineID(app, "box")
	checkout, plain := b.GitHub.Checkout("acme/web"), t.TempDir()
	choose := func(paths ...string) {
		t.Helper()
		c := &pb.MachineCheckouts{}
		for _, p := range paths {
			c.Checkouts = append(c.Checkouts, &pb.MachineCheckout{Path: p})
		}
		if err := set(app, id, &pb.MachineSettings{Checkouts: c}); err != nil {
			t.Fatal(err)
		}
	}
	offers := func(want ...string) *pb.MachineSettingsState {
		t.Helper()
		var m *pb.Machine
		stack.Eventually(t, 20*time.Second, "box offers its checkouts", func() bool {
			m = settingsOf(t, app, "box")
			return slices.Equal(m.Repos, want)
		})
		return m.Settings
	}
	// worksIn starts a thread and says where its worktree comes from.
	worksIn := func(text string) string {
		t.Helper()
		th := kit.StartThread(t, app, pr.Id, text)
		kit.WaitFinished(t, app, th.Id, 1)
		b, err := os.ReadFile(filepath.Join(box.State, "work", th.Id, ".git"))
		if err != nil {
			t.Fatalf("%s has no worktree: %v", text, err)
		}
		return string(b)
	}

	app.StepUp()
	choose(checkout, plain)
	st := offers("acme/web")
	if a := st.Applied.Checkouts.Checkouts; len(a) != 1 || a[0].Path != checkout || !strings.Contains(st.Errors["checkouts:"+plain], "no git repository") {
		t.Fatalf("box says %v", st)
	}
	if from := worksIn("start: one"); !strings.Contains(from, checkout) {
		t.Fatalf("the first thread works in %s, want one of %s", from, checkout)
	}
	choose()
	offers()
	if from := worksIn("start: two"); !strings.Contains(from, filepath.Join("work", "repos", "acme", "web")) {
		t.Fatalf("the second thread works in %s, want the computer's own clone", from)
	}
}
