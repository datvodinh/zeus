package fleet

import (
	"errors"
	"slices"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

func settingsOf(t *testing.T, app *stack.App, name string) *pb.Machine {
	t.Helper()
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("no machine %s", name)
	return nil
}

func set(app *stack.App, id string, s *pb.MachineSettings) error {
	_, err := app.Try(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: id, Decision: "update", Settings: s}})
	return err
}

func reason(err error) string {
	if re, ok := errors.AsType[*stack.RPCError](err); ok {
		return re.Reason
	}
	return ""
}

// A flag on the computer wins over its page and the row says so; a computer that locks its settings takes none, and
// one whose daemon is from before settings says nothing of them and takes none either.
func TestAFlagWinsOverThePage(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	b.Pair(app, stack.MachineOpts{Name: "flag-box", ExtraEnv: []string{stack.EditorsOnPath(t)}, Args: []string{"-editor", stack.Bin(t, "openvscode-server")}})
	lock := b.Pair(app, stack.MachineOpts{Name: "lock-box", ExtraEnv: []string{stack.EditorsOnPath(t)}, NoIdleFlag: true, Args: []string{"-lock-settings"}})
	app.StepUp()
	code, five := "code-server", int32(5)

	m := settingsOf(t, app, "flag-box")
	if !m.Editor || m.Settings.GetApplied().GetEditor() != "openvscode-server" || !slices.Equal(m.Settings.GetLocal(), []string{"editor", "desktops", "idle"}) {
		t.Fatalf("flag-box: editor %v, settings %v", m.Editor, m.Settings)
	}
	for _, s := range []*pb.MachineSettings{{Editor: &code}, {IdleMinutes: &five}} {
		if err := set(app, m.Id, s); reason(err) != "local" {
			t.Errorf("a setting a flag holds: %v, want a refusal with reason local", err)
		}
	}
	m = settingsOf(t, app, "lock-box")
	if !m.Settings.GetLocked() || m.Editor {
		t.Fatalf("lock-box: editor %v, settings %v", m.Editor, m.Settings)
	}
	if err := set(app, m.Id, &pb.MachineSettings{IdleMinutes: &five}); reason(err) != "locked" {
		t.Errorf("a locked computer: %v, want a refusal with reason locked", err)
	}

	lock.Proc.Stop()
	lock.Raw(b)
	if m = settingsOf(t, app, "lock-box"); m.Settings != nil {
		t.Fatalf("a daemon that said nothing of settings shows %v", m.Settings)
	}
	if err := set(app, m.Id, &pb.MachineSettings{IdleMinutes: &five}); reason(err) != "version" {
		t.Errorf("a daemon from before settings: %v, want a refusal with reason version", err)
	}
}

// What you choose while a computer is away holds once it is back, and its daemon keeps it: started with the broker
// gone and the page's choice with it, it still offers what you chose before. A flag given later wins again.
func TestSettingsReachAWorkerThatWasAway(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{Editor: true})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	box := b.Pair(app, stack.MachineOpts{Name: "box", ExtraEnv: []string{stack.EditorsOnPath(t)}, NoIdleFlag: true})
	row := func() *pb.Machine { return settingsOf(t, app, "box") }
	id := row().Id
	online := func(want bool) {
		t.Helper()
		stack.Eventually(t, 20*time.Second, "box online or not", func() bool { return row().Online == want })
	}
	holds := func(editor string, idle int32) {
		t.Helper()
		stack.Eventually(t, 20*time.Second, "box holds "+editor, func() bool {
			a := row().Settings.GetApplied()
			return a.GetEditor() == editor && a.GetIdleMinutes() == idle
		})
	}
	holds("off", 10)

	box.Proc.Stop()
	online(false)
	app.StepUp()
	code, thirty := "code-server", int32(30)
	if err := set(app, id, &pb.MachineSettings{Editor: &code, IdleMinutes: &thirty}); err != nil {
		t.Fatal(err)
	}
	if s := row().Settings; s.GetChosen().GetEditor() != code || s.GetApplied().GetEditor() != "off" {
		t.Fatalf("while it is away: %v, want chosen and applied to differ", s)
	}
	box.Run()
	holds("code-server", 30)

	// The hello of a daemon that started alone already carries what was chosen before.
	box.Proc.Stop()
	online(false)
	b.SQL(`UPDATE machines SET facts = facts - 'settings' - 'settingsSaid' WHERE id = $1`, id)
	box.Run()
	app.Wait("fleet", 20*time.Second, "box back with its own copy", func(ev *pb.StreamEvent) bool {
		m := ev.GetComputer().GetMachine()
		return ev.Kind == "computer.joined" && m.GetName() == "box" && m.Settings.GetApplied().GetEditor() == "code-server" && m.Settings.GetApplied().GetIdleMinutes() == 30
	})

	box.Proc.Stop()
	online(false)
	box.SetArgs("-idle", "2m")
	box.Run()
	holds("off", 2)
}
