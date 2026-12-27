package threads

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerLong = `{"rules":[
 {"match":["start: long","another machine"],"steps":[{"text":"Picked up where it stopped."}]},
 {"match":["start: long"],"steps":[{"text":"Working on it."},{"sleep_ms":60000},{"text":"never"}]},
 {"match":["start: steady"],"steps":[
   {"text":"step one"},{"tool":"Bash","input":{"command":"echo one","description":"First"}},{"sleep_ms":4000},
   {"tool":"Bash","input":{"command":"echo two","description":"Second"}},{"text":"All steps done."}]}
]}`

// A machine that goes offline mid-run: after the grace period the thread moves to another computer that fits and
// goes on from the checkpoint, with a quiet line in the chat.
func TestRunMovesWhenAMachineDies(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{MoveAfter: 2 * time.Second})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Moves")
	b.StartCoordinator(kit.CoordStart)
	m1 := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerLong})
	m2 := b.Pair(app, stack.MachineOpts{Name: "beta", Role: "code", Scenario: workerLong})

	th := kit.StartThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+th.Id, 20*time.Second, "first words", func(ev *pb.StreamEvent) bool {
		return ev.GetAgentMessage() != nil
	})
	first := kit.RunsOf(t, app, th.Id)[0]
	victim, other := m1, m2
	if first.MachineName == "beta" {
		victim, other = m2, m1
	}
	victim.Proc.Kill()
	mv := app.Wait("thread:"+th.Id, 30*time.Second, "run moved", func(ev *pb.StreamEvent) bool { return ev.GetRunMoved() != nil }).GetRunMoved()
	if mv.From.MachineName != victim.Name || mv.To.MachineName != other.Name || !strings.Contains(mv.Reason, "offline") {
		t.Fatalf("moved %v", mv)
	}
	app.Wait("chat:"+pr.Id, 5*time.Second, "quiet line", func(ev *pb.StreamEvent) bool {
		q := ev.GetQuietLine()
		return q != nil && strings.Contains(q.Text, "moved to another machine")
	})
	kit.WaitFinished(t, app, th.Id, 1)
	turns := kit.Calls(other.Calls(), "turn")
	if len(turns) != 1 || !strings.Contains(turns[0]["prompt"].(string), "Working on it.") {
		t.Fatalf("checkpoint not carried: %v", turns)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Picked up where it stopped." {
		t.Fatalf("texts %q", txt)
	}
	// Both runs' items stay separate (ids are per run), so nothing merged across machines.
	ids := map[string]bool{}
	for _, ev := range app.Events("thread:" + th.Id) {
		if ev.GetAgentMessage() != nil {
			ids[strings.SplitN(ev.Id, ":", 2)[0]] = true
		}
	}
	if len(ids) != 2 {
		t.Fatalf("agent messages from %d runs", len(ids))
	}
}

// Bug: that a computer stayed away was said once, to the project's computer. When that one or the broker was started
// again just then, the threads of the computer that was gone stayed "working" with nobody at work.
func TestAComputerThatIsGoneForGoodIsMissed(t *testing.T) {
	for name, meanwhile := range map[string]func(b *stack.Broker, host *stack.Machine, goes func()){
		"the broker is started again": func(b *stack.Broker, _ *stack.Machine, goes func()) {
			goes()
			b.Restart()
		},
		"the project's computer is away": func(_ *stack.Broker, host *stack.Machine, goes func()) {
			host.Proc.Stop()
			goes()
			time.Sleep(4 * time.Second)
			host.Run()
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := stack.StartBroker(t, stack.Options{MoveAfter: 2 * time.Second})
			br, app := b.Owner()
			pr := kit.NewProject(t, app, "Gone")
			host := b.StartCoordinator(kit.CoordStart)
			alpha := b.Pair(app, stack.MachineOpts{Name: "alpha", Role: "code", Scenario: workerLong})
			th := kit.StartThread(t, app, pr.Id, "start: long")
			app.Wait("thread:"+th.Id, 20*time.Second, "first words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
			b.Pair(app, stack.MachineOpts{Name: "beta", Role: "code", Scenario: workerLong})
			meanwhile(b, host, alpha.PowerCut)
			app = br.Open()
			app.Subscribe("thread:" + th.Id)
			stack.Eventually(t, 40*time.Second, "beta goes on with it", func() bool {
				txt := app.Text("thread:" + th.Id)
				return len(txt) > 0 && txt[len(txt)-1] == "Picked up where it stopped."
			})
		})
	}
}

