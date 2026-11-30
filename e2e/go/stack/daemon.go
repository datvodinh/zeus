package stack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pb "example.com/app/services/gen/protocolv1"
)

// Machine is a paired daemon with the fake harness.
type Machine struct {
	t        testing.TB
	Name     string
	ID       string
	State    string
	FakeDir  string
	Scenario string
	Proc     *Proc
	args     []string
	env      []string
	pairProc *Proc
	bin      string
}

// MachineOpts describe a machine.
type MachineOpts struct {
	Name     string
	Role     string // computer | code | capability
	Env      string
	Apps     []string
	Repos    map[string]string
	Scenario string // fake harness scenario JSON
	ExtraEnv []string
	Sidecar  string // sidecar command; default the drawn test screen
	// HostScreen is the sidecar command for the computer's real screen; empty leaves it out.
	HostScreen string
	Idle       time.Duration
	// Bins override harness executables (harness=path), e.g. a broken script runner.
	Bins map[string]string
	// HostScripts allows scheduled scripts to run on the host when the computer has no sandbox.
	HostScripts bool
	// Commands is a capability node's commands file (JSON).
	Commands string
	// Daemon runs this daemon binary instead of the built one; Args go to both pair and run.
	Daemon string
	Args   []string
}

// FakeSidecar is the sidecar command for the drawn test screen.
func FakeSidecar() string {
	return "uv run --quiet --project " + filepath.Join(Root, "sidecars", "sandbox") + " python -m sandbox fake"
}

// Pair pairs a new machine through the Inbox and starts its daemon.
func (b *Broker) Pair(app *App, o MachineOpts) *Machine {
	b.t.Helper()
	if o.Role == "" {
		o.Role = "computer"
	}
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: o.Name, Role: o.Role, Env: o.Env}}).GetSetupCode()
	m := b.PairPending(o, sc.Code)
	b.ApprovePairing(app, o.Name)
	if err := m.pairProc.Wait(30 * time.Second); err != nil {
		b.t.Fatalf("pair %s: %v\n%s", o.Name, err, m.pairProc.Output())
	}
	m.Run()
	app.Wait("fleet", 20*time.Second, o.Name+" online", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer()
		return c != nil && c.Machine.GetName() == o.Name && c.Machine.Online
	})
	if o.HostScripts {
		on := true
		for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			if mc.Name == o.Name {
				app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: mc.Id, Decision: "update", HostScripts: &on}})
			}
		}
	}
	return m
}

// PairPending starts `daemon pair` and returns before approval.
func (b *Broker) PairPending(o MachineOpts, code string) *Machine {
	m := &Machine{t: b.t, Name: o.Name, State: b.t.TempDir(), FakeDir: b.t.TempDir(), bin: o.Daemon}
	if m.bin == "" {
		m.bin = Bin(b.t, "daemon")
	}
	m.Scenario = filepath.Join(m.FakeDir, "scenario.json")
	b.t.Cleanup(func() {
		if b.t.Failed() {
			b.t.Logf("---- %s harness calls ----\n%s", m.Name, tail(m.Calls(), 60))
		}
	})
	sce := o.Scenario
	if sce == "" {
		sce = `{"rules":[]}`
	}
	if err := os.WriteFile(m.Scenario, []byte(sce), 0o600); err != nil {
		b.t.Fatal(err)
	}
	sidecar := o.Sidecar
	if sidecar == "" {
		sidecar = FakeSidecar()
	}
	idle := o.Idle
	if idle == 0 {
		idle = time.Minute
	}
	m.args = []string{"-state", m.State, "-harness-bin", "claude-code=" + Bin(b.t, "claude"), "-harness-bin", "codex=" + Bin(b.t, "codex"), "-harness-bin", "opencode=" + Bin(b.t, "opencode"), "-harness-bin", "gemini-cli=" + Bin(b.t, "gemini"), "-harness-bin", "grok-build=" + Bin(b.t, "grok"), "-sidecar", sidecar, "-idle", idle.String()}
	if o.HostScreen != "" {
		m.args = append(m.args, "-host-screen", o.HostScreen)
	}
	for k, v := range o.Bins {
		m.args = append(m.args, "-harness-bin", k+"="+v)
	}
	for _, a := range o.Apps {
		m.args = append(m.args, "-app", a)
	}
	if o.Commands != "" {
		f := filepath.Join(m.FakeDir, "commands.json")
		if err := os.WriteFile(f, []byte(o.Commands), 0o600); err != nil {
			b.t.Fatal(err)
		}
		m.args = append(m.args, "-commands", f)
	}
	for k, v := range o.Repos {
		m.args = append(m.args, "-repo", k+"="+v)
	}
	m.args = append(m.args, o.Args...)
	m.env = append([]string{"FAKE_SCENARIO=" + m.Scenario, "FAKE_STATE=" + m.FakeDir, "CODEX_HOME=" + b.t.TempDir()}, o.ExtraEnv...)
	m.pairProc = Start(b.t, "pair-"+o.Name, m.bin, m.env, append([]string{"pair"}, append(m.args, b.DaemonURL, code)...)...)
	return m
}

