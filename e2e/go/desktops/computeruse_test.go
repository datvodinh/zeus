package desktops

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/services/gen/protocolv1"
)

// fakeMessages is the Messages API for the daemon's computer-use agent: it answers a scripted sequence of turns
// and keeps every request so the test can check what the agent sent.
type fakeMessages struct {
	srv  *httptest.Server
	mu   sync.Mutex
	reqs []map[string]any
	hdrs []http.Header
	// replies[i] answers the i-th request: content blocks and stop reason.
	replies []func(req map[string]any) (content []map[string]any, stop string)
}

func newFakeMessages(t *testing.T) *fakeMessages {
	f := &fakeMessages{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasPrefix(r.URL.Path, "/v1/messages") {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		var req map[string]any
		_ = json.Unmarshal(b, &req)
		f.mu.Lock()
		n := len(f.reqs)
		f.reqs = append(f.reqs, req)
		f.hdrs = append(f.hdrs, r.Header.Clone())
		var reply func(map[string]any) ([]map[string]any, string)
		if n < len(f.replies) {
			reply = f.replies[n]
		}
		f.mu.Unlock()
		content, stop := []map[string]any{{"type": "text", "text": "Nothing more to do."}}, "end_turn"
		if reply != nil {
			content, stop = reply(req)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": fmt.Sprintf("msg_%d", n), "type": "message", "role": "assistant", "model": req["model"],
			"content": content, "stop_reason": stop, "stop_sequence": nil,
			"usage": map[string]any{"input_tokens": 1000, "output_tokens": 100, "cache_creation_input_tokens": 0, "cache_read_input_tokens": 0},
		})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeMessages) requests() ([]map[string]any, []http.Header) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]any(nil), f.reqs...), append([]http.Header(nil), f.hdrs...)
}

// lastResults are the tool_result blocks of a request's last user message.
func lastResults(req map[string]any) map[string]map[string]any {
	msgs, _ := req["messages"].([]any)
	out := map[string]map[string]any{}
	if len(msgs) == 0 {
		return out
	}
	last, _ := msgs[len(msgs)-1].(map[string]any)
	blocks, _ := last["content"].([]any)
	for _, b := range blocks {
		if m, _ := b.(map[string]any); m["type"] == "tool_result" {
			out[m["tool_use_id"].(string)] = m
		}
	}
	return out
}

func toolUse(id, name string, input map[string]any, toolset bool) map[string]any {
	b := map[string]any{"type": "tool_use", "id": id, "name": name, "input": input}
	if toolset {
		b["toolset_name"] = "computer"
	}
	return b
}

const coordComputerUse = `{"rules":[
 {"match":["chat.message","start:"],"steps":[
   {"mcp":"start_thread","args":{"title":"{{env.text}}","goal":"{{env.text}}","needs":{"kind":"computer"},"harness":"computer-use"}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}
]}`

