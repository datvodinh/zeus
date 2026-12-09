package computeruse

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

// model is a Messages API that answers each request with the next scripted reply and keeps what it was sent.
type model struct {
	srv *httptest.Server

	mu      sync.Mutex
	bodies  []string
	keys    []string
	replies []string
	hang    chan struct{}
}

func msg(stop string, blocks ...string) string {
	return `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[` + strings.Join(blocks, ",") +
		`],"stop_reason":"` + stop + `","usage":{"input_tokens":1000000,"output_tokens":1000000}}`
}

func say(text string) string {
	b, _ := json.Marshal(text)
	return `{"type":"text","text":` + string(b) + `}`
}

func use(id, name, input string) string {
	return `{"type":"tool_use","id":"` + id + `","name":"` + name + `","input":` + input + `}`
}

func screenUse(id, member, input string) string {
	return `{"type":"tool_use","id":"` + id + `","name":"` + member + `","toolset_name":"computer","input":` + input + `}`
}

func newModel(t *testing.T, replies ...string) *model {
	t.Helper()
	m := &model{replies: replies, hang: make(chan struct{})}
	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		m.mu.Lock()
		m.bodies = append(m.bodies, string(b))
		m.keys = append(m.keys, r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization"))
		reply := "hang"
		if len(m.replies) > 0 {
			reply, m.replies = m.replies[0], m.replies[1:]
		}
		m.mu.Unlock()
		switch {
		case reply == "hang":
			select {
			case <-m.hang:
			case <-r.Context().Done():
			}
		case strings.HasPrefix(reply, "400 "):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, reply[4:])
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, reply)
		}
	}))
	t.Cleanup(func() {
		close(m.hang)
		m.srv.Close()
	})
	return m
}

func (m *model) sent() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.bodies...)
}

// begin starts a session against m whose screen is s.
func begin(t *testing.T, m *model, s *screen, change func(*harness.Spec)) harness.Process {
	t.Helper()
	spec := harness.Spec{
		Prompt: "open the settings", SystemPrompt: "You drive a computer.", HomeDir: t.TempDir(), Call: s.call,
		Env:   map[string]string{"ANTHROPIC_API_KEY": "sk-test-key", "ANTHROPIC_BASE_URL": m.srv.URL},
		Tools: []harness.ToolDef{{Name: "state_get", Description: "What is happening", Schema: map[string]any{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}}, "required": []string{"q"}}}},
	}
	if change != nil {
		change(&spec)
	}
	p, err := Adapter{}.Start(t.Context(), spec)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		p.Kill()
		for range p.Items() {
		}
	})
	return p
}

// turn reads items until a turn ends.
func turn(t *testing.T, p harness.Process) []harness.Item {
	t.Helper()
	var out []harness.Item
	deadline := time.After(60 * time.Second)
	for {
		select {
		case it, open := <-p.Items():
			if !open {
				t.Fatalf("the session ended after %d items with no turn end", len(out))
			}
			out = append(out, it)
			if it.Event.GetTurnEnd() != nil {
				return out
			}
		case <-deadline:
			t.Fatalf("no turn end after %d items", len(out))
		}
	}
}

func texts(items []harness.Item) []string {
	var out []string
	for _, it := range items {
		if m := it.Event.GetAgentMessage(); m != nil {
			out = append(out, m.GetText())
		}
	}
	return out
}

