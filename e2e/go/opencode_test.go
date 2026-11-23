package e2e

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const coordOpenCode = `{"rules":[
 {"match":["chat.message","start: oc router"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"opencode","model":"openrouter/qwen-coder"}}]},
 {"match":["chat.message","start: oc chatgpt"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"opencode","model":"openai/gpt-5.5"}}]},
 {"match":["New event"],"steps":[{"text":"noted"}]}
]}`

const workerOpenCode = `{"rules":[
 {"match":["push it"],"steps":[{"cmd":"git push origin main"},{"text":"The push was refused."}]},
 {"match":["wait long"],"steps":[{"text":"Waiting."},{"sleep_ms":20000},{"text":"Never said."}]},
 {"match":["say hi"],"steps":[{"text":"Hi after the steer."}]},
 {"match":["again"],"steps":[{"text":"Back in the same session."}]},
 {"match":["start: oc chatgpt"],"steps":[{"text":"Done on ChatGPT."}]},
 {"match":["start: oc router"],"steps":[
   {"todo":[{"content":"Build it","status":"in_progress"},{"content":"Write notes","status":"pending"}]},
   {"think":"Plan the build."},
   {"cmd":"echo built > out.txt && cat out.txt"},
   {"write":{"path":"notes.md","content":"# Notes\nbuilt by opencode\n"}},
   {"mcp":"report_output","args":{"kind":"file","name":"notes.md","url":"notes.md"}},
   {"todo":[{"content":"Build it","status":"completed"},{"content":"Write notes","status":"completed"}]},
   {"text":"Built and wrote the notes."}]}
]}`

func keyHash(k string) string {
	h := sha256.Sum256([]byte(k))
	return hex.EncodeToString(h[:4])
}