// The broker restarts while a worker is mid-turn: the daemon reconnects, resends what the broker had not stored, and
// a reconnecting app sees every event exactly once, in order.
func TestBrokerRestartLosesNothing(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Restart")
	b.StartCoordinator(kit.CoordStart)
	box := b.Pair(app, stack.MachineOpts{Name: "steady-box", Role: "code", Scenario: workerLong})
	th := kit.StartThread(t, app, pr.Id, "start: steady")
	app.Wait("thread:"+th.Id, 20*time.Second, "first tool", func(ev *pb.StreamEvent) bool {
		tc := ev.GetToolCall()
		return tc != nil && tc.Status == "completed"
	})
	b.Restart()
	app2 := br.Open()
	app2.Subscribe("thread:"+th.Id, "chat:"+pr.Id)
	kit.WaitFinished(t, app2, th.Id, 1)
	// The run outlives the connection it was assigned on: its next command is asked on the new one and runs.
	hooks := kit.Calls(box.Calls(), "hook")
	if len(hooks) != 2 {
		t.Fatalf("%d commands asked, want 2", len(hooks))
	}
	for _, c := range hooks {
		if c["decision"] != "allow" {
			t.Fatalf("a command of a run that lived through the restart was refused: %v", c["reason"])
		}
	}
	evs := app2.Events("thread:" + th.Id)
	kit.SeqsHold(t, b, "thread:"+th.Id, evs)
	// Each of the two tool calls is stored going in progress once: nothing lost, nothing twice.
	started := b.Strings(`SELECT count(*)::text FROM `+b.StreamSchema("thread:"+th.Id)+`.events WHERE stream = $1 AND body->'toolCall'->>'status' = 'in_progress' GROUP BY id`, "thread:"+th.Id)
	if len(started) != 2 || started[0] != "1" || started[1] != "1" {
		t.Fatalf("tool calls stored in progress, per call: %v", started)
	}
	if txt := app2.Text("thread:" + th.Id); txt[len(txt)-1] != "All steps done." {
		t.Fatalf("texts %q", txt)
	}
}

// The broker restarts while the project's computer is away. Nobody can say whose the run on the other computer is, so it
// is left to work, and whoever writes to the thread hears that the project is away. The turn ends, though its next step has
// nobody to ask, and once that computer is back the thread has all of it, in one run.
func TestBrokerRestartLeavesARunWhoseProjectIsAway(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Away")
	home := b.StartCoordinator(kit.CoordStart)
	box := b.Pair(app, stack.MachineOpts{Name: "steady-box", Role: "code", Scenario: workerLong})
	th := kit.StartThread(t, app, pr.Id, "start: steady")
	app.Wait("thread:"+th.Id, 20*time.Second, "first tool", func(ev *pb.StreamEvent) bool {
		tc := ev.GetToolCall()
		return tc != nil && tc.Status == "completed"
	})
	home.Proc.Stop()
	b.Restart()
	app2 := br.Open()
	if _, err := app2.Try(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "Still there?"}}); err == nil || !strings.Contains(err.Error(), "the project's machine is offline") {
		t.Errorf("a message to its thread: %v", err)
	}
	stack.Eventually(t, 30*time.Second, "the agent reaches its second step", func() bool {
		return len(kit.Calls(box.Calls(), "asks")) == 2
	})
	home.Run()
	stack.Eventually(t, 30*time.Second, "the project's computer answers again", func() bool {
		_, err := app2.Try(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}})
		return err == nil
	})
	app2.Subscribe("thread:"+th.Id, "chat:"+pr.Id)
	kit.WaitFinished(t, app2, th.Id, 1)
	kit.SeqsHold(t, b, "thread:"+th.Id, app2.Events("thread:"+th.Id))
	if txt := app2.Text("thread:" + th.Id); txt[len(txt)-1] != "All steps done." {
		t.Fatalf("texts %q", txt)
	}
	if runs := kit.RunsOf(t, app2, th.Id); len(runs) != 1 {
		t.Fatalf("the thread ran %d times, want the one run that was never ended", len(runs))
	}
}