func TestATurnCarriesOutTheModelsToolCallsUntilItAnswers(t *testing.T) {
	t.Parallel()
	m := newModel(t,
		msg("tool_use", say("  Looking.  "), use("tu_1", "state_get", `{"q":"now"}`), screenUse("tu_2", "screenshot", `{}`), screenUse("tu_3", "left_click", `{"coordinate":[10,20]}`)),
		msg("end_turn", say("Done."), say("   ")),
	)
	s := &screen{reply: harness.ToolResult{Text: "the state", Image: []byte("jpeg-bytes"), Width: 1280, Height: 800}}
	p := begin(t, m, s, nil)
	items := turn(t, p)
	if !strings.HasPrefix(items[0].Session, "cus_") {
		t.Fatalf("the first item is %+v, want the new session's id", items[0])
	}
	if got := texts(items); len(got) != 2 || got[0] != "Looking." || got[1] != "Done." {
		t.Fatalf("messages = %q", got)
	}
	var calls []string
	for _, it := range items {
		if tc := it.Event.GetToolCall(); tc != nil {
			calls = append(calls, it.Event.GetId()+" "+tc.GetStatus()+" "+tc.GetTool().GetCategory()+" "+tc.GetTool().GetNative())
		}
	}
	want := []string{
		"t:tu_1 in_progress mcp state_get", "t:tu_1 completed mcp state_get",
		"t:tu_2 in_progress computer computer_screenshot", "t:tu_2 completed computer computer_screenshot",
		"t:tu_3 in_progress computer computer_left_click", "t:tu_3 completed computer computer_left_click",
	}
	if strings.Join(calls, "\n") != strings.Join(want, "\n") {
		t.Fatalf("tool events =\n%s\nwant\n%s", strings.Join(calls, "\n"), strings.Join(want, "\n"))
	}
	end := items[len(items)-1].Event
	if end.GetTurnEnd().GetReason() != "completed" || end.GetId() != "turn:1" || end.GetTurn() != "1" {
		t.Fatalf("turn end = %v", end)
	}
	if cost := end.GetTurnEnd().GetCostUsd(); cost != 48 {
		t.Errorf("cost = %v, want two requests of a million tokens each way at 4 and 20 dollars", cost)
	}
	if got := s.seen(); len(got) != 3 || got[0] != `state_get {"q":"now"}` || got[2] != `computer_click {"button":"left","x":10,"y":20}` {
		t.Fatalf("the daemon was called %q", got)
	}
	sent := m.sent()
	if len(sent) != 2 {
		t.Fatalf("%d requests to the model", len(sent))
	}
	var first struct {
		Model  string `json:"model"`
		System []struct {
			Text string `json:"text"`
		} `json:"system"`
		Tools []struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"tools"`
	}
	if err := json.Unmarshal([]byte(sent[0]), &first); err != nil {
		t.Fatal(err)
	}
	if first.Model != defaultModel || len(first.System) != 1 || first.System[0].Text != "You drive a computer." {
		t.Errorf("the first request: model %q, system %+v", first.Model, first.System)
	}
	if len(first.Tools) != 2 || first.Tools[0].Name != "state_get" || !strings.Contains(first.Tools[1].Type, "computer") {
		t.Errorf("tools offered = %+v", first.Tools)
	}
	for _, want := range []string{`"tool_use_id":"tu_1"`, `"text":"the state"`, `"media_type":"image/jpeg"`, `"data":"anBlZy1ieXRlcw=="`, `"tool_use_id":"tu_3"`, `"text":"OK"`} {
		if !strings.Contains(sent[1], want) {
			t.Errorf("the second request does not carry %s", want)
		}
	}
	m.mu.Lock()
	key := m.keys[0]
	m.mu.Unlock()
	if key != "POST /v1/messages Bearer sk-test-key" {
		t.Errorf("the model was called as %q", key)
	}
}

func TestAComputerActionThatFailsStopsTheRestOfItsBatch(t *testing.T) {
	t.Parallel()
	m := newModel(t,
		msg("tool_use", screenUse("tu_1", "left_click", `{"coordinate":[1,2]}`), screenUse("tu_2", "type", `{"text":"hello"}`), use("tu_3", "state_get", `{}`), screenUse("tu_4", "zoom", `{}`)),
		msg("end_turn", say("The click failed.")),
	)
	s := &screen{fail: map[string]error{"computer_click": errors.New("the person is driving")}}
	items := turn(t, begin(t, m, s, nil))
	var statuses []string
	for _, it := range items {
		if tc := it.Event.GetToolCall(); tc != nil && tc.GetStatus() != "in_progress" {
			statuses = append(statuses, it.Event.GetId()+":"+tc.GetStatus()+":"+tc.GetOutput())
		}
	}
	if strings.Join(statuses, " ") != "t:tu_1:failed:the person is driving t:tu_3:completed:" {
		t.Fatalf("finished tool calls = %q", statuses)
	}
	if got := s.seen(); len(got) != 2 {
		t.Fatalf("the daemon was called %q: nothing may be typed after the failed click", got)
	}
	second := m.sent()[1]
	if strings.Count(second, "Not executed: an earlier computer action in this turn failed.") != 2 || strings.Count(second, `"is_error":true`) != 3 {
		t.Errorf("the model was not told which actions did not run: %s", second)
	}
}

func TestATurnEndsInErrorWhenTheModelCannotAnswer(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, reply, want string }{
		{"the API refuses the request", `400 {"type":"error","error":{"type":"invalid_request_error","message":"bad tools"}}`, "The model could not be reached: "},
		{"the answer is cut short", `{"id":"msg_1","type":"message","content":[{"type":"te`, "The model could not be reached: "},
		{"the answer is not JSON", `<html>gateway</html>`, "The model could not be reached: "},
		{"the model declines", msg("refusal", say("I can't help with that.")), "The model declined this step."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			m := newModel(t, c.reply)
			s := &screen{}
			items := turn(t, begin(t, m, s, nil))
			got := texts(items)
			if len(got) == 0 || !strings.HasPrefix(got[len(got)-1], c.want) || len(got[len(got)-1]) > 400 {
				t.Fatalf("messages = %.300q", got)
			}
			if r := items[len(items)-1].Event.GetTurnEnd().GetReason(); r != "error" {
				t.Fatalf("the turn ended %q", r)
			}
			if len(s.seen()) != 0 {
				t.Fatal("the screen was touched")
			}
		})
	}
}

func TestInterruptStopsTheTurnAndTheSessionTakesTheNextMessage(t *testing.T) {
	t.Parallel()
	m := newModel(t, "hang", msg("end_turn", say("Second answer.")))
	p := begin(t, m, &screen{}, nil)
	for end := time.Now().Add(30 * time.Second); len(m.sent()) == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the model was never asked")
		}
	}
	if err := p.Interrupt(t.Context()); err != nil {
		t.Fatal(err)
	}
	if r := lastReason(turn(t, p)); r != "interrupted" {
		t.Fatalf("the interrupted turn ended %q", r)
	}
	if err := p.SetModel(t.Context(), "claude-sonnet-5"); err != nil {
		t.Fatal(err)
	}
	if err := p.Send(t.Context(), "try again"); err != nil {
		t.Fatal(err)
	}
	items := turn(t, p)
	end := items[len(items)-1].Event
	if end.GetTurnEnd().GetReason() != "completed" || end.GetId() != "turn:2" || texts(items)[0] != "Second answer." {
		t.Fatalf("the second turn = %v", end)
	}
	second := m.sent()[1]
	if !strings.Contains(second, `"model":"claude-sonnet-5"`) || !strings.Contains(second, "open the settings") || !strings.Contains(second, "try again") {
		t.Errorf("the second request = %s: want the new model and both messages", second)
	}
}