// An OpenCode thread over ACP on a provider API key: the key reaches OpenCode through a config file that is gone
// when the process ends, never through its environment; commands, edits and fetches are permission requests that
// follow the Inbox rules; the agent tools work over MCP; you can steer; a closed session loads again without its
// history showing twice.
func TestOpenCodeOnAPIKey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "OpenCode")
	b.StartCoordinator(coordOpenCode)
	const key = "sk-or-v1-e2eOpenRouterSecret0123456789"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "openrouter", Value: key}})
	m := b.Pair(app, stack.MachineOpts{Name: "oc", Role: "code", Scenario: workerOpenCode, Idle: 3 * time.Second,
		ExtraEnv: []string{"ANTHROPIC_API_KEY=sk-ant-from-the-persons-shell-0001"}})

	th := startThread(t, app, pr.Id, "start: oc router")
	if idle := waitIdle(t, app, pr.Id, th.Id); idle.State != "review_ready" {
		t.Fatalf("after the turn: %s", idle.State)
	}
	launches := calls(m.Calls(), "oc_launch")
	if len(launches) != 1 {
		t.Fatalf("launches %v", launches)
	}
	l := launches[0]
	keys, _ := l["keys"].(map[string]any)
	if env, _ := l["key_env"].([]any); len(env) != 0 || keys["openrouter"] != keyHash(key) || len(keys) != 1 || l["config_has_key"] != false {
		t.Fatalf("the key must come through a file only: %v", l)
	}
	if !strings.HasSuffix(l["data"].(string), filepath.Join("homes", "opencode", "data")) {
		t.Fatalf("not isolated: %v", l["data"])
	}
	if perm, _ := l["permission"].(map[string]any); perm["bash"] != "ask" || perm["edit"] != "ask" || perm["webfetch"] != "ask" {
		t.Fatalf("permissions %v", l["permission"])
	}
	if ms := calls(m.Calls(), "oc_model"); len(ms) != 1 || ms[0]["model"] != "openrouter/qwen-coder" {
		t.Fatalf("model %v", ms)
	}
	sess := calls(m.Calls(), "oc_session")
	if len(sess) != 1 || sess[0]["method"] != "new" {
		t.Fatalf("sessions %v", sess)
	}
	if servers, _ := sess[0]["mcp"].([]any); len(servers) != 1 || servers[0].(map[string]any)["name"] != "agent" {
		t.Fatalf("only the agent MCP server: %v", sess[0]["mcp"])
	}
	prompts := calls(m.Calls(), "oc_prompt")
	if !strings.HasPrefix(prompts[0]["input"].(string), "Instructions for this session:") || !strings.Contains(prompts[0]["input"].(string), "start: oc router") {
		t.Fatalf("first prompt %q", prompts[0]["input"])
	}
	if tc := toolBy(app, th.Id, "execute"); tc == nil || tc.Status != "completed" || !strings.Contains(tc.Output, "built") || tc.Tool.Category != "execute" {
		t.Fatalf("command %+v", tc)
	}
	if tc := toolBy(app, th.Id, "edit"); tc == nil || tc.Status != "completed" || tc.Tool.Title != "Edit notes.md" || len(tc.Content) != 1 || !strings.Contains(tc.Content[0].Diff, "+built by opencode") {
		t.Fatalf("edit %+v", tc)
	}
	if tc := toolBy(app, th.Id, "mcp__agent__report_output"); tc == nil || tc.Status != "completed" || tc.Tool.Title != "Attach notes.md" {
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
	if plan == nil || len(plan.Steps) != 2 || plan.Steps[1].State != "done" || thought != "Plan the build." {
		t.Fatalf("plan %v thought %q", plan, thought)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Built and wrote the notes." {
		t.Fatalf("texts %q", txt)
	}
	for _, p := range calls(m.Calls(), "oc_permission") {
		if p["outcome"] != "selected" || p["option"] != "once" {
			t.Fatalf("permission %v", p)
		}
	}

	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "push it"}})
	req := app.Wait("inbox", 30*time.Second, "push approval", func(ev *pb.StreamEvent) bool {
		a := ev.GetApprovalRequested()
		return a != nil && a.Approval.Thread == th.Id
	}).GetApprovalRequested().Approval
	if req.Action != "push" || req.Detail != "git push origin main" || req.Harness != "opencode" {
		t.Fatalf("card %+v", req)
	}
	app.Do(&pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: req.Id, Decision: "deny", Scope: "once"}})
	stack.Eventually(t, 30*time.Second, "the push is rejected", func() bool {
		ps := calls(m.Calls(), "oc_permission")
		return len(ps) > 0 && ps[len(ps)-1]["title"] == "git push origin main" && ps[len(ps)-1]["option"] == "reject"
	})
	waitIdle(t, app, pr.Id, th.Id)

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
	if len(calls(m.Calls(), "oc_cancel")) != 1 || len(calls(m.Calls(), "oc_prompt_refused")) != 0 {
		t.Fatalf("cancels %v", calls(m.Calls(), "oc_cancel"))
	}

	stack.Eventually(t, 30*time.Second, "idle process closed and its key file gone", func() bool {
		for _, r := range runsOf(t, app, th.Id) {
			if r.State == "running" || r.State == "starting" {
				return false
			}
		}
		_, err := os.Stat(launches[0]["key_files"].([]any)[0].(string))
		return os.IsNotExist(err)
	})
	app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.Id, Text: "again"}})
	stack.Eventually(t, 30*time.Second, "loaded again", func() bool {
		txt := app.Text("thread:" + th.Id)
		return txt[len(txt)-1] == "Back in the same session."
	})
	if s := calls(m.Calls(), "oc_session"); len(s) != 2 || s[1]["method"] != "load" || s[1]["session"] != s[0]["session"] {
		t.Fatalf("load %v", s)
	}
	for _, s := range app.Text("thread:" + th.Id) {
		if strings.Contains(s, "REPLAYED") || s == "Never said." {
			t.Fatalf("history shown twice or the steered turn went on: %q", s)
		}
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

// On an OpenAI model OpenCode uses the computer's ChatGPT sign-in: the thread waits needing you until you finish
// the code in the Inbox, then runs on the sign-in with no key.
func TestOpenCodeChatGPTSignIn(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "OpenCode ChatGPT")
	b.StartCoordinator(coordOpenCode)
	m := b.Pair(app, stack.MachineOpts{Name: "ocg", Role: "code", Scenario: workerOpenCode})

	th := startThread(t, app, pr.Id, "start: oc chatgpt")
	waiting := waitState(t, app, pr.Id, th.Id, "needs_you")
	if waiting.Reason != "Waiting for you to sign in to ChatGPT" {
		t.Fatalf("waiting %q", waiting.Reason)
	}
	l := app.Wait("inbox", 20*time.Second, "Sign In item", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && l.Harness == "opencode" && strings.HasPrefix(l.Code, "OCFK-") && l.Url == "https://auth.openai.com/codex/device" && l.MachineName == "ocg"
	}).GetLoginRequired()
	stack.Eventually(t, 10*time.Second, "the thread points at the item", func() bool {
		th := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail().GetThread()
		return th.SignIn == "login:opencode:"+l.Machine
	})
	if err := os.WriteFile(filepath.Join(m.FakeDir, "opencode-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, app, pr.Id, th.Id)
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Done on ChatGPT." {
		t.Fatalf("texts %q", txt)
	}
	launches := calls(m.Calls(), "oc_launch")
	if len(launches) != 1 || launches[0]["chatgpt"] != true || len(launches[0]["keys"].(map[string]any)) != 0 {
		t.Fatalf("launch %v", launches)
	}
	if dl := calls(m.Calls(), "oc_device_login"); len(dl) != 1 || !strings.Contains(strings.Join(strings.Fields(strings.Trim(strings.ReplaceAll(stringsOf(dl[0]["args"]), ",", " "), "[]")), " "), "-p openai") {
		t.Fatalf("device login %v", dl)
	}
	stack.Eventually(t, 10*time.Second, "the Sign In item clears", func() bool {
		l := loginItem(app)
		return l != nil && l.Code == ""
	})
}