const workerLimit = `{"rules":[
 {"match":["start: limit","stopped"],"steps":[{"text":"Finished after the reset."}]},
 {"match":["start: limit"],"steps":[{"usage":0.97},{"text":"Halfway."},{"limit":true}]}
]}`

// The sign-in a thread runs on hits its limit mid-thread: the thread pauses until the reset and the usage meter shows
// the limit. Nothing else is tried in its place: the broker holds no key to carry it on, and refuses to be given
// one. At the reset the thread goes on by itself, in the same session, on the same sign-in.
func TestLimitPausesUntilTheReset(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	b.StartCoordinator(kit.CoordStart)
	pr := kit.NewProject(t, app, "Limits")
	m := b.Pair(app, stack.MachineOpts{Name: "lim", Role: "code", Scenario: workerLimit, Idle: 3 * time.Second, ExtraEnv: []string{"FAKE_RESET_S=8"}})

	th := kit.StartThread(t, app, pr.Id, "start: limit")
	paused := kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if !strings.HasPrefix(paused.Reason, "Waiting for the limit reset at ") || paused.Fix != "It goes on by itself when the limit resets" {
		t.Fatalf("paused %q / %q", paused.Reason, paused.Fix)
	}
	app.Wait("fleet", 5*time.Second, "usage limit", func(ev *pb.StreamEvent) bool {
		u := ev.GetUsage()
		return u != nil && ev.Kind == "usage.limit" && u.Usage.Login == "claude-code:subscription" && u.Usage.Status == "limited"
	})
	app.Wait("thread:"+th.Id, 5*time.Second, "quiet line", func(ev *pb.StreamEvent) bool {
		q := ev.GetQuietLine()
		return q != nil && strings.HasPrefix(q.Text, "Waiting for the limit reset at")
	})
	// A key is not a way around the limit: the broker takes none, and the thread stays where it is.
	if _, err := app.Try(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "anthropic", Value: "sk-ant-e2e-secret-value-123"}}); err == nil {
		t.Fatal("the broker took a model key")
	}
	time.Sleep(2 * time.Second)
	if st := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail().GetThread(); st.State != "paused" {
		t.Fatalf("before the reset: %s", st.State)
	}
	if n := len(kit.Calls(m.Calls(), "start")); n != 1 {
		t.Fatalf("starts before the reset: %d", n)
	}

	kit.WaitFinished(t, app, th.Id, 1)
	starts := kit.Calls(m.Calls(), "start")
	if len(starts) != 2 || starts[1]["resume"] == "" || starts[1]["has_api_key"] != false || starts[1]["has_oauth"] != false ||
		starts[1]["config_dir"] != starts[0]["config_dir"] {
		t.Fatalf("after the reset the same session goes on, on the same sign-in: %v", starts)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Finished after the reset." {
		t.Fatalf("texts %q", txt)
	}
}

// The coordinator's first host hits its limit: the wake reruns on the next host in the list, the chat says the
// host changed, and the answer still arrives.
func TestCoordinatorHostFailover(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Hosts")
	st := app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
	st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "claude-code", Model: "opus"}, {Harness: "claude-code", Model: "sonnet"}}
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
	c := b.StartCoordinator(`{"rules":[
	 {"match":["hello there"],"model":"opus","steps":[{"limit":true}]},
	 {"match":["hello there"],"model":"sonnet","steps":[{"mcp":"post_message","args":{"text":"Answered on the backup host."}}]}
	]}`)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello there"}})
	hc := app.Wait("chat:"+pr.Id, 30*time.Second, "host changed", func(ev *pb.StreamEvent) bool { return ev.GetHostChanged() != nil }).GetHostChanged()
	if hc.Model != "sonnet" || hc.Reason != "limit" {
		t.Fatalf("host changed %v", hc)
	}
	app.Wait("chat:"+pr.Id, 30*time.Second, "answer", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Author == "coordinator" && m.Text == "Answered on the backup host."
	})
	turns := kit.Calls(c.Calls(), "turn")
	if len(turns) != 2 || turns[0]["model"] != "opus" || turns[1]["model"] != "sonnet" {
		t.Fatalf("host turns %v", turns)
	}
	// The new host starts fresh with the context pack (it has no session to resume).
	if !strings.Contains(turns[1]["prompt"].(string), "Project context:") {
		t.Fatal("backup host got no context pack")
	}
	_ = os.Getpid
}

