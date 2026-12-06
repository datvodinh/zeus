package logins

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

const coordGeminiGrok = `{"rules":[
 {"match":["chat.message","start: gemini"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"gemini-cli","model":"gemini-3.1-pro-preview"}}]},
 {"match":["chat.message","start: grok"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"code"},"harness":"grok-build","model":"grok-4.6"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

const workerGeminiGrok = `{"rules":[
 {"match":["Continue where you stopped"],"steps":[{"text":"Finished on the key."}]},
 {"match":["start: gemini"],"steps":[{"text":"Building."},{"cmd":"echo built"},{"text":"Built on Gemini."}]},
 {"match":["start: grok"],"steps":[{"text":"Starting on Grok."},{"limit":true}]}
]}`

// Gemini CLI runs over ACP on the Gemini API key in its computer's daemon environment: it signs in with the key's ACP method, keeps its settings and
// sessions in the computer's own folder with usage statistics off, gets none of the person's other keys, and its
// commands come back as tool calls under the usual approvals.
func TestGeminiOnAPIKey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Gemini")
	b.StartCoordinator(coordGeminiGrok)
	const key = "AIzaSyE2EGeminiSecret0123456789abcdefgh"
	m := b.Pair(app, stack.MachineOpts{
		Name: "gem", Role: "code", Scenario: workerGeminiGrok, Idle: 3 * time.Second,
		ExtraEnv: []string{"GEMINI_API_KEY=" + key, "ANTHROPIC_API_KEY=sk-ant-from-the-persons-shell-0001", "XAI_API_KEY=xai-from-the-persons-shell-0001"},
	})

	th := kit.StartThread(t, app, pr.Id, "start: gemini")
	kit.WaitIdle(t, app, pr.Id, th.Id)
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "Built on Gemini." {
		t.Fatalf("texts %q", txt)
	}
	launches := kit.Calls(m.Calls(), "acp_launch")
	if len(launches) != 1 || launches[0]["flavor"] != "gemini" {
		t.Fatalf("launches %v", launches)
	}
	l := launches[0]
	if env := stringsOf(l["key_env"]); env != "GEMINI_API_KEY" || l["keys"].(map[string]any)["google"] != keyHash(key) {
		t.Fatalf("only the Gemini key, for Gemini alone: %v", l)
	}
	if l["data"] != filepath.Join(m.State, "homes", "gemini-cli") {
		t.Fatalf("not isolated: %v", l["data"])
	}
	settings, _ := l["settings"].(map[string]any)
	if privacy, _ := settings["privacy"].(map[string]any); privacy["usageStatisticsEnabled"] != false {
		t.Fatalf("usage statistics left on: %v", settings)
	}
	if tools, _ := settings["tools"].(map[string]any); !strings.Contains(fmt.Sprint(tools["exclude"]), "save_memory") {
		t.Fatalf("Gemini's own memory left on: %v", settings)
	}
	if auth := kit.Calls(m.Calls(), "acp_auth"); len(auth) != 1 || auth[0]["method"] != "gemini-api-key" || auth[0]["ok"] != true {
		t.Fatalf("sign-in %v", auth)
	}
	if ms := kit.Calls(m.Calls(), "acp_model"); len(ms) != 1 || ms[0]["model"] != "gemini-3.1-pro-preview" || ms[0]["method"] != "set_model" {
		t.Fatalf("model %v", ms)
	}
	if tc := kit.ToolBy(app, th.Id, "execute"); tc == nil || tc.Status != "completed" || !strings.Contains(tc.Output, "built") {
		t.Fatalf("command %+v", tc)
	}
	if strings.Contains(b.Proc.Output(), key) || strings.Contains(m.Proc.Output(), key) {
		t.Fatal("key leaked into a log")
	}
	if n := b.Strings(`SELECT count(*)::text FROM credentials`); n[0] != "0" {
		t.Fatalf("credentials stored: %v", n)
	}
}

// signInRow waits until a computer has said whether a harness is signed in on it.
func signInRow(t *testing.T, app *stack.App, machine, harness, state string) {
	t.Helper()
	stack.Eventually(t, 30*time.Second, machine+" says "+harness+" is "+state, func() bool {
		for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			for _, s := range mc.SignIns {
				if mc.Name == machine && s.Harness == harness {
					return s.State == state
				}
			}
		}
		return false
	})
}

// Gemini CLI starts only on a computer whose daemon has a Gemini key: with none the thread waits and says which
// variable to set where, and it starts on the computer that has the key once one joins.
func TestGeminiNeedsAKey(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Gemini no key")
	b.StartCoordinator(coordGeminiGrok)
	m := b.Pair(app, stack.MachineOpts{Name: "gemn", Role: "code", Scenario: workerGeminiGrok})
	signInRow(t, app, "gemn", "gemini-cli", "no")
	th := kit.StartThread(t, app, pr.Id, "start: gemini")
	paused := kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if paused.Reason != "No worker has a Gemini key" || paused.Fix != "Set GEMINI_API_KEY in a worker's daemon environment" {
		t.Fatalf("paused %q / %q", paused.Reason, paused.Fix)
	}
	if _, err := app.Try(&pb.Request_CredentialSet{CredentialSet: &pb.CredentialSet{Kind: "api_key", Provider: "google", Value: "AIzaSyE2EGeminiLater0123456789abcdefgh"}}); err == nil {
		t.Fatal("the control side took a Gemini key")
	}
	k := b.Pair(app, stack.MachineOpts{Name: "gemk", Role: "code", Scenario: workerGeminiGrok, ExtraEnv: []string{"GEMINI_API_KEY=AIzaSyE2EGeminiLater0123456789abcdefgh"}})
	stack.Eventually(t, 40*time.Second, "built once a computer has the key", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Built on Gemini."
	})
	if rs := kit.RunsOf(t, app, th.Id); len(rs) != 1 || rs[0].MachineName != "gemk" {
		t.Fatalf("runs %v", rs)
	}
	if n, kn := len(kit.Calls(m.Calls(), "acp_launch")), len(kit.Calls(k.Calls(), "acp_launch")); n != 0 || kn != 1 {
		t.Fatalf("Gemini launches: %d with no key, %d with it", n, kn)
	}
}

// Grok Build signs in to Grok once per computer from the Inbox. When the plan hits its limit the thread waits until
// the reset Grok reports. A computer whose daemon has XAI_API_KEY has room of its own: the thread goes on there
// through Grok's key sign-in, with no Sign In item.
func TestGrokSignInLimitThenAPIKey(t *testing.T) {
	// The broker holds this project: a meter is kept where a project's records are, and the test reads it there.
	b := stack.StartBroker(t, stack.Options{Args: []string{"-records-on-host=false"}})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Grok")
	b.StartCoordinator(coordGeminiGrok)
	m := b.Pair(app, stack.MachineOpts{Name: "grk", Role: "code", Scenario: workerGeminiGrok, Idle: 3 * time.Second})

	th := kit.StartThread(t, app, pr.Id, "start: grok")
	waiting := kit.WaitState(t, app, pr.Id, th.Id, "needs_you")
	if waiting.Reason != "Waiting for you to sign in to Grok" {
		t.Fatalf("waiting %q", waiting.Reason)
	}
	l := app.Wait("inbox", 20*time.Second, "Sign In item", func(ev *pb.StreamEvent) bool {
		l := ev.GetLoginRequired()
		return l != nil && l.Harness == "grok-build" && strings.HasPrefix(l.Code, "GRFK-") &&
			strings.HasPrefix(l.Url, "https://accounts.x.ai/oauth2/device?user_code=GRFK-") && l.MachineName == "grk"
	}).GetLoginRequired()
	stack.Eventually(t, 10*time.Second, "the thread points at the item", func() bool {
		th := app.Do(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.Id}}).GetThreadDetail().GetThread()
		return th.SignIn == "login:grok-build:"+l.Machine
	})
	if dl := kit.Calls(m.Calls(), "acp_device_login"); len(dl) != 1 || stringsOf(dl[0]["args"]) != "login --device-auth" || dl[0]["data"] != filepath.Join(m.State, "homes", "grok-build") {
		t.Fatalf("device login %v", dl)
	}
	if err := os.WriteFile(filepath.Join(m.FakeDir, "grok-device-ok"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	paused := kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if !strings.Contains(paused.Reason, "limit reset") {
		t.Fatalf("paused %q", paused.Reason)
	}
	lim := app.Wait("fleet", 10*time.Second, "usage limit", func(ev *pb.StreamEvent) bool {
		u := ev.GetUsage()
		return u != nil && u.Usage.Login == "grok-build:subscription" && u.Usage.Status == "limited"
	}).GetUsage().Usage
	if d := time.Until(time.UnixMilli(lim.ResetsMs)); d < 2*time.Hour+25*time.Minute || d > 2*time.Hour+31*time.Minute {
		t.Fatalf("the reset Grok reported (in 2h30m) was not kept: %v", d)
	}
	launches := kit.Calls(m.Calls(), "acp_launch")
	if len(launches) != 1 || launches[0]["chatgpt"] != true || len(launches[0]["key_env"].([]any)) != 0 || len(kit.Calls(m.Calls(), "acp_auth")) != 0 {
		t.Fatalf("first run on the Grok sign-in: %v", launches)
	}

	const key = "xai-e2eGrokApiSecret0123456789abcdef"
	m2 := b.Pair(app, stack.MachineOpts{Name: "grk2", Role: "code", Scenario: workerGeminiGrok, Idle: 3 * time.Second, ExtraEnv: []string{"XAI_API_KEY=" + key}})
	stack.Eventually(t, 40*time.Second, "finished on the key", func() bool {
		txt := app.Text("thread:" + th.Id)
		return len(txt) > 0 && txt[len(txt)-1] == "Finished on the key."
	})
	if rs := kit.RunsOf(t, app, th.Id); rs[len(rs)-1].MachineName != "grk2" {
		t.Fatalf("runs %v", rs)
	}
	if n := len(kit.Calls(m2.Calls(), "acp_device_login")); n != 0 {
		t.Fatalf("device sign-ins on a computer with a key: %d", n)
	}
	launches = kit.Calls(m2.Calls(), "acp_launch")
	last := launches[len(launches)-1]
	if stringsOf(last["key_env"]) != "XAI_API_KEY" || last["keys"].(map[string]any)["xai"] != keyHash(key) {
		t.Fatalf("second run on the key: %v", last)
	}
	auth := kit.Calls(m2.Calls(), "acp_auth")
	if !slices.ContainsFunc(auth, func(a map[string]any) bool { return a["method"] == "xai.api_key" && a["ok"] == true }) {
		t.Fatalf("key sign-in %v", auth)
	}
	for _, s := range []string{"thread:" + th.Id, "chat:" + pr.Id, "fleet", "inbox"} {
		for _, ev := range app.Events(s) {
			if strings.Contains(ev.String(), key) {
				t.Fatalf("key leaked into %s", s)
			}
		}
	}
}
