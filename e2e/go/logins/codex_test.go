package logins

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerCodex = `{"rules":[
 {"match":["again"],"steps":[{"text":"Back in the same session."}]},
 {"match":["say hi"],"steps":[{"text":"Hi after the steer."}]},
 {"match":["wait long"],"steps":[{"text":"Waiting."},{"sleep_ms":20000},{"text":"Never said."}]},
 {"match":["push it"],"steps":[{"cmd":"git push origin main"},{"text":"The push was refused."}]},
 {"match":["start: openai"],"steps":[
   {"todo":[{"content":"Build it","status":"in_progress"},{"content":"Write notes","status":"pending"}]},
   {"think":"Plan the build."},
   {"cmd":"echo built > out.txt && cat out.txt"},
   {"write":{"path":"notes.md","content":"# Notes\nbuilt by codex\n"}},
   {"mcp":"report_output","args":{"kind":"link","name":"notes.md","url":"https://example.com/notes.md"}},
   {"usage":0.4},
   {"todo":[{"content":"Build it","status":"completed"},{"content":"Write notes","status":"completed"}]},
   {"text":"Built and wrote the notes."}]}
]}`

func loginItem(app *stack.App) *pb.LoginRequired {
	var last *pb.LoginRequired
	for _, ev := range app.Events("inbox") {
		if l := ev.GetLoginRequired(); l != nil {
			last = l
		}
	}
	return last
}

// foundRow is what a computer says of a harness's sign-in on it, nil before it has said anything.
func foundRow(app *stack.App, machine, harness string) *pb.MachineSignIn {
	for _, m := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().Machines {
		for _, r := range m.SignIns {
			if m.Name == machine && r.Harness == harness {
				return r
			}
		}
	}
	return nil
}

