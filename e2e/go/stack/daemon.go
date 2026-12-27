package stack

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"example.com/app/e2e/stack/proxy"
	pb "example.com/app/shared/gen/protocolv1"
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
	Apps     []string
	Repos    map[string]string
	Scenario string // fake harness scenario JSON
	ExtraEnv []string
	Sidecar  string // sidecar command; default the drawn test screen
	// HostScreen is the sidecar command for the computer's real screen; empty leaves it out.
	HostScreen string
	// RemoteDesktop gives the computer a remote desktop, with the stand-in capture helper.
	RemoteDesktop bool
	Idle          time.Duration
	// NoIdleFlag starts the daemon with no -idle, so its page may set the time.
	NoIdleFlag bool
	// NoSidecarFlag starts it with no -sidecar: it looks for the sidecar itself (SidecarOnPath).
	NoSidecarFlag bool
	// Bins override harness executables (harness=path), e.g. a broken script runner.
	Bins map[string]string
	// Homes are folders that the daemon has as its own for an agent (harness=path), such as one with a sign-in in it.
	Homes map[string]string
	// HostScripts allows scheduled scripts to run on the host when the computer has no sandbox.
	HostScripts bool
	// Commands is a capability node's commands file (JSON).
	Commands string
	// Daemon runs this daemon binary instead of the built one; Args go to both pair and run.
	Daemon string
	Args   []string
	// OwnRecords has the daemon run its own Postgres for the records of the projects it hosts, as it does on your
	// computers. Left false, the test gives it an empty schema of its own, which is much faster.
	OwnRecords bool
}

// NoModelKeys clears every model key and token variable a daemon reads, whatever the shell running the tests holds.
func NoModelKeys() []string {
	return []string{
		"CLAUDE_CODE_OAUTH_TOKEN=", "ANTHROPIC_AUTH_TOKEN=", "ANTHROPIC_API_KEY=", "OPENAI_API_KEY=", "GEMINI_API_KEY=", "GOOGLE_API_KEY=",
		"OPENROUTER_API_KEY=", "GOOGLE_GENERATIVE_AI_API_KEY=", "XAI_API_KEY=", "GROQ_API_KEY=", "DEEPSEEK_API_KEY=", "MISTRAL_API_KEY=",
		"OPENCODE_API_KEY=",
	}
}

// FakeSidecar is the sidecar command for the drawn test screen.
func FakeSidecar() string {
	return "uv run --quiet --project " + filepath.Join(Root, "worker", "sandbox") + " python -m sandbox fake"
}

// Pair pairs a new machine through the Inbox and starts its daemon.
func (b *Broker) Pair(app *App, o MachineOpts) *Machine {
	b.t.Helper()
	if o.Role == "" {
		o.Role = "computer"
	}
	sc := app.Do(&pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: o.Name, Role: o.Role}}).GetSetupCode()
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
	b.allowMachines(app)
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
	b.t.Cleanup(m.endKeepers)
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
	m.args = []string{"-state", m.State, "-harness-bin", "claude-code=" + Bin(b.t, "claude"), "-harness-bin", "codex=" + Bin(b.t, "codex"), "-harness-bin", "opencode=" + Bin(b.t, "opencode"), "-harness-bin", "gemini-cli=" + Bin(b.t, "gemini"), "-harness-bin", "grok-build=" + Bin(b.t, "grok")}
	if !o.NoSidecarFlag {
		m.args = append(m.args, "-sidecar", sidecar)
	}
	if !o.NoIdleFlag {
		m.args = append(m.args, "-idle", idle.String())
	}
	if o.RemoteDesktop {
		m.args = append(m.args, "-remote-helper", Bin(b.t, "capture-helper"), "-remote-sunshine", "none")
	}
	if o.HostScreen != "" {
		m.args = append(m.args, "-host-screen", o.HostScreen)
	}
	for k, v := range o.Bins {
		m.args = append(m.args, "-harness-bin", k+"="+v)
	}
	for k, v := range o.Homes {
		homes := filepath.Join(m.State, "homes")
		if err := errors.Join(os.MkdirAll(homes, 0o700), os.Symlink(v, filepath.Join(homes, k))); err != nil {
			b.t.Fatal(err)
		}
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
	// A daemon runs its agents on what its own computer is signed in with, read from its environment and from the
	// CLIs' own folders. A test's daemon starts with none of the keys or sign-ins of the person running the tests;
	// a test gives the computer one through ExtraEnv.
	m.env = append([]string{"FAKE_SCENARIO=" + m.Scenario, "FAKE_STATE=" + m.FakeDir, "CODEX_HOME=" + b.t.TempDir(), "CLAUDE_CONFIG_DIR=" + b.t.TempDir()}, NoModelKeys()...)
	// No bucket mount unless a test asks for one; one that does reuses the rclone downloaded for the tests before.
	m.env = append(m.env, "DAEMON_RCLONE=off", "DAEMON_RCLONE_DIR="+rcloneCache())
	m.env = append(m.env, o.ExtraEnv...)
	if !o.OwnRecords && o.Role != "capability" {
		m.env = append(m.env, "DAEMON_RECORDS_URL="+b.recordsURL())
	}
	m.pairProc = Start(b.t, "pair-"+o.Name, m.bin, m.env, append([]string{"pair"}, append(m.args, b.DaemonURL, code)...)...)
	return m
}