// The coordinator is not tied to one harness: when Claude hits its limit the wake reruns on Codex, which reaches the
// coordinator tools over streamable HTTP with the wake's token and has no shell or web search of its own.
func TestCoordinatorFailsOverToCodex(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Hosts")
	st := app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
	st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "claude-code", Model: "opus"}, {Harness: "codex", Model: "gpt-5.5"}}
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
	c := b.StartCoordinator(`{"rules":[
	 {"match":["hello there"],"model":"opus","steps":[{"limit":true}]},
	 {"match":["hello there"],"model":"gpt-5.5","steps":[{"cmd":"rm -rf /tmp/x"},{"mcp":"post_message","args":{"text":"Answered on Codex."}}]}
	]}`)
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello there"}})
	hc := app.Wait("chat:"+pr.Id, 30*time.Second, "host changed", func(ev *pb.StreamEvent) bool { return ev.GetHostChanged() != nil }).GetHostChanged()
	if hc.Harness != "codex" || hc.Model != "gpt-5.5" || hc.Reason != "limit" {
		t.Fatalf("host changed %v", hc)
	}
	app.Wait("chat:"+pr.Id, 30*time.Second, "answer", func(ev *pb.StreamEvent) bool {
		m := ev.GetChatMessage()
		return m != nil && m.Author == "coordinator" && m.Text == "Answered on Codex."
	})
	starts := kit.Calls(c.Calls(), "cx_start")
	if len(starts) != 1 || !strings.Contains(starts[0]["instructions"].(string), "coordinator of a project") {
		t.Fatalf("codex host %v", starts)
	}
	cfg, _ := starts[0]["config"].(map[string]any)
	srv, _ := cfg["mcp_servers"].(map[string]any)["coordinator"].(map[string]any)
	hdr, _ := srv["http_headers"].(map[string]any)
	if u, _ := srv["url"].(string); !strings.HasPrefix(u, "http://127.0.0.1:") || !strings.HasPrefix(fmt.Sprint(hdr["Authorization"]), "Bearer ") {
		t.Fatalf("coordinator MCP over HTTP %v", srv)
	}
	if tools, _ := cfg["tools"].(map[string]any); tools["web_search"] != false {
		t.Fatalf("web search left on: %v", cfg)
	}
	ap := kit.Calls(c.Calls(), "cx_approval")
	if len(ap) != 1 || ap[0]["decision"] != "decline" || len(kit.Calls(c.Calls(), "exec")) != 0 {
		t.Fatalf("the host ran a command: %v", ap)
	}
}

const workerOwn = `{"rules":[
 {"match":["one more thing"],"steps":[{"usage":0.3},{"text":"Resumed and did one more thing."}]},
 {"match":["start: chat"],"steps":[{"usage":0.2},{"text":"First turn done."}]}
]}`