// Sign In in an app starts the computer's own sign-in with no run waiting: the code of one in flight is said again,
// one that ran out takes its card with it, the next press brings a new one, and the computer's row says so when you
// finish. A computer that is offline refuses.
func TestSignInStartedFromAnApp(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("fleet", "inbox")
	m := b.Pair(app, stack.MachineOpts{Name: "cx", Role: "code", ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"}})
	stack.Eventually(t, 30*time.Second, "the row that can be started", func() bool {
		r := foundRow(app, "cx", "codex")
		return r != nil && r.State == "no" && r.Starts
	})
	stack.Eventually(t, 30*time.Second, "the sign-in offered when the computer joins", func() bool {
		l := loginItem(app)
		return l != nil && l.Code != ""
	})
	offered := loginItem(app)
	start := &pb.Request_SignInStart{SignInStart: &pb.SignInStart{Machine: offered.Machine, Harness: "codex"}}
	app.Do(start)
	if l := loginItem(app); l.Code != offered.Code {
		t.Fatalf("a press while a code waits brought %q in place of %q", l.Code, offered.Code)
	}
	if err := os.WriteFile(filepath.Join(m.FakeDir, "codex-device-expire"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 20*time.Second, "the card goes with its code", func() bool { return loginItem(app).Code == "" })
	stack.Eventually(t, 20*time.Second, "a new code for the next press", func() bool {
		app.Do(start)
		l := loginItem(app)
		return l.Code != "" && l.Code != offered.Code && l.ExpiresMs > time.Now().UnixMilli()
	})
	if err := os.WriteFile(filepath.Join(m.FakeDir, "codex-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 20*time.Second, "the card clears", func() bool { return loginItem(app).Code == "" })
	stack.Eventually(t, 5*time.Second, "the computer's row", func() bool {
		r := foundRow(app, "cx", "codex")
		return r.State == "yes" && r.Kind == "subscription" && r.Account == "dev@example.com"
	})
	m.Proc.Stop()
	stack.Eventually(t, 20*time.Second, "an offline computer refuses", func() bool {
		_, err := app.Try(start)
		return err != nil && strings.Contains(err.Error(), "cx is offline")
	})
}

// A computer whose Codex is not signed in asks for a ChatGPT sign-in in the Inbox when it joins; a Codex thread waits
// on it, needing you, and runs once you finish: checklist, reasoning, a command and a file edit through approvals,
// the agent tools over MCP, usage. A push is denied in the Inbox, a steer interrupts the turn, and after the idle
// process closes a new message resumes the same Codex thread.
func TestCodexSignInAndThread(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Codex")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "cx", Role: "code", Scenario: workerCodex, Idle: 3 * time.Second, ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"}})

	app.Wait("inbox", 30*time.Second, "sign-in offered when the computer joins", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && ev.Kind == "login.required" && l.Harness == "codex" && l.MachineName == "cx" && strings.HasPrefix(l.Code, "FAKE-") &&
			l.Url == "https://auth.openai.com/codex/device" && l.ExpiresMs > time.Now().UnixMilli()
	})

	th := kit.StartThread(t, app, pr.Id, "start: openai build")
	waiting := kit.WaitState(t, app, pr.Id, th.Id, "needs_you")
	if waiting.Reason != "Waiting for you to sign in to ChatGPT" || waiting.Fix != "" {
		t.Fatalf("waiting %q / %q", waiting.Reason, waiting.Fix)
	}
	stack.Eventually(t, 10*time.Second, "the thread points at the Sign In item", func() bool {
		th := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail().GetThread()
		return th.SignIn == "login:codex:"+loginItem(app).Machine
	})
	if n := len(kit.Calls(m.Calls(), "cx_device_login")); n != 1 {
		t.Fatalf("one sign-in per computer, got %d", n)
	}
	// The code expires while you are away: a fresh one replaces it in the same item and the thread keeps waiting.
	first := loginItem(app).Code
	if err := os.WriteFile(filepath.Join(m.FakeDir, "codex-device-expire"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 30*time.Second, "a fresh code", func() bool {
		l := loginItem(app)
		return l != nil && l.Code != "" && l.Code != first
	})
	items := map[string]bool{}
	for _, ev := range app.Events("inbox") {
		if ev.GetLoginRequired() != nil {
			items[ev.Id] = true
		}
	}
	if len(items) != 1 {
		t.Fatalf("Sign In items %v", items)
	}
	if st := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail().GetThread(); st.State != "needs_you" {
		t.Fatalf("after the code expired: %s", st.State)
	}
	if err := os.WriteFile(filepath.Join(m.FakeDir, "codex-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 20*time.Second, "the Sign In item clears", func() bool {
		l := loginItem(app)
		return l != nil && l.Code == "" && l.ExpiresMs != 0
	})
	idle := kit.WaitIdle(t, app, pr.Id, th.Id)
	if idle.State != "review_ready" {
		t.Fatalf("after the turn: %s", idle.State)
	}

	starts := kit.Calls(m.Calls(), "cx_start")
	if len(starts) != 1 {
		t.Fatalf("starts %v", starts)
	}
	st := starts[0]
	if st["approval"] != "untrusted" || st["sandbox"] != "danger-full-access" || !strings.Contains(st["instructions"].(string), "start: openai build") ||
		!strings.HasSuffix(st["home"].(string), filepath.Join("homes", "codex")) || st["has_openai_env"] != false {
		t.Fatalf("thread start %v", st)
	}
	if names, _ := st["mcp"].([]any); len(names) != 1 || names[0] != "agent" {
		t.Fatalf("only the agent MCP server: %v", st["mcp"])
	}
	if tc := kit.ToolBy(app, th.Id, "shell"); tc == nil || tc.Status != "completed" || !strings.Contains(tc.Output, "built") || tc.Tool.Category != "execute" {
		t.Fatalf("command %+v", tc)
	}
	if tc := kit.ToolBy(app, th.Id, "apply_patch"); tc == nil || tc.Status != "completed" || tc.Tool.Title != "Edit notes.md" || len(tc.Content) != 1 || !strings.Contains(tc.Content[0].Diff, "+built by codex") {
		t.Fatalf("edit %+v", tc)
	}
	if tc := kit.ToolBy(app, th.Id, "mcp__agent__report_output"); tc == nil || tc.Status != "completed" || tc.Tool.Title != "Attach notes.md" {
		t.Fatalf("agent tool %+v", tc)
	}
	var plan *pb.PlanUpdate
	var thought string
	for _, ev := range app.Events("thread:" + th.Id) {
		if p := ev.GetPlan(); p != nil {
			plan = p
		}
		if th := ev.GetThought(); th != nil {
			thought = th.Text
		}
	}
	if plan == nil || len(plan.Steps) != 2 || plan.Steps[0].State != "done" || plan.Steps[1].Text != "Write notes" || thought != "Plan the build." {
		t.Fatalf("plan %v thought %q", plan, thought)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Built and wrote the notes." {
		t.Fatalf("texts %q", txt)
	}
	app.Wait("fleet", 10*time.Second, "usage meter", func(ev *pb.StreamEvent) bool {
		u := ev.GetUsage()
		return u != nil && u.Usage.Login == "codex:subscription" && u.Usage.Provider == "openai" && u.Usage.Utilization > 0.39 && u.Usage.Utilization < 0.41
	})
	var outputs int
	for _, ev := range app.Events("thread:" + th.Id) {
		if o := ev.GetOutputAdded(); o != nil && o.Output.GetName() == "notes.md" {
			outputs++
		}
	}
	if outputs != 1 {
		t.Fatalf("outputs %d", outputs)
	}

	// A push from Codex is an Inbox card like any other harness's; denying it declines the command.
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "push it"}})
	req := app.Wait("inbox", 30*time.Second, "push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th.Id
	}).GetApprovalRequested().Approval
	if req.Action != "push" || req.Detail != "git push origin main" || req.Harness != "codex" || req.Cwd == "" {
		t.Fatalf("card %+v", req)
	}
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req.Id, Decision: "deny", Scope: "once"}})
	stack.Eventually(t, 30*time.Second, "the push is declined", func() bool {
		tc := kit.ToolBy(app, th.Id, "shell")
		return tc != nil && tc.Tool.Title == "git push origin main" && tc.Status == "failed"
	})
	ap := kit.Calls(m.Calls(), "cx_approval")
	if last := ap[len(ap)-1]; last["command"] != "git push origin main" || last["decision"] != "decline" {
		t.Fatalf("approvals %v", ap)
	}
	kit.WaitIdle(t, app, pr.Id, th.Id)

	// You steer a long turn: Codex is interrupted and the new message runs next.
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "wait long"}})
	stack.Eventually(t, 20*time.Second, "the long turn runs", func() bool {
		txt := app.Text("thread:" + th.Id)
		return txt[len(txt)-1] == "Waiting."
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "say hi", Steer: true}})
	stack.Eventually(t, 20*time.Second, "the steer runs", func() bool {
		txt := app.Text("thread:" + th.Id)
		return txt[len(txt)-1] == "Hi after the steer."
	})
	if len(kit.Calls(m.Calls(), "cx_interrupt")) != 1 || len(kit.Calls(m.Calls(), "cx_turn_refused")) != 0 {
		t.Fatalf("interrupts %v", kit.Calls(m.Calls(), "cx_interrupt"))
	}
	for _, s := range app.Text("thread:" + th.Id) {
		if s == "Never said." {
			t.Fatal("the interrupted turn went on")
		}
	}

	// The idle process closes; a new message resumes the same Codex thread.
	stack.Eventually(t, 30*time.Second, "idle process closed", func() bool {
		for _, r := range kit.RunsOf(t, app, th.Id) {
			if r.State == "running" || r.State == "starting" {
				return false
			}
		}
		return true
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "again"}})
	stack.Eventually(t, 30*time.Second, "resumed", func() bool {
		txt := app.Text("thread:" + th.Id)
		return txt[len(txt)-1] == "Back in the same session."
	})
	starts = kit.Calls(m.Calls(), "cx_start")
	if len(starts) != 2 || starts[1]["resumed"] != true || starts[1]["session"] != starts[0]["session"] {
		t.Fatalf("resume %v", starts)
	}
	if n := len(kit.Calls(m.Calls(), "cx_device_login")); n != 2 {
		t.Fatalf("two codes, then signed in for good: got %d", n)
	}
}