// ApprovePairing allows the pending "pair" Inbox item for a machine name.
func (b *Broker) ApprovePairing(app *App, name string) {
	b.t.Helper()
	var id string
	Eventually(b.t, 20*time.Second, "pairing request in the Inbox", func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Action == "pair" && strings.Contains(a.Detail, name) {
				id = a.Id
				return true
			}
		}
		return false
	})
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: id, Decision: "allow", Scope: "once"}})
}

// Run starts (or restarts) the daemon.
func (m *Machine) Run() {
	m.Proc = Start(m.t, "daemon-"+m.Name, m.bin, m.env, append([]string{"run"}, m.args...)...)
}

// SetScenario replaces the fake harness script (read at each harness start).
func (m *Machine) SetScenario(s string) {
	if err := os.WriteFile(m.Scenario, []byte(s), 0o600); err != nil {
		m.t.Fatal(err)
	}
}

// Calls returns what the fake harness recorded (turns, hooks, MCP calls).
func (m *Machine) Calls() string {
	b, _ := os.ReadFile(filepath.Join(m.FakeDir, "calls.jsonl"))
	return string(b)
}

// Coordinator is the coordinator service with the fake host.
type Coordinator struct {
	Proc     *Proc
	FakeDir  string
	Scenario string
}

// StartCoordinator runs the coordinator against the broker.
func (b *Broker) StartCoordinator(scenario string, extraEnv ...string) *Coordinator {
	c := &Coordinator{FakeDir: b.t.TempDir()}
	c.Scenario = filepath.Join(c.FakeDir, "scenario.json")
	if err := os.WriteFile(c.Scenario, []byte(scenario), 0o600); err != nil {
		b.t.Fatal(err)
	}
	env := append([]string{"FAKE_SCENARIO=" + c.Scenario, "FAKE_STATE=" + c.FakeDir, "COORDINATOR_HOME=" + b.t.TempDir()}, extraEnv...)
	c.Proc = Start(b.t, "coordinator", Bin(b.t, "coordinator"), env,
		"-broker", b.URL, "-token-file", filepath.Join(b.DataDir, "coordinator-token"), "-harness-bin", "claude-code="+Bin(b.t, "claude"), "-harness-bin", "codex="+Bin(b.t, "codex"), "-harness-bin", "opencode="+Bin(b.t, "opencode"), "-harness-bin", "gemini-cli="+Bin(b.t, "gemini"), "-harness-bin", "grok-build="+Bin(b.t, "grok"))
	b.t.Cleanup(func() {
		if b.t.Failed() {
			b.t.Logf("---- coordinator host calls ----\n%s", tail(c.Calls(), 60))
		}
	})
	return c
}

// Calls returns what the fake host recorded.
func (c *Coordinator) Calls() string {
	b, _ := os.ReadFile(filepath.Join(c.FakeDir, "calls.jsonl"))
	return string(b)
}

// PairWait waits for `daemon pair` to end.
func (m *Machine) PairWait(d time.Duration) error { return m.pairProc.Wait(d) }

// PairOutput is what `daemon pair` printed.
func (m *Machine) PairOutput() string { return m.pairProc.Output() }

// StopPair kills `daemon pair` where it is (a terminal closed before you approved).
func (m *Machine) StopPair() { m.pairProc.Kill() }

// PairAgain runs `daemon pair` again for the same machine (same key and state folder) with another setup code.
func (m *Machine) PairAgain(b *Broker, code string) {
	m.pairProc = Start(m.t, "pair-again-"+m.Name, m.bin, m.env, append([]string{"pair"}, append(m.args, b.DaemonURL, code)...)...)
}