// Claude Code runs on the computer's own sign-in, in that computer's own config folder, and a thread resumes its session
// there. Where the owner set ANTHROPIC_API_KEY in the daemon's environment it runs on that key, and the apps show what
// each turn adds to its cost. Nothing of either is stored by the broker.
func TestMachineClaudeSignIn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet")
	pr := kit.NewProject(t, app, "Own sign-in")
	b.StartCoordinator(kit.CoordStart)
	own := t.TempDir()
	m := b.Pair(app, stack.MachineOpts{
		Name: "own", Role: "code", Scenario: workerOwn, Idle: 2 * time.Second,
		ExtraEnv: []string{"CLAUDE_CONFIG_DIR=" + own, "FAKE_OWN_SIGN_IN=" + own},
	})
	th := kit.StartThread(t, app, pr.Id, "start: chat")
	kit.WaitFinished(t, app, th.Id, 1)
	first := kit.Calls(m.Calls(), "start")[0]
	if first["has_oauth"] != false || first["has_api_key"] != false || first["config_dir"] != own {
		t.Fatalf("own sign-in %v", first)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "First turn done." {
		t.Fatalf("texts %q", txt)
	}
	app.Wait("fleet", 10*time.Second, "usage on the sign-in", func(ev *pb.StreamEvent) bool {
		u := ev.GetUsage()
		return u != nil && u.Usage.Login == "claude-code:subscription"
	})
	stack.Eventually(t, 20*time.Second, "first run ended", func() bool {
		rs := kit.RunsOf(t, app, th.Id)
		return len(rs) == 1 && rs[0].State == "finished"
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "one more thing"}})
	kit.WaitFinished(t, app, th.Id, 2)
	starts := kit.Calls(m.Calls(), "start")
	if st := starts[len(starts)-1]; st["has_oauth"] != false || st["has_api_key"] != false || st["config_dir"] != own || st["resume"] == "" {
		t.Fatalf("the resumed run is in the computer's own folder too: %v", st)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Resumed and did one more thing." {
		t.Fatalf("texts %q", txt)
	}
	if _, err := os.Stat(filepath.Join(m.State, "homes", "claude-code")); err == nil {
		t.Fatal("the daemon made a Claude config folder of its own")
	}

	// A second computer has a key in its daemon's environment and no sign-in.
	m.Proc.Kill()
	app.Wait("fleet", 60*time.Second, "the first computer is off", func(ev *pb.StreamEvent) bool {
		return ev.Kind == "computer.offline" && ev.GetComputer().GetMachine().GetName() == "own"
	})
	const key = "sk-ant-e2e-secret-value-123"
	keyed := t.TempDir()
	k := b.Pair(app, stack.MachineOpts{
		Name: "keyed", Role: "code", Scenario: workerOwn, Idle: 2 * time.Second,
		ExtraEnv: []string{"CLAUDE_CONFIG_DIR=" + keyed, "FAKE_OWN_SIGN_IN=" + t.TempDir(), "ANTHROPIC_API_KEY=" + key},
	})
	th2 := kit.StartThread(t, app, pr.Id, "start: chat on the key")
	kit.WaitFinished(t, app, th2.Id, 1)
	sum := sha256.Sum256([]byte(key))
	st := kit.Calls(k.Calls(), "start")
	if len(st) != 1 || st[0]["has_api_key"] != true || st[0]["api_key_hash"] != hex.EncodeToString(sum[:4]) || st[0]["has_oauth"] != false || st[0]["config_dir"] != keyed {
		t.Fatalf("on the key from the daemon's environment: %v", st)
	}
	hasCost := func(usd float64) {
		t.Helper()
		app.Wait("fleet", 10*time.Second, fmt.Sprintf("the key has cost %v dollars", usd), func(ev *pb.StreamEvent) bool {
			u := ev.GetUsage().GetUsage()
			return u.GetLogin() == "claude-code:api_key" && math.Abs(u.SpendTodayUsd-usd) < 0.001
		})
	}
	hasCost(0.01)
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th2.Id, Text: "one more thing"}})
	kit.WaitFinished(t, app, th2.Id, 2)
	hasCost(0.02)
	// The key never leaves the computer: no credential, no event, no log of the broker's holds it.
	if creds := app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials(); len(creds.GetCredentials()) != 0 {
		t.Fatalf("credentials %v", creds)
	}
	for _, s := range []string{"thread:" + th2.Id, "chat:" + pr.Id, "fleet", "inbox"} {
		for _, ev := range app.Events(s) {
			if strings.Contains(ev.String(), key) {
				t.Fatalf("key leaked into %s", s)
			}
		}
	}
	if strings.Contains(b.Proc.Output(), key) || strings.Contains(k.Proc.Output(), key) {
		t.Fatal("key leaked into a log")
	}
}