const workerCodexLimit = `{"rules":[
 {"match":["stopped"],"steps":[{"usage":0.2},{"text":"Finished on the key."}]},
 {"match":["start: openai limit"],"steps":[{"text":"Starting."},{"limit":true}]}
]}`

// The ChatGPT plan hits its limit: the Codex thread waits for the reset, and the control side takes no OpenAI key to
// carry it on. A computer whose Codex is not signed in and whose daemon has OPENAI_API_KEY in its environment has
// room of its own: the thread goes on there, on that key, signed in over the protocol in a separate home, never
// through the environment, with no Sign In item and no sign-in left behind when the process ends.
func TestCodexLimitWaitsAndTheWorkersKey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	b.StartCoordinator(kit.CoordStart)
	pr := kit.NewProject(t, app, "Codex limits")
	b.Pair(app, stack.MachineOpts{Name: "cxl", Role: "code", Scenario: workerCodexLimit, Idle: 2 * time.Second})

	th := kit.StartThread(t, app, pr.Id, "start: openai limit")
	paused := kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if !strings.HasPrefix(paused.Reason, "Waiting for the limit reset at ") || paused.Fix != "It goes on by itself when the limit resets" {
		t.Fatalf("paused %q / %q", paused.Reason, paused.Fix)
	}
	app.Wait("fleet", 10*time.Second, "usage limit", func(ev *pb.StreamEvent) bool {
		u := ev.GetUsage()
		return u != nil && u.Usage.Login == "codex:subscription" && u.Usage.Status == "limited"
	})
	const key = "sk-proj-e2eOpenAIsecretValue0123456789"
	if _, err := app.Try(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "openai", Value: key}}); err == nil ||
		!strings.Contains(err.Error(), "A model key or sign-in is set on the machine, not stored here") {
		t.Fatalf("an OpenAI key for the control side: %v", err)
	}
	time.Sleep(3 * time.Second)
	if st := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail().GetThread(); st.State != "paused" {
		t.Fatalf("a limited thread before its reset: %s", st.State)
	}

	m := b.Pair(app, stack.MachineOpts{
		Name: "cxk", Role: "code", Scenario: workerCodexLimit, Idle: 2 * time.Second,
		ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1", "OPENAI_API_KEY=" + key},
	})
	stack.Eventually(t, 40*time.Second, "finished on the other computer's key", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Finished on the key."
	})
	if rs := kit.RunsOf(t, app, th.Id); len(rs) != 2 || rs[1].MachineName != "cxk" {
		t.Fatalf("runs %v", rs)
	}
	app.Wait("fleet", 10*time.Second, "the key's own meter", func(ev *pb.StreamEvent) bool {
		u := ev.GetUsage()
		return u != nil && u.Usage.Login == "codex:api_key"
	})
	sum := sha256.Sum256([]byte(key))
	keys := kit.Calls(m.Calls(), "cx_api_key")
	if len(keys) != 1 || keys[0]["hash"] != hex.EncodeToString(sum[:4]) || !strings.HasSuffix(keys[0]["home"].(string), filepath.Join("homes", "codex-key")) {
		t.Fatalf("api key sign-in %v", keys)
	}
	for _, l := range kit.Calls(m.Calls(), "cx_launch") {
		if l["has_openai_env"] != false {
			t.Fatalf("the key reached the environment: %v", l)
		}
	}
	if n := len(kit.Calls(m.Calls(), "cx_device_login")); n != 0 {
		t.Fatalf("device sign-ins on a computer with a key: %d", n)
	}
	for _, ev := range app.Events("inbox") {
		if l := ev.GetLoginRequired(); l != nil && l.MachineName == "cxk" {
			t.Fatalf("Sign In item for a computer with a key: %v", l)
		}
	}
	auth := filepath.Join(m.State, "homes", "codex-key", "auth.json")
	stack.Eventually(t, 30*time.Second, "no key sign-in left once the process ends", func() bool {
		_, err := os.Stat(auth)
		return os.IsNotExist(err)
	})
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
	if n := b.Strings(`SELECT count(*)::text FROM credentials`); n[0] != "0" {
		t.Fatalf("credentials stored: %v", n)
	}
}

