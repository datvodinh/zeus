package editor

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func choose(app *stack.App, id, editor string) error {
	_, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{
		Machine: id, Decision: "update", Settings: &pb.MachineSettings{Editor: &editor},
	}})
	return err
}

// A worker started with no editor flag says which editors it found and offers none; you choose one on its page and it
// opens. Turned off, the open editor ends and the next one is refused, and turned on again it opens again.
func TestAnEditorTurnedOnFromThePageOpens(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.Pair(app, stack.MachineOpts{Name: "dev-box", ExtraEnv: []string{stack.EditorsOnPath(t)}})
	row := func() *pb.Machine { return machine(t, app, "dev-box") }
	id := row().Id
	if m := row(); m.Editor || !strings.Contains(strings.Join(m.Settings.GetEditors(), ","), "openvscode-server") || m.Settings.GetApplied().GetEditor() != "off" || !m.Settings.EditorAddress {
		t.Fatalf("before a choice: editor %v, settings %v", m.Editor, m.Settings)
	}
	applied := func(want string) {
		t.Helper()
		stack.Eventually(t, 20*time.Second, "the daemon says "+want, func() bool {
			m := row()
			return m.Settings.GetApplied().GetEditor() == want && m.Editor == (want != "off")
		})
	}

	app.StepUp()
	if err := choose(app, id, "openvscode-server"); err != nil {
		t.Fatal(err)
	}
	applied("openvscode-server")
	s := open(t, app, id)
	if res, page := get(t, http.MethodGet, s.Url, "", nil); res.StatusCode != http.StatusOK || !strings.Contains(page, "Fake editor (openvscode-server)") {
		t.Fatalf("page: %d %s", res.StatusCode, page)
	}

	if err := choose(app, id, "off"); err != nil {
		t.Fatal(err)
	}
	// At once, not when the daemon has answered.
	if _, err := app.Try(&pb.Request_EditorOpen{EditorOpen: &pb.EditorOpen{Machine: id}}); err == nil || !strings.Contains(err.Error(), "offers no editor") {
		t.Fatalf("an editor that was turned off opened: %v", err)
	}
	if res, _ := get(t, http.MethodGet, s.Url, "", nil); res.StatusCode == http.StatusOK {
		t.Fatal("the open editor went on after it was turned off")
	}
	applied("off")

	if err := choose(app, id, "code-server"); err != nil {
		t.Fatal(err)
	}
	applied("code-server")
	if _, page := get(t, http.MethodGet, open(t, app, id).Url, "", nil); !strings.Contains(page, "Fake editor (code-server)") {
		t.Fatalf("the other editor: %s", page)
	}
	if rows := b.Strings(`SELECT detail->>'editor' FROM audit WHERE action = 'machine.settings' ORDER BY id`); strings.Join(rows, ",") != "openvscode-server,off,code-server" {
		t.Fatalf("audit has machine.settings for %v", rows)
	}
}
