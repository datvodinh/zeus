package threads

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const workerLong = `{"rules":[
 {"match":["start: long","another computer"],"steps":[{"text":"Picked up where it stopped."}]},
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
		return q != nil && strings.Contains(q.Text, "moved to another computer")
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

// The broker restarts while a worker is mid-turn: the daemon reconnects, resends what the broker had not stored, and
// a reconnecting app sees every event exactly once, in order.
func TestBrokerRestartLosesNothing(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Restart")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "steady-box", Role: "code", Scenario: workerLong})
	th := kit.StartThread(t, app, pr.Id, "start: steady")
	app.Wait("thread:"+th.Id, 20*time.Second, "first tool", func(ev *pb.StreamEvent) bool {
		tc := ev.GetToolCall()
		return tc != nil && tc.Status == "completed"
	})
	b.Restart()
	app2 := br.Open()
	app2.Subscribe("thread:"+th.Id, "chat:"+pr.Id)
	kit.WaitFinished(t, app2, th.Id, 1)
	evs := app2.Events("thread:" + th.Id)
	kit.SeqsHold(t, b, "thread:"+th.Id, evs)
	// Each of the two tool calls is stored going in progress once: nothing lost, nothing twice.
	started := b.Strings(`SELECT count(*)::text FROM events WHERE stream = $1 AND body->'toolCall'->>'status' = 'in_progress' GROUP BY id`, "thread:"+th.Id)
	if len(started) != 2 || started[0] != "1" || started[1] != "1" {
		t.Fatalf("tool calls stored in progress, per call: %v", started)
	}
	if txt := app2.Text("thread:" + th.Id); txt[len(txt)-1] != "All steps done." {
		t.Fatalf("texts %q", txt)
	}
}

const workerLimit = `{"rules":[
 {"match":["start: limit","Continue where you stopped"],"steps":[{"text":"Finished on the key."}]},
 {"match":["start: limit"],"steps":[{"usage":0.97},{"text":"Halfway."},{"limit":true}]}
]}`

// The subscription hits its limit mid-thread. Without an API key the thread pauses until the reset; adding a key
// resumes it at once on the key, and the usage meter shows the limit.
func TestLimitPausesThenAPIKeyResumes(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Limits")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "lim", Role: "code", Scenario: workerLimit, Idle: 3 * time.Second})

	th := kit.StartThread(t, app, pr.Id, "start: limit")
	paused := kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if !strings.Contains(paused.Reason, "limit reset") || !strings.Contains(paused.Fix, "API key") {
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
	const key = "sk-ant-e2e-secret-value-123"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "anthropic", Value: key}})
	kit.WaitFinished(t, app, th.Id, 1)
	starts := kit.Calls(m.Calls(), "start")
	// Only the login switches: the same session resumes, and the key comes through apiKeyHelper, not the environment.
	sum := sha256.Sum256([]byte(key))
	if len(starts) != 2 || starts[0]["has_api_key"] != false || starts[0]["key_helper"] != false ||
		starts[1]["has_api_key"] != false || starts[1]["key_helper"] != true || starts[1]["helper_key_hash"] != hex.EncodeToString(sum[:4]) ||
		starts[1]["isolated"] != true || starts[1]["resume"] == "" {
		t.Fatalf("logins per start: %v", starts)
	}
	// While the session is open the helper answers; once the run is over it gives nothing.
	cfg := kit.Calls(m.Calls(), "start")[1]["args"].([]any)
	helper := ""
	for i, a := range cfg {
		if a == "--settings" {
			var st struct {
				APIKeyHelper string `json:"apiKeyHelper"`
			}
			b, _ := os.ReadFile(cfg[i+1].(string))
			_ = json.Unmarshal(b, &st)
			helper = st.APIKeyHelper
		}
	}
	if out, err := exec.Command("sh", "-c", helper).Output(); err != nil || strings.TrimSpace(string(out)) != key {
		t.Fatalf("helper during the run: %v", err)
	}
	stack.Eventually(t, 20*time.Second, "the helper stops when the idle session closes", func() bool {
		out, err := exec.Command("sh", "-c", helper).Output()
		return err != nil && len(out) == 0
	})
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Finished on the key." {
		t.Fatalf("texts %q", txt)
	}
	// The key never comes back out: not in the credential list, not in any event, not in the broker log.
	creds := app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials()
	if len(creds.GetCredentials()) != 1 || strings.Contains(creds.String(), key) {
		t.Fatalf("credentials %v", creds)
	}
	for _, s := range []string{"thread:" + th.Id, "chat:" + pr.Id, "fleet", "inbox"} {
		for _, ev := range app.Events(s) {
			if strings.Contains(ev.String(), key) {
				t.Fatalf("key leaked into %s", s)
			}
		}
	}
	if strings.Contains(b.Proc.Output(), key) || strings.Contains(m.Proc.Output(), key) {
		t.Fatal("key leaked into a log")
	}
}

// A stored subscription token reaches workers as their login, in an isolated config folder.
func TestSubscriptionTokenLease(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Tokens")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "tok", Role: "code", Scenario: kit.WorkerChat, ExtraEnv: []string{"FAKE_REQUIRE_TOKEN=1"}})
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "claude_token", Value: "sk-ant-oat01-e2e"}})
	th := kit.StartThread(t, app, pr.Id, "start: chat")
	kit.WaitFinished(t, app, th.Id, 1)
	st := kit.Calls(m.Calls(), "start")[0]
	if st["has_oauth"] != true || st["has_api_key"] != false || st["isolated"] != true {
		t.Fatalf("lease %v", st)
	}
	if _, err := app.Try(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Value: "x"}}); err == nil {
		t.Fatal("API key without provider accepted")
	}
}

// The coordinator's first host hits its limit: the wake reruns on the next host in the list, the chat says the
// host changed, and the answer still arrives.
func TestCoordinatorHostFailover(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Hosts")
	st := app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
	st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "claude-code", Model: "opus", Login: "subscription"}, {Harness: "claude-code", Model: "sonnet", Login: "subscription"}}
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
	st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "claude-code", Model: "opus", Login: "subscription"}, {Harness: "codex", Model: "gpt-5.5", Login: "subscription"}}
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

// With no stored token, workers use the machine's own Claude sign-in in its own config folder. Once a token is
// stored, the next run gets it in an isolated folder, and a thread started before resumes its session there.
func TestMachineClaudeSignIn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Own sign-in")
	b.StartCoordinator(kit.CoordStart)
	own := t.TempDir()
	m := b.Pair(app, stack.MachineOpts{
		Name: "own", Role: "code", Scenario: kit.WorkerChat, Idle: 2 * time.Second,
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
	stack.Eventually(t, 20*time.Second, "first run ended", func() bool {
		rs := kit.RunsOf(t, app, th.Id)
		return len(rs) == 1 && rs[0].State == "finished"
	})
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "claude_token", Value: "sk-ant-oat01-e2e"}})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "one more thing"}})
	kit.WaitFinished(t, app, th.Id, 2)
	starts := kit.Calls(m.Calls(), "start")
	if st := starts[len(starts)-1]; st["has_oauth"] != true || st["config_dir"] == own || st["config_dir"] == "" || st["resume"] == "" {
		t.Fatalf("token lease %v", st)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Resumed and did one more thing." {
		t.Fatalf("texts %q", txt)
	}
}

// With no Claude token kept anywhere, the first machine runs the setup once: its sign-in page waits in the Inbox, a
// wrong code brings a fresh page in the same item, the right one makes that machine keep the token, and a machine
// paired later gets it from there, sealed, without any sign-in of its own. While the machine that keeps it is off, a
// run elsewhere waits for it by name.
func TestClaudeTokenOnce(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Token once")
	b.StartCoordinator(kit.CoordStart)
	first := b.Pair(app, stack.MachineOpts{Name: "first", Role: "code", Scenario: kit.WorkerChat, ExtraEnv: []string{"FAKE_SETUP_TOKEN=1"}})
	page := func(state string) *pb.LoginRequired {
		var got *pb.LoginRequired
		app.Wait("inbox", 30*time.Second, "the sign-in page "+state, func(ev *pb.StreamEvent) bool {
			l := ev.GetLoginRequired()
			if l != nil && l.Harness == "claude-code" && l.Paste && l.MachineName == "first" && strings.HasSuffix(l.Url, "state="+state) {
				got = l
				return true
			}
			return false
		})
		return got
	}
	l := page("s1")
	if l.Code != "" || !strings.HasPrefix(l.Url, "https://claude.com/cai/oauth/authorize?") || l.ExpiresMs <= time.Now().UnixMilli() {
		t.Fatalf("item %v", l)
	}
	id := "login:claude-code:" + l.Machine
	app.Do(&pb.Request_LoginCode{LoginCode: &pb.LoginCode{Id: id, Code: "WRONG"}})
	page("s2")
	app.Do(&pb.Request_LoginCode{LoginCode: &pb.LoginCode{Id: id, Code: "GOOD-CODE"}})
	stack.Eventually(t, 30*time.Second, "the token is stored", func() bool {
		for _, c := range app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials() {
			if c.Kind == "claude_token" {
				return true
			}
		}
		return false
	})
	app.Wait("inbox", 10*time.Second, "the item clears", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && ev.Id == id && !l.Paste && l.ExpiresMs == 1
	})
	if _, err := app.Try(&pb.Request_LoginCode{LoginCode: &pb.LoginCode{Id: id, Code: "GOOD-CODE"}}); err == nil {
		t.Fatal("a code for an ended sign-in was accepted")
	}

	if kept, _ := os.ReadFile(filepath.Join(first.State, "kept", "claude-code.json")); !strings.Contains(string(kept), "sk-ant-oat01-fake-setup-token") {
		t.Fatalf("the first machine keeps the token: %q", kept)
	}
	if rows := b.Strings(`SELECT kind FROM credentials WHERE kind = 'claude_token'`); len(rows) != 0 {
		t.Fatalf("the broker stores the token: %v", rows)
	}
	// The first machine takes no more runs, so the next ones land on the later machine.
	app.Do(&pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: l.Machine, Decision: "update", Role: "coordinator"}})
	later := b.Pair(app, stack.MachineOpts{Name: "later", Role: "code", Scenario: kit.WorkerChat, ExtraEnv: []string{"FAKE_SETUP_TOKEN=1", "FAKE_REQUIRE_TOKEN=1"}})
	th := kit.StartThread(t, app, pr.Id, "start: chat")
	kit.WaitFinished(t, app, th.Id, 1)
	st := kit.Calls(later.Calls(), "start")
	sum := sha256.Sum256([]byte("sk-ant-oat01-fake-setup-token-0123456789abcdefghij"))
	if len(st) != 1 || st[0]["has_oauth"] != true || st[0]["oauth_hash"] != hex.EncodeToString(sum[:4]) {
		t.Fatalf("later machine %v", st)
	}
	if _, err := os.Stat(filepath.Join(later.State, "kept", "claude-code.json")); err == nil {
		t.Fatal("the later machine keeps a copy of the token")
	}

	// The machine that keeps the token goes off: a run on the later machine waits for it, then goes on.
	first.Proc.Kill()
	app.Wait("fleet", 60*time.Second, "the first machine is off", func(ev *pb.StreamEvent) bool {
		c := ev.GetComputer().GetMachine()
		return ev.Kind == "computer.offline" && c.GetName() == "first"
	})
	waits := kit.StartThread(t, app, pr.Id, "start: chat again")
	app.Wait("chat:"+pr.Id, 60*time.Second, "the thread waits for the first machine", func(ev *pb.StreamEvent) bool {
		x := ev.GetThreadState().GetThread()
		return x.GetId() == waits.Id && x.State == "needs_you" && x.Reason == "Waiting for first to come back"
	})
	first.Run()
	kit.WaitFinished(t, app, waits.Id, 1)
	if st := kit.Calls(later.Calls(), "start"); len(st) != 2 || st[1]["has_oauth"] != true {
		t.Fatalf("the waiting run got the token once the first machine was back: %v", st)
	}
	for _, ev := range app.Events("inbox") {
		if l := ev.GetLoginRequired(); l != nil && l.MachineName == "later" {
			t.Fatalf("the later machine asked to sign in: %v", l)
		}
	}
}

// A sign-in page nobody used is replaced by a fresh one, so the item waits in the Inbox until the owner comes to it.
func TestClaudeSetupPageRefreshes(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	kit.NewProject(t, app, "Page refresh")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "first", Role: "code", Scenario: kit.WorkerChat, ExtraEnv: []string{"FAKE_SETUP_TOKEN=1"}, Args: []string{"-setup-page", "3s"}})
	machine := ""
	for _, state := range []string{"s1", "s2", "s3"} {
		app.Wait("inbox", 30*time.Second, "the sign-in page "+state, func(ev *pb.StreamEvent) bool {
			l := ev.GetLoginRequired()
			if l != nil && l.Paste && l.MachineName == "first" && strings.HasSuffix(l.Url, "state="+state) {
				machine = l.Machine
				return true
			}
			return false
		})
	}
	for _, ev := range app.Events("inbox") {
		if l := ev.GetLoginRequired(); l != nil && l.Harness == "claude-code" && l.ExpiresMs == 1 {
			t.Fatalf("the item cleared while waiting: %v", l)
		}
	}
	id := "login:claude-code:" + machine
	app.Do(&pb.Request_LoginCode{LoginCode: &pb.LoginCode{Id: id, Code: "GOOD-CODE"}})
	stack.Eventually(t, 30*time.Second, "the token is stored", func() bool {
		for _, c := range app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().GetCredentials() {
			if c.Kind == "claude_token" {
				return true
			}
		}
		return false
	})
}