// A computer whose Codex is already signed in joins without a Sign In item, and its Codex threads run on that
// sign-in.
func TestCodexMachineSignIn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Codex own")
	b.StartCoordinator(kit.CoordStart)
	own := t.TempDir()
	if err := os.WriteFile(filepath.Join(own, "auth.json"), []byte(`{"mode":"chatgpt"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m := b.Pair(app, stack.MachineOpts{
		Name: "cx", Role: "code", Idle: 3 * time.Second,
		Scenario: `{"rules":[{"match":["start: openai hello"],"steps":[{"text":"Hello from Codex."}]}]}`,
		ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1", "CODEX_HOME=" + own},
	})
	th := kit.StartThread(t, app, pr.Id, "start: openai hello")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	if txt := app.Text("thread:" + th.Id); len(txt) == 0 || txt[len(txt)-1] != "Hello from Codex." {
		t.Fatalf("texts %q", txt)
	}
	if l := loginItem(app); l != nil {
		t.Fatalf("Sign In item %v", l)
	}
	if n := len(kit.Calls(m.Calls(), "cx_device_login")); n != 0 {
		t.Fatalf("device sign-ins %d", n)
	}
	if st := kit.Calls(m.Calls(), "cx_start"); len(st) != 1 || st[0]["home"] != own {
		t.Fatalf("thread start %v", st)
	}

	// A machine that was asked before Codex here was signed in: the Sign In item clears when it next connects.
	late := t.TempDir()
	m2 := b.Pair(app, stack.MachineOpts{Name: "cx2", Role: "code", ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1", "CODEX_HOME=" + late}})
	app.Wait("inbox", 30*time.Second, "sign-in offered", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && l.MachineName == "cx2" && l.Code != ""
	})
	if err := os.WriteFile(filepath.Join(late, "auth.json"), []byte(`{"mode":"chatgpt"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m2.Proc.Kill()
	m2.Run()
	app.Wait("inbox", 30*time.Second, "the Sign In item clears", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && l.MachineName == "cx2" && l.Code == "" && l.ExpiresMs == 1
	})
}

// A thread waiting on its computer's sign-in holds no slot, whatever you write to it meanwhile: with one thread at once
// per sign-in, a second Codex thread reaches the same wait instead of queueing behind the first, and both run once you
// sign in.
func TestWaitingOnASignInHoldsNoSlot(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Codex slots")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{
		Name: "cx", Role: "code", Idle: 2 * time.Second,
		Scenario: `{"rules":[{"match":["start: openai"],"steps":[{"text":"Signed in and done."}]}]}`,
		ExtraEnv: []string{"FAKE_CODEX_SIGNED_OUT=1"},
	})
	kit.SaveSettings(app, func(st *pb.Settings) { st.MaxParallelPerSubscription = 1 })
	one := kit.StartThread(t, app, pr.Id, "start: openai one")
	kit.WaitState(t, app, pr.Id, one.Id, "needs_you")
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: one.Id, Text: "and take your time"}})
	if th := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: one.Id}}).GetThreadDetail().GetThread(); th.State != "needs_you" || th.SignIn == "" {
		t.Fatalf("after a message the thread that waits for the sign-in is %s (%q)", th.State, th.Reason)
	}
	two := kit.StartThread(t, app, pr.Id, "start: openai two")
	if w := kit.WaitState(t, app, pr.Id, two.Id, "needs_you"); w.Reason != "Waiting for you to sign in to ChatGPT" {
		t.Fatalf("the second thread waits on %q", w.Reason)
	}
	if err := os.WriteFile(filepath.Join(m.FakeDir, "codex-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, th := range []*pb.Thread{one, two} {
		stack.Eventually(t, 60*time.Second, "the thread ran after the sign-in", func() bool {
			txt := app.Text("thread:" + th.Id)
			return len(txt) > 0 && txt[len(txt)-1] == "Signed in and done."
		})
	}
}