// ApprovePairing allows the pending "pair" Inbox item for a machine name, stepping up first as the apps do.
func (b *Broker) ApprovePairing(app *App, name string) {
	b.t.Helper()
	var id string
	Eventually(b.t, 20*time.Second, "pairing request in the Inbox", func() bool {
		for _, a := range app.Do(&pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}).GetApprovals().GetApprovals() {
			if a.Action == "pair" && a.Status == "pending" && strings.Contains(a.Detail, name) {
				id = a.Id
				return true
			}
		}
		return false
	})
	app.StepUp()
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: id, Decision: "allow", Scope: "once"}})
}

// EditorsOnPath is the environment of a computer with the stand-in editors installed.
func EditorsOnPath(t testing.TB) string {
	return "PATH=" + filepath.Dir(Bin(t, "code-server")) + string(os.PathListSeparator) + os.Getenv("PATH")
}

// SidecarOnPath is the environment of a computer with the sandbox sidecar installed, which shows the drawn test screen,
// and with Docker running.
func SidecarOnPath(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	for name, does := range map[string]string{"sandbox-sidecar": "exec " + FakeSidecar(), "docker": "exit 0"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+does+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH")
}

// SetArgs adds flags to the daemon's from its next start on.
func (m *Machine) SetArgs(args ...string) { m.args = append(m.args, args...) }

// SetEnv adds to the daemon's environment from its next start on (a later value of a variable wins).
func (m *Machine) SetEnv(env ...string) { m.env = append(m.env, env...) }

// SetDaemon has the machine run this daemon binary from its next start on.
func (m *Machine) SetDaemon(bin string) { m.bin = bin }

// OwnDaemon is a daemon binary that no other test runs, so this one may take it away.
func OwnDaemon(t testing.TB) string {
	t.Helper()
	b, err := os.ReadFile(Bin(t, "daemon"))
	own := filepath.Join(t.TempDir(), "daemon")
	if err == nil {
		err = os.WriteFile(own, b, 0o700)
	}
	if err != nil {
		t.Fatal(err)
	}
	return own
}

// Run starts (or restarts) the daemon.
func (m *Machine) Run() {
	m.Proc = Start(m.t, "daemon-"+m.Name, m.bin, m.env, append([]string{"run"}, m.args...)...)
}

// supervise starts a command again when it exits 75, as launchd, systemd and the logon task's loop do; any other
// exit ends it. Stopping it stops the command.
const supervise = `trap 'kill "$p" 2>/dev/null; wait "$p"; exit 0' TERM INT
while :; do "$0" "$@" & p=$!; wait "$p"; c=$?; echo "supervisor: exit $c"; [ "$c" -eq 75 ] || exit "$c"; done`

// keepers are the processes of this machine that hold an agent's program or its desktop while daemons come and go.
func (m *Machine) keepers() []string {
	out, _ := exec.Command("pgrep", "-f", m.State+"/(boxes|desks)/").Output()
	return strings.Fields(string(out))
}

// PowerCut ends the daemon, the keepers and everything they started, at once.
func (m *Machine) PowerCut() {
	all := append(m.keepers(), strconv.Itoa(m.Proc.Cmd.Process.Pid))
	for i := 0; i < len(all); i++ {
		children, _ := exec.Command("pgrep", "-P", all[i]).Output()
		all = append(all, strings.Fields(string(children))...)
	}
	_ = exec.Command("kill", append([]string{"-9"}, all...)...).Run()
	<-m.Proc.done
}

func runs(pid string) bool {
	n, err := strconv.Atoi(pid)
	return err == nil && syscall.Kill(n, 0) == nil
}

// endKeepers has nothing of the machine outlive its test: a keeper ends itself and what it holds once its box is gone.
func (m *Machine) endKeepers() {
	boxes, _ := filepath.Glob(filepath.Join(m.State, "*", "*", "box.json"))
	for _, box := range boxes {
		_ = os.Remove(box)
	}
	// pgrep reads every process of the computer, so it is asked again only once these have ended, or a second later.
	left, look := m.keepers(), time.Now().Add(time.Second)
	for end := time.Now().Add(20 * time.Second); len(left) > 0; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			m.t.Errorf("keepers of %s are left: %v", m.Name, left)
			return
		}
		if !slices.ContainsFunc(left, runs) || time.Now().After(look) {
			left, look = m.keepers(), time.Now().Add(time.Second)
		}
	}
}