func stringsOf(v any) string {
	xs, _ := v.([]any)
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i], _ = x.(string)
	}
	return strings.Join(out, " ")
}

// Where OpenCode's ChatGPT sign-in cannot start, the computer marks it unavailable and the thread goes on at once on
// the OpenAI API key, without waiting on you; the next thread does not try the sign-in again.
func TestOpenCodeChatGPTUnavailableUsesKey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := newProject(t, app, "OpenCode fallback")
	b.StartCoordinator(coordOpenCode)
	const key = "sk-proj-e2eOpenCodeFallback0123456789"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "openai", Value: key}})
	m := b.Pair(app, stack.MachineOpts{Name: "ocf", Role: "code", Scenario: workerOpenCode})
	if err := os.WriteFile(filepath.Join(m.FakeDir, "opencode-device-broken"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		th := startThread(t, app, pr.Id, "start: oc chatgpt")
		waitIdle(t, app, pr.Id, th.Id)
		for _, ev := range app.Events("chat:" + pr.Id) {
			if s := ev.GetThreadState(); s != nil && s.Thread.Id == th.Id && s.Thread.State == "needs_you" {
				t.Fatalf("thread %d waited on you", i)
			}
		}
		launches := calls(m.Calls(), "oc_launch")
		if keys := launches[len(launches)-1]["keys"].(map[string]any); keys["openai"] != keyHash(key) {
			t.Fatalf("launch %d keys %v", i, keys)
		}
	}
	if dl := calls(m.Calls(), "oc_device_login"); len(dl) != 1 {
		t.Fatalf("sign-in tried %d times", len(dl))
	}
	if _, err := os.Stat(filepath.Join(m.State, "homes", "opencode", "chatgpt-unavailable")); err != nil {
		t.Fatal("not marked unavailable")
	}
}