func lastReason(items []harness.Item) string {
	return items[len(items)-1].Event.GetTurnEnd().GetReason()
}

func TestASessionIsResumedFromThisComputersCopy(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	m := newModel(t, msg("end_turn", say("First.")), msg("end_turn", say("Second.")), msg("end_turn", say("Third.")), msg("end_turn", say("Fourth.")))
	withHome := func(resume string) func(*harness.Spec) {
		return func(s *harness.Spec) { s.HomeDir, s.Resume, s.SystemPrompt = home, resume, "" }
	}
	p := begin(t, m, &screen{}, withHome(""))
	session := turn(t, p)[0].Session
	p.Kill()
	if err := p.Wait(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(home, "sessions", session+".json")
	if st, err := os.Stat(file); err != nil || st.Mode().Perm()&0o077 != 0 {
		t.Fatalf("the session was not kept for its owner only: %v", err)
	}
	if strings.Contains(m.sent()[0], `"system"`) {
		t.Error("a session with no instructions sent an empty system prompt")
	}
	resumed := begin(t, m, &screen{}, withHome(session))
	if got := turn(t, resumed)[0].Session; got != session {
		t.Fatalf("the resumed session is %q, want %q", got, session)
	}
	if second := m.sent()[1]; !strings.Contains(second, "First.") || strings.Count(second, "open the settings") != 2 {
		t.Errorf("the resumed session's request does not carry what came before: %s", second)
	}
	for name, resume := range map[string]string{"an unknown session": "cus_never", "a session whose file is cut short": "cus_broken"} {
		if err := os.WriteFile(filepath.Join(home, "sessions", "cus_broken.json"), []byte(`[{"role":"user","content":[{"type":"te`), 0o600); err != nil {
			t.Fatal(err)
		}
		fresh := begin(t, m, &screen{}, withHome(resume))
		if got := turn(t, fresh)[0].Session; got == resume || !strings.HasPrefix(got, "cus_") {
			t.Errorf("%s resumed as %q, want a new session", name, got)
		}
	}
}

func TestSendRefusesWhenTooManyMessagesWait(t *testing.T) {
	t.Parallel()
	m := newModel(t)
	p := begin(t, m, &screen{}, nil)
	for end := time.Now().Add(30 * time.Second); len(m.sent()) == 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the model was never asked")
		}
	}
	var err error
	sent := 0
	for ; sent < 100 && err == nil; sent++ {
		err = p.Send(t.Context(), "another")
	}
	if err == nil || err.Error() != "too many messages waiting" || sent != 17 {
		t.Fatalf("after %d messages Send = %v, want the 17th refused", sent, err)
	}
}

func TestKillEndsTheSessionInTheMiddleOfATurn(t *testing.T) {
	t.Parallel()
	m := newModel(t)
	p := begin(t, m, &screen{}, nil)
	p.Kill()
	p.Kill()
	done := make(chan error, 1)
	go func() { done <- p.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Wait = %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Wait did not return after Kill")
	}
	for range p.Items() {
	}
}

func TestAModelThatIsNotClaudeRunsOnTheDefault(t *testing.T) {
	t.Parallel()
	for model, want := range map[string]string{"gpt-x": defaultModel, "": defaultModel, "claude-haiku-9": "claude-haiku-9"} {
		m := newModel(t, msg("end_turn", say("ok")))
		turn(t, begin(t, m, &screen{}, func(s *harness.Spec) { s.Model = model }))
		if !strings.Contains(m.sent()[0], `"model":"`+want+`"`) {
			t.Errorf("a run on %q asked the model %s", model, m.sent()[0][:80])
		}
	}
}