// RunSupervised starts the daemon under a stand-in service manager, with DAEMON_SERVICE set as the install scripts
// set it. Stop the daemon Pair started first.
func (m *Machine) RunSupervised() {
	m.Proc = Start(m.t, "supervised-"+m.Name, "/bin/sh", append(m.env, "DAEMON_SERVICE=test"), append([]string{"-c", supervise, m.bin, "run"}, m.args...)...)
}

// Reach points the machine at another daemon URL (stop its daemon first, run it after).
func (m *Machine) Reach(daemonURL string) {
	m.t.Helper()
	p := Start(m.t, "reach-"+m.Name, m.bin, m.env, "reach", "-state", m.State, daemonURL)
	if err := p.Wait(10 * time.Second); err != nil {
		m.t.Fatalf("reach %s: %v\n%s", daemonURL, err, p.Output())
	}
}

// Behind moves the machine's daemon behind a new proxy to this broker and starts it again.
func (m *Machine) Behind(b *Broker) *proxy.Proxy {
	m.t.Helper()
	p := proxy.Start(m.t, b.dmnPort)
	m.Proc.Stop()
	m.Reach(fmt.Sprintf("https://localhost:%d", p.Port))
	m.Run()
	return p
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

// Coordinator is the computer that runs the coordinator's turns in a test: a daemon paired in the coordinator role
// (it takes no agent runs) with the fake host.
type Coordinator = Machine

// StartCoordinator pairs that computer as the owner and starts its daemon. Call Owner first. Once it runs (a first
// project paired it), it takes the scenario, and restarts with extraEnv when there is any.
func (b *Broker) StartCoordinator(scenario string, extraEnv ...string) *Coordinator {
	b.t.Helper()
	b.hostMu.Lock()
	defer b.hostMu.Unlock()
	return b.startCoordinator(scenario, extraEnv...)
}

func (b *Broker) startCoordinator(scenario string, extraEnv ...string) *Coordinator {
	b.t.Helper()
	app := b.ownerApp()
	defer app.Close()
	if m := b.coord; m != nil {
		if scenario == "" {
			scenario = `{"rules":[]}`
		}
		m.SetScenario(scenario)
		if len(extraEnv) > 0 {
			m.SetEnv(extraEnv...)
			m.Proc.Stop()
			online := func(want bool) func() bool {
				return func() bool {
					for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
						if mc.Name == m.Name {
							return mc.Online == want
						}
					}
					return false
				}
			}
			Eventually(b.t, 20*time.Second, m.Name+" offline", online(false))
			m.Run()
			// A computer that had projects opens them once it is online. Before that it answers nothing about them.
			_, none := os.Stat(filepath.Join(m.State, "records"))
			Eventually(b.t, 20*time.Second, m.Name+" online again", func() bool {
				return online(true)() && (none != nil || strings.Contains(m.Proc.Output(), "project side running"))
			})
		}
		return m
	}
	b.coord = b.Pair(app, MachineOpts{Name: CoordinatorName, Role: "coordinator", Scenario: scenario, ExtraEnv: extraEnv})
	return b.coord
}