// On a computer with no Claude Code, the daemon's own agent drives the screen on the Anthropic API key: the computer
// toolset with what this computer can do, the same Inbox approvals as Claude Code's computer tools, a failed action
// stopping the rest of its batch, agent tools alongside, and the spend counted against the key's daily cap.
func TestComputerUseAgentOnTheAPIKey(t *testing.T) {
	api := newFakeMessages(t)
	api.replies = []func(map[string]any) ([]map[string]any, string){
		func(map[string]any) ([]map[string]any, string) {
			return []map[string]any{{"type": "text", "text": "I will look at the screen first."}, toolUse("tu1", "screenshot", map[string]any{}, true)}, "tool_use"
		},
		func(map[string]any) ([]map[string]any, string) {
			return []map[string]any{
				toolUse("tu2", "left_click", map[string]any{"coordinate": []int{640, 400}}, true),
				toolUse("tu3", "type", map[string]any{"text": "hello"}, true),
			}, "tool_use"
		},
		func(map[string]any) ([]map[string]any, string) {
			return []map[string]any{toolUse("tu4", "report_output", map[string]any{"kind": "link", "name": "Notes", "url": "https://example.com/notes"}, false)}, "tool_use"
		},
		func(map[string]any) ([]map[string]any, string) {
			return []map[string]any{{"type": "text", "text": "The click was refused, so I stopped and left notes."}}, "end_turn"
		},
	}

	b := stack.StartBroker(t, stack.Options{})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Desk")
	b.StartCoordinator(coordComputerUse)
	desk := b.Pair(app, stack.MachineOpts{Name: "desk", Role: "computer", ExtraEnv: []string{"ANTHROPIC_BASE_URL=" + api.srv.URL}})
	stack.Eventually(t, 30*time.Second, "desk says it has no Anthropic key", func() bool {
		for _, mc := range app.Do(&pb.Request_MachineList{MachineList: &pb.MachineList{}}).GetMachines().GetMachines() {
			for _, s := range mc.SignIns {
				if mc.Name == "desk" && s.Harness == "computer-use" {
					return s.State == "no"
				}
			}
		}
		return false
	})

	// Without an Anthropic key in the computer's daemon environment the agent is not available there, and the thread
	// waits and says what to set.
	th := kit.StartThread(t, app, pr.Id, "start: say hello")
	paused := kit.WaitState(t, app, pr.Id, th.Id, "paused")
	if paused.PauseReason != "no_computer" || paused.Reason != "No worker has an Anthropic key" || paused.Fix != "Set ANTHROPIC_API_KEY in a worker's daemon environment" {
		t.Fatalf("paused %+v", paused)
	}
	if n, _ := api.requests(); len(n) != 0 {
		t.Fatal("the agent ran without a key")
	}

	// Every step asks in dev, so the agent's screen actions reach the Inbox like Claude Code's do.
	kit.SaveSettings(app, func(s *pb.Settings) { s.EnvDefaults["dev"] = "ask_every" })
	const key = "sk-ant-e2e-computer-use-0001"
	desk.Proc.Stop()
	desk.SetEnv("ANTHROPIC_API_KEY=" + key)
	desk.Run()

	// The key on the computer alone brings the waiting thread back; resuming by hand then has nothing to start.
	seen := map[string]bool{}
	shot := kit.PendingCard(t, app, th, seen)
	if _, err := app.Try(&pb.Request_ThreadAct{ThreadAct: &pb.ThreadAct{Thread: th.Id, Action: "resume"}}); err == nil {
		t.Fatal("resume started a second run")
	}
	if shot.Action != "cu_action" || shot.Detail != "screenshot" || shot.Harness != "computer-use" {
		t.Fatalf("screenshot card %+v", shot)
	}
	_ = kit.Resolve(app, shot.Id, "allow", "once", nil)
	click := kit.PendingCard(t, app, th, seen)
	if click.Action != "cu_action" || click.Detail != "click" {
		t.Fatalf("click card %+v", click)
	}
	_ = kit.Resolve(app, click.Id, "deny", "once", nil)
	kit.WaitFinished(t, app, th.Id, 1)

	reqs, hdrs := api.requests()
	if len(reqs) != 4 {
		t.Fatalf("%d requests", len(reqs))
	}
	first := reqs[0]
	if first["model"] != "claude-opus-5-5" || first["fallbacks"] != "default" || (hdrs[0].Get("X-Api-Key") != key && hdrs[0].Get("Authorization") != "Bearer "+key) ||
		!strings.Contains(hdrs[0].Get("Anthropic-Beta"), "server-side-fallback-2026-07-01") {
		t.Fatalf("request %v / %v", first["model"], hdrs[0])
	}
	var toolset map[string]any
	names := map[string]bool{}
	for _, tl := range first["tools"].([]any) {
		m := tl.(map[string]any)
		if m["type"] == "computer_toolset_20260801" {
			toolset = m
		} else {
			names[fmt.Sprint(m["name"])] = true
		}
	}
	if toolset == nil || toolset["name"] != nil || toolset["display_width_px"] != nil {
		t.Fatalf("toolset %v", toolset)
	}
	cfg, _ := toolset["configs"].(map[string]any)
	for _, off := range []string{"zoom", "left_click_drag", "mouse_move", "hold_key"} {
		if c, _ := cfg[off].(map[string]any); c["enabled"] != false {
			t.Fatalf("%s offered though this computer cannot do it: %v", off, cfg)
		}
	}
	if cfg["left_click"] != nil || !names["message_coordinator"] || !names["report_output"] || names["computer_click"] {
		t.Fatalf("tools %v %v", cfg, names)
	}
	// The screenshot went back as an image, echoing the toolset.
	r1 := lastResults(reqs[1])["tu1"]
	content, _ := r1["content"].([]any)
	if len(content) == 0 {
		b, _ := json.Marshal(reqs[1]["messages"])
		t.Fatalf("screenshot result missing: %.3000s", b)
	}
	img, _ := content[0].(map[string]any)
	if r1["toolset_name"] != "computer" || img["type"] != "image" {
		t.Fatalf("screenshot result %v", r1)
	}
	// The refused click is an error, and the rest of its batch was not run.
	r2 := lastResults(reqs[2])
	if r2["tu2"]["is_error"] != true || !strings.Contains(fmt.Sprint(r2["tu2"]["content"]), "Denied") || r2["tu2"]["toolset_name"] != "computer" {
		t.Fatalf("click result %v", r2["tu2"])
	}
	if r2["tu3"]["is_error"] != true || !strings.Contains(fmt.Sprint(r2["tu3"]["content"]), "Not executed: an earlier computer action in this turn failed.") {
		t.Fatalf("type result %v", r2["tu3"])
	}
	// An agent tool is an ordinary tool: no toolset echo, and it reached the broker.
	if r4 := lastResults(reqs[3])["tu4"]; r4 == nil || r4["toolset_name"] != nil || r4["is_error"] == true {
		t.Fatalf("report_output result %v", r4)
	}
	var out *pb.Output
	for _, ev := range app.Events("thread:" + th.Id) {
		if o := ev.GetOutputAdded(); o != nil {
			out = o.Output
		}
	}
	if out == nil || out.Name != "Notes" {
		t.Fatalf("output %+v", out)
	}
	if txt := app.Text("thread:" + th.Id); txt[len(txt)-1] != "The click was refused, so I stopped and left notes." {
		t.Fatalf("texts %q", txt)
	}
	// Only the screenshot ran on the screen, and the thread shows it as a computer step.
	var steps []string
	for _, ev := range app.Events("thread:" + th.Id) {
		if s := ev.GetCuStep(); s != nil {
			steps = append(steps, s.Action)
		}
	}
	if strings.Join(steps, ",") != "screenshot" {
		t.Fatalf("computer steps %v", steps)
	}
	// Four requests at 1,000 in and 100 out on Claude Opus 5.5 is $0.024 against the key's day.
	stack.Eventually(t, 10*time.Second, "spend recorded", func() bool {
		for _, u := range app.Do(&pb.Request_UsageList{UsageList: &pb.UsageList{}}).GetUsages().GetUsages() {
			if u.Login == "computer-use:api_key" && u.SpendTodayUsd > 0.0239 && u.SpendTodayUsd < 0.0241 {
				return true
			}
		}
		return false
	})
}
