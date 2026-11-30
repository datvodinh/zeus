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
	pb "example.com/app/services/gen/protocolv1"
)

const coordOpenCode = `{"rules":[
 {"match":["chat.message","start: oc router"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"opencode","model":"openrouter/qwen-coder"}}]},
 {"match":["chat.message","start: oc chatgpt"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"opencode","model":"openai/gpt-5.5"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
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
	pr := kit.NewProject(t, app, "OpenCode")
	b.StartCoordinator(coordOpenCode)
	const key = "sk-or-v1-e2eOpenRouterSecret0123456789"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "openrouter", Value: key}})
	m := b.Pair(app, stack.MachineOpts{
		Name: "oc", Role: "code", Scenario: workerOpenCode, Idle: 3 * time.Second,
		ExtraEnv: []string{"ANTHROPIC_API_KEY=sk-ant-from-the-persons-shell-0001"},
	})

	th := kit.StartThread(t, app, pr.Id, "start: oc router")
	if idle := kit.WaitIdle(t, app, pr.Id, th.Id); idle.State != "review_ready" {
		t.Fatalf("after the turn: %s", idle.State)
	}
	launches := kit.Calls(m.Calls(), "acp_launch")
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
	if ms := kit.Calls(m.Calls(), "acp_model"); len(ms) != 1 || ms[0]["model"] != "openrouter/qwen-coder" {
		t.Fatalf("model %v", ms)
	}
	sess := kit.Calls(m.Calls(), "acp_session")
	if len(sess) != 1 || sess[0]["method"] != "new" {
		t.Fatalf("sessions %v", sess)
	}
	if servers, _ := sess[0]["mcp"].([]any); len(servers) != 1 || servers[0].(map[string]any)["name"] != "agent" {
		t.Fatalf("only the agent MCP server: %v", sess[0]["mcp"])
	}
	prompts := kit.Calls(m.Calls(), "acp_prompt")
	if !strings.HasPrefix(prompts[0]["input"].(string), "Instructions for this session:") || !strings.Contains(prompts[0]["input"].(string), "start: oc router") {
		t.Fatalf("first prompt %q", prompts[0]["input"])
	}
	if tc := kit.ToolBy(app, th.Id, "execute"); tc == nil || tc.Status != "completed" || !strings.Contains(tc.Output, "built") || tc.Tool.Category != "execute" {
		t.Fatalf("command %+v", tc)
	}
	if tc := kit.ToolBy(app, th.Id, "edit"); tc == nil || tc.Status != "completed" || tc.Tool.Title != "Edit notes.md" || len(tc.Content) != 1 || !strings.Contains(tc.Content[0].Diff, "+built by opencode") {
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
	if plan == nil || len(plan.Steps) != 2 || plan.Steps[1].State != "done" || thought != "Plan the build." {
		t.Fatalf("plan %v thought %q", plan, thought)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Built and wrote the notes." {
		t.Fatalf("texts %q", txt)
	}
	for _, p := range kit.Calls(m.Calls(), "acp_permission") {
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
		ps := kit.Calls(m.Calls(), "acp_permission")
		return len(ps) > 0 && ps[len(ps)-1]["title"] == "git push origin main" && ps[len(ps)-1]["option"] == "reject"
	})
	kit.WaitIdle(t, app, pr.Id, th.Id)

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
	if len(kit.Calls(m.Calls(), "acp_cancel")) != 1 || len(kit.Calls(m.Calls(), "acp_prompt_refused")) != 0 {
		t.Fatalf("cancels %v", kit.Calls(m.Calls(), "acp_cancel"))
	}

	stack.Eventually(t, 30*time.Second, "idle process closed and its key file gone", func() bool {
		for _, r := range kit.RunsOf(t, app, th.Id) {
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
	if s := kit.Calls(m.Calls(), "acp_session"); len(s) != 2 || s[1]["method"] != "load" || s[1]["session"] != s[0]["session"] {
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
	pr := kit.NewProject(t, app, "OpenCode ChatGPT")
	b.StartCoordinator(coordOpenCode)
	m := b.Pair(app, stack.MachineOpts{Name: "ocg", Role: "code", Scenario: workerOpenCode})

	th := kit.StartThread(t, app, pr.Id, "start: oc chatgpt")
	waiting := kit.WaitState(t, app, pr.Id, th.Id, "needs_you")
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
	kit.WaitIdle(t, app, pr.Id, th.Id)
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Done on ChatGPT." {
		t.Fatalf("texts %q", txt)
	}
	launches := kit.Calls(m.Calls(), "acp_launch")
	if len(launches) != 1 || launches[0]["chatgpt"] != true || len(launches[0]["keys"].(map[string]any)) != 0 {
		t.Fatalf("launch %v", launches)
	}
	if dl := kit.Calls(m.Calls(), "acp_device_login"); len(dl) != 1 || !strings.Contains(strings.Join(strings.Fields(strings.Trim(strings.ReplaceAll(stringsOf(dl[0]["args"]), ",", " "), "[]")), " "), "-p openai") {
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
	pr := kit.NewProject(t, app, "OpenCode fallback")
	b.StartCoordinator(coordOpenCode)
	const key = "sk-proj-e2eOpenCodeFallback0123456789"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "openai", Value: key}})
	m := b.Pair(app, stack.MachineOpts{Name: "ocf", Role: "code", Scenario: workerOpenCode})
	if err := os.WriteFile(filepath.Join(m.FakeDir, "opencode-device-broken"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		th := kit.StartThread(t, app, pr.Id, "start: oc chatgpt")
		kit.WaitIdle(t, app, pr.Id, th.Id)
		for _, ev := range app.Events("chat:" + pr.Id) {
			if s := ev.GetThreadState(); s != nil && s.Thread.Id == th.Id && s.Thread.State == "needs_you" {
				t.Fatalf("thread %d waited on you", i)
			}
		}
		launches := kit.Calls(m.Calls(), "acp_launch")
		if keys := launches[len(launches)-1]["keys"].(map[string]any); keys["openai"] != keyHash(key) {
			t.Fatalf("launch %d keys %v", i, keys)
		}
	}
	if dl := kit.Calls(m.Calls(), "acp_device_login"); len(dl) != 1 {
		t.Fatalf("sign-in tried %d times", len(dl))
	}
	if _, err := os.Stat(filepath.Join(m.State, "homes", "opencode", "chatgpt-unavailable")); err != nil {
		t.Fatal("not marked unavailable")
	}
}

// An OpenCode coordinator host leases its model login on every wake. The provider key reaches OpenCode only as a file
// in the host's own folder and is gone once the turn ends; OpenAI models use the ChatGPT sign-in OpenCode keeps
// there. Settings refuses a host no login can run and flags one whose key went away, and a wake passes over such a
// host with one quiet line.
func TestCoordinatorOnOpenCode(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	app.Subscribe("inbox")
	pr := kit.NewProject(t, app, "OpenCode host")
	home := t.TempDir()
	answer := func(text string) {
		t.Helper()
		app.Wait("chat:"+pr.Id, 30*time.Second, text, func(ev *pb.StreamEvent) bool {
			m := ev.GetChatMessage()
			return m != nil && m.Author == "coordinator" && m.Text == text
		})
	}
	st := app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
	st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "opencode", Model: "xai/grok-4", Login: "api_key"}, {Harness: "claude-code", Model: "opus", Login: "subscription"}}
	if _, err := app.Try(&pb.Request_SettingsSet{SettingsSet: st}); err == nil || !strings.Contains(err.Error(), "No login for xai/grok-4") {
		t.Fatalf("a host with no login was accepted: %v", err)
	}
	const key = "xai-e2eGrokSecret0123456789abcdef"
	app.Do(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "xai", Value: key}})
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
	c := b.StartCoordinator(`{"rules":[
	 {"match":["hello grok"],"model":"xai/grok-4","steps":[{"cmd":"rm -rf /tmp/x"},{"mcp":"post_message","args":{"text":"Answered on OpenCode."}}]},
	 {"match":["signed in now"],"model":"openai/gpt-5.5","steps":[{"mcp":"post_message","args":{"text":"Answered on ChatGPT after signing in."}}]},
	 {"match":["hello chatgpt"],"model":"openai/gpt-5.5","steps":[{"mcp":"post_message","args":{"text":"Answered on ChatGPT."}}]},
	 {"match":["hello chatgpt"],"model":"opus","steps":[{"mcp":"post_message","args":{"text":"Answered on Claude."}}]}
	]}`, "COORDINATOR_HOME="+home)

	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello grok"}})
	answer("Answered on OpenCode.")
	launches := kit.Calls(c.Calls(), "acp_launch")
	if len(launches) != 1 {
		t.Fatalf("launches %v", launches)
	}
	l := launches[0]
	keys, _ := l["keys"].(map[string]any)
	if env, _ := l["key_env"].([]any); len(env) != 0 || keys["xai"] != keyHash(key) || len(keys) != 1 || l["config_has_key"] != false {
		t.Fatalf("the key must come through a file only: %v", l)
	}
	if l["data"] != filepath.Join(home, "homes", "opencode", "data") {
		t.Fatalf("not the host's own folder: %v", l["data"])
	}
	if perm, _ := l["permission"].(map[string]any); perm["bash"] != "deny" || perm["edit"] != "deny" || perm["webfetch"] != "deny" {
		t.Fatalf("the host has tools of its own: %v", l["permission"])
	}
	if len(kit.Calls(c.Calls(), "exec")) != 0 {
		t.Fatal("the host ran a command")
	}
	files, _ := l["key_files"].([]any)
	if len(files) != 1 || !strings.HasPrefix(files[0].(string), filepath.Join(home, "homes", "opencode")) {
		t.Fatalf("key file %v", files)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(files[0].(string)); os.IsNotExist(err) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the key file outlived the turn")
		}
		time.Sleep(100 * time.Millisecond)
	}
	sess := kit.Calls(c.Calls(), "acp_session")
	if servers, _ := sess[0]["mcp"].([]any); len(servers) != 1 || servers[0].(map[string]any)["name"] != "coordinator" || !strings.HasPrefix(servers[0].(map[string]any)["url"].(string), "http://127.0.0.1:") {
		t.Fatalf("coordinator MCP %v", sess[0]["mcp"])
	}

	var name string
	for _, cr := range app.Do(&pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}).GetCredentials().Credentials {
		if cr.Provider == "xai" {
			name = cr.Name
		}
	}
	app.Do(&pb.Request_CredentialRevoke{CredentialRevoke: &pb.CredentialRevoke{Kind: "api_key", Name: name, Delete: true}})
	st = app.Do(&pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}).GetSettings()
	if !st.CoordinatorHosts[0].NoLogin || st.CoordinatorHosts[1].NoLogin {
		t.Fatalf("Settings should flag the host whose key went away: %v", st.CoordinatorHosts)
	}
	st.BriefTime = "09:00"
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})

	auth := filepath.Join(home, "homes", "opencode", "data", "opencode", "auth.json")
	if err := os.MkdirAll(filepath.Dir(auth), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(auth, []byte(`{"openai":{"type":"oauth","refresh":"r","access":"a","expires":0}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: "opencode", Model: "openai/gpt-5.5", Login: "subscription"}, {Harness: "claude-code", Model: "opus", Login: "subscription"}}
	app.Do(&pb.Request_SettingsSet{SettingsSet: st})
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello chatgpt"}})
	answer("Answered on ChatGPT.")
	launches = kit.Calls(c.Calls(), "acp_launch")
	if l := launches[len(launches)-1]; l["chatgpt"] != true || len(l["key_files"].([]any)) != 0 {
		t.Fatalf("an OpenAI model on the host's ChatGPT sign-in: %v", l)
	}

	if err := os.Remove(auth); err != nil {
		t.Fatal(err)
	}
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "hello chatgpt again"}})
	hc := app.Wait("chat:"+pr.Id, 30*time.Second, "host passed over", func(ev *pb.StreamEvent) bool { return ev.GetHostChanged() != nil }).GetHostChanged()
	if hc.Harness != "claude-code" || hc.Reason != "no_login" || hc.SkippedModel != "openai/gpt-5.5" {
		t.Fatalf("host changed %v", hc)
	}
	answer("Answered on Claude.")
	if n := len(kit.Calls(c.Calls(), "acp_launch")); n != len(launches) {
		t.Fatalf("OpenCode started with no login: %d launches", n)
	}

	// Meanwhile the coordinator asked for its own ChatGPT sign-in in OpenCode, in its own folder, from the Inbox.
	login := app.Wait("inbox", 30*time.Second, "coordinator sign-in", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && l.Machine == "coordinator" && l.Code != ""
	}).GetLoginRequired()
	if login.Harness != "opencode" || login.MachineName != "Coordinator" || !strings.HasPrefix(login.Url, "https://") {
		t.Fatalf("sign-in row %v", login)
	}
	dl := kit.Calls(c.Calls(), "acp_device_login")
	if len(dl) != 1 || dl[0]["data"] != filepath.Join(home, "homes", "opencode", "data") {
		t.Fatalf("device sign-in %v", dl)
	}
	if err := os.WriteFile(filepath.Join(c.FakeDir, "opencode-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	app.Wait("inbox", 30*time.Second, "sign-in row cleared", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && l.Machine == "coordinator" && l.Code == "" && l.ExpiresMs == 1
	})
	app.Wait("chat:"+pr.Id, 30*time.Second, "back on the signed-in host", func(ev *pb.StreamEvent) bool {
		h := ev.GetHostChanged()
		return h != nil && h.Reason == "signed_in" && h.Harness == "opencode" && h.Model == "openai/gpt-5.5"
	})
	app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: pr.Id, Text: "signed in now"}})
	answer("Answered on ChatGPT after signing in.")
	if l := kit.Calls(c.Calls(), "acp_launch"); l[len(l)-1]["chatgpt"] != true {
		t.Fatalf("not on the new sign-in: %v", l[len(l)-1])
	}
}