// hostFor pairs the coordinator's computer before a project is made with no computer named and none connected that
// can take it: the broker holds no project. It does nothing with Options.NoAutoHost or before Owner.
func (b *Broker) hostFor(a *App) {
	b.t.Helper()
	if b.noAutoHost || b.owner == nil {
		return
	}
	b.hostMu.Lock()
	defer b.hostMu.Unlock()
	if b.coord != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := a.conn.call(ctx, &pb.Request{Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}})
	if err != nil {
		return
	}
	for _, m := range res.GetMachines().GetMachines() {
		if m.CanHost && m.Online {
			return
		}
	}
	b.startCoordinator(`{"rules":[]}`)
}

// CoordinatorName is the name of the computer StartCoordinator pairs.
const CoordinatorName = "coordinator"

// CoordinatorHome is where the coordinator's hosts keep their own folders on that computer.
func (m *Machine) CoordinatorHome() string { return filepath.Join(m.State, "coordinator") }

// ownerApp opens one more app socket for the owner, for what the stack does on a test's behalf.
func (b *Broker) ownerApp() *App {
	b.t.Helper()
	if b.owner == nil {
		b.t.Fatal("the coordinator runs on a paired computer: call Owner before StartCoordinator")
	}
	app := b.owner.Open()
	app.Subscribe("fleet")
	return app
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

// RecordsSchema is the Postgres schema of the machine's records in the broker's test database, or "" when it keeps
// none there.
func (m *Machine) RecordsSchema() string {
	for _, e := range m.env {
		if _, rest, ok := strings.Cut(e, "DAEMON_RECORDS_URL="); ok {
			if _, schema, ok := strings.Cut(rest, "search_path="); ok {
				return schema
			}
		}
	}
	return ""
}

// recordsURL is a database for one test daemon's records: a schema of its own in the broker's test database. A
// database per daemon would be dropped per daemon, and on a slow disk the drops queue up while the brokers they
// wait behind keep their connections.
func (b *Broker) recordsURL() string {
	b.t.Helper()
	raw := make([]byte, 6)
	_, _ = rand.Read(raw)
	schema := "records_" + hex.EncodeToString(raw)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c, err := pgx.Connect(ctx, b.DB)
	if err != nil {
		b.t.Fatalf("postgres: %v", err)
	}
	defer func() { _ = c.Close(context.Background()) }()
	// Two computers paired at once would take the same one; the lock goes with the connection.
	if _, err := c.Exec(ctx, "SELECT pg_advisory_lock(1)"); err != nil {
		b.t.Fatalf("lock the ready schemas: %v", err)
	}
	var ready string
	if err := c.QueryRow(ctx, `SELECT coalesce(min(nspname), '') FROM pg_namespace WHERE starts_with(nspname, $1)`, readySchema).Scan(&ready); err != nil {
		b.t.Fatalf("look for a ready schema: %v", err)
	}
	q := "CREATE SCHEMA " + schema
	if ready != "" {
		q = "ALTER SCHEMA " + ready + " RENAME TO " + schema
	}
	if _, err := c.Exec(ctx, q); err != nil {
		b.t.Fatalf("create schema: %v", err)
	}
	return b.DB + "&search_path=" + schema
}

func rcloneCache() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "app-e2e", "rclone")
}
