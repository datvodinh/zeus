package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/app/worker/daemon/harness"
)

// The test binary is also the fake `codex app-server`: started with fakeMode set, it speaks the app-server protocol
// instead of running tests.
const (
	fakeMode   = "FAKE_CODEX_MODE"
	fakeRecord = "FAKE_CODEX_RECORD"
)

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeMode); mode != "" {
		os.Exit((&fakeServer{mode: mode, out: bufio.NewWriter(os.Stdout)}).serve())
	}
	os.Exit(m.Run())
}

// received is one message the fake got, as it is appended to calls.log.
type received struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type fakeServer struct {
	mode  string
	out   *bufio.Writer
	turns int
	// waiting is the turn whose approval request is still unanswered.
	waiting string
}

func (f *fakeServer) say(v any) {
	b, _ := json.Marshal(v)
	_, _ = f.out.Write(append(b, '\n'))
	_ = f.out.Flush()
}

func (f *fakeServer) reply(id json.RawMessage, result any) {
	f.say(map[string]any{"id": id, "result": result})
}

func (f *fakeServer) refuse(id json.RawMessage, msg string) {
	f.say(map[string]any{"id": id, "error": map[string]any{"code": -32000, "message": msg}})
}

func (f *fakeServer) note(method string, params any) {
	f.say(map[string]any{"method": method, "params": params})
}

func (f *fakeServer) message(id, text string) {
	f.note("item/completed", map[string]any{"item": map[string]any{"type": "agentMessage", "id": id, "text": text}})
}

func (f *fakeServer) serve() int {
	dir := os.Getenv(fakeRecord)
	if dir != "" {
		_, hasKey := os.LookupEnv(KeyEnv)
		b, _ := json.Marshal(map[string]any{"args": os.Args[1:], "home": os.Getenv("CODEX_HOME"), "extra": os.Getenv("FAKE_EXTRA"), "has_key": hasKey})
		_ = os.WriteFile(filepath.Join(dir, "started.json"), b, 0o600)
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		var m received
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		if dir != "" {
			if log, err := os.OpenFile(filepath.Join(dir, "calls.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
				_, _ = log.Write(append(sc.Bytes(), '\n'))
				_ = log.Close()
			}
		}
		if code, exit := f.handle(m); exit {
			return code
		}
	}
	return 0
}

func (f *fakeServer) handle(m received) (code int, exit bool) {
	switch m.Method {
	case "":
		f.answered(m)
	case "initialize":
		if f.mode == "no-init" {
			fmt.Fprintln(os.Stderr, "codex: the config is broken")
			return 2, true
		}
		f.reply(m.ID, map[string]any{"userAgent": "daemon/0.99.1 (Test OS 1.0) fake"})
	case "account/read":
		switch f.mode {
		case "signed-out":
			f.reply(m.ID, map[string]any{"account": nil, "requiresOpenaiAuth": true})
		case "no-auth-needed":
			f.reply(m.ID, map[string]any{"account": nil, "requiresOpenaiAuth": false})
		case "account-error":
			f.refuse(m.ID, "the account could not be read")
		default:
			f.reply(m.ID, map[string]any{"account": map[string]any{"type": "chatgpt"}, "requiresOpenaiAuth": true})
		}
	case "account/login/start":
		return f.login(m)
	case "account/login/cancel":
		f.reply(m.ID, map[string]any{})
	case "thread/resume":
		var p struct {
			ThreadID string `json:"threadId"`
		}
		_ = json.Unmarshal(m.Params, &p)
		if p.ThreadID != "known" {
			f.refuse(m.ID, "no such thread")
			return 0, false
		}
		f.reply(m.ID, map[string]any{"thread": map[string]any{"id": "known"}})
	case "thread/start":
		if f.mode == "no-thread" {
			f.refuse(m.ID, "threads are off")
			return 0, false
		}
		f.reply(m.ID, map[string]any{"thread": map[string]any{"id": "thread-new"}})
	case "turn/start":
		return f.turn(m)
	case "turn/interrupt":
		f.reply(m.ID, map[string]any{})
		f.note("turn/completed", map[string]any{"turn": map[string]any{"status": "interrupted"}})
	case "model/list":
		f.models(m)
	case "initialized":
	default:
		f.refuse(m.ID, "unknown method "+m.Method)
	}
	return 0, false
}

func (f *fakeServer) login(m received) (code int, exit bool) {
	var p struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal(m.Params, &p)
	if p.Type == "apiKey" {
		if f.mode == "bad-key" {
			f.refuse(m.ID, "that key is not valid")
			return 0, false
		}
		if home := os.Getenv("CODEX_HOME"); home != "" {
			_ = os.WriteFile(filepath.Join(home, "auth.json"), []byte(`{"key":"stored"}`), 0o600)
		}
		f.reply(m.ID, map[string]any{})
		return 0, false
	}
	if f.mode == "login-refused" {
		f.refuse(m.ID, "device sign-in is off")
		return 0, false
	}
	f.reply(m.ID, map[string]any{"loginId": "L1", "verificationUrl": "https://auth.example/device", "userCode": "ABCD-1234"})
	switch f.mode {
	case "login-ok":
		f.note("account/somethingElse", map[string]any{})
		f.note("account/login/completed", map[string]any{"loginId": "another", "success": false, "error": "a stale sign-in"})
		f.note("account/login/completed", map[string]any{"loginId": "L1", "success": true, "error": nil})
	case "login-denied":
		f.note("account/login/completed", map[string]any{"loginId": "L1", "success": false, "error": "the person said no"})
	case "login-failed-quietly":
		f.note("account/login/completed", map[string]any{"loginId": nil, "success": false, "error": nil})
	case "login-exit":
		fmt.Fprintln(os.Stderr, "codex: lost the network")
		return 1, true
	}
	return 0, false
}

func (f *fakeServer) turn(m received) (code int, exit bool) {
	var p struct {
		Input []struct {
			Text string `json:"text"`
		} `json:"input"`
	}
	_ = json.Unmarshal(m.Params, &p)
	text := ""
	if len(p.Input) > 0 {
		text = p.Input[0].Text
	}
	if text == "refuse this turn" {
		f.refuse(m.ID, "the turn could not start")
		return 0, false
	}
	if text == "quit" {
		return 0, true
	}
	f.turns++
	id := fmt.Sprintf("turn-%d", f.turns)
	f.reply(m.ID, map[string]any{"turn": map[string]any{"id": id}})
	f.note("turn/started", map[string]any{"turn": map[string]any{"id": id}})
	switch text {
	case "hold":
		return 0, false
	case "run a command":
		f.waiting = id
		f.say(map[string]any{"id": "srv-1", "method": "item/commandExecution/requestApproval", "params": map[string]any{
			"itemId": "c1", "command": "rm -rf build", "cwd": "/work", "reason": "to clean up",
		}})
		return 0, false
	case "run the started command":
		f.waiting = id
		f.note("item/started", map[string]any{"item": map[string]any{"type": "commandExecution", "id": "c2", "command": "make dist"}})
		f.say(map[string]any{"id": 77, "method": "item/commandExecution/requestApproval", "params": map[string]any{"itemId": "c2"}})
		return 0, false
	case "change files":
		f.waiting = id
		f.note("item/started", map[string]any{"item": map[string]any{"type": "fileChange", "id": "f1", "changes": []any{
			map[string]any{"path": "a.go", "diff": "+a"}, map[string]any{"path": "b.go", "diff": "+b"},
		}}})
		f.say(map[string]any{"id": "srv-2", "method": "item/fileChange/requestApproval", "params": map[string]any{"itemId": "f1", "reason": "the fix"}})
		return 0, false
	case "ask something else":
		f.waiting = id
		f.say(map[string]any{"id": "srv-3", "method": "item/tool/requestUserInput", "params": map[string]any{}})
		return 0, false
	case "call our tool", "call another server's tool", "fill a form":
		f.waiting = id
		f.say(map[string]any{"id": "srv-4", "method": "mcpServer/elicitation/request", "params": elicitation(text)})
		return 0, false
	case "big":
		text = strings.Repeat("y", 2<<20)
	}
	f.note("item/agentMessage/delta", map[string]any{"itemId": "m" + id, "delta": "echo: "})
	f.note("item/agentMessage/delta", map[string]any{"itemId": "m" + id, "delta": text})
	_, _ = f.out.WriteString("this line is not JSON\n")
	f.message("m"+id, "echo: "+text)
	f.note("thread/tokenUsage/updated", map[string]any{"tokenUsage": map[string]any{"last": map[string]any{"inputTokens": 11, "outputTokens": 5}}})
	f.note("turn/completed", map[string]any{"turn": map[string]any{"status": "completed"}})
	return 0, false
}

// elicitation is what Codex 0.166 sends before an MCP tool runs (copied from a real turn), from another server, or
// as a form a server wants filled.
func elicitation(prompt string) map[string]any {
	p := map[string]any{
		"threadId": "t1", "turnId": "turn-1", "serverName": "agent", "mode": "form",
		"message":         `Allow the agent MCP server to run tool "post_progress"?`,
		"requestedSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		"_meta": map[string]any{
			"codex_approval_kind": "mcp_tool_call", "persist": []any{"session", "always"},
			"tool_description": "Post progress.", "tool_params": map[string]any{"text": "hello"},
		},
	}
	switch prompt {
	case "call another server's tool":
		p["serverName"] = "other"
	case "fill a form":
		p["message"], p["_meta"] = "Which city?", nil
		p["requestedSchema"] = map[string]any{"type": "object", "properties": map[string]any{"city": map[string]any{"type": "string"}}}
	}
	return p
}

// answered finishes the turn that waited on an approval, saying what the client decided.
func (f *fakeServer) answered(m received) {
	if f.waiting == "" {
		return
	}
	var r struct {
		Decision string `json:"decision"`
		Action   string `json:"action"`
	}
	_ = json.Unmarshal(m.Result, &r)
	said := "decision: " + r.Decision
	if r.Action != "" {
		said = "action: " + r.Action
	}
	if m.Error != nil {
		said = "refused: " + m.Error.Message
	}
	f.message("d"+f.waiting, said)
	f.waiting = ""
	f.note("turn/completed", map[string]any{"turn": map[string]any{"status": "completed"}})
}

func (f *fakeServer) models(m received) {
	var p struct {
		Cursor string `json:"cursor"`
	}
	_ = json.Unmarshal(m.Params, &p)
	switch {
	case f.mode == "models-error":
		f.refuse(m.ID, "the list is not available")
	case f.mode == "models-endless":
		f.reply(m.ID, map[string]any{"data": []any{map[string]any{"id": "page-" + p.Cursor}}, "nextCursor": p.Cursor + "x"})
	case p.Cursor == "":
		f.reply(m.ID, map[string]any{"nextCursor": "p2", "data": []any{
			map[string]any{
				"id": "gpt-main", "displayName": "GPT Main", "description": "The usual one", "isDefault": true, "defaultReasoningEffort": "medium",
				"supportedReasoningEfforts": []any{map[string]any{"reasoningEffort": "low"}, map[string]any{"reasoningEffort": ""}, map[string]any{"reasoningEffort": "high"}},
			},
			map[string]any{"displayName": "No id at all"},
		}})
	default:
		f.reply(m.ID, map[string]any{"nextCursor": nil, "data": []any{map[string]any{"model": "gpt-hidden", "hidden": true}}})
	}
}

// fakeSpec starts the test binary as the CLI in the given mode; what it saw lands in the returned folder.
func fakeSpec(t *testing.T, mode string) (harness.Spec, string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	return harness.Spec{Binary: exe, Cwd: dir, Env: map[string]string{fakeMode: mode, fakeRecord: dir}}, dir
}

// begin starts a session and says text to it.
func begin(t *testing.T, s harness.Spec, text string) harness.Process {
	t.Helper()
	p, err := Adapter{}.Start(context.Background(), s)
	if err == nil {
		err = p.Send(context.Background(), text)
	}
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// fakeEnv makes the fake's mode part of this test's environment, for the calls that take no Spec.
func fakeEnv(t *testing.T, mode string) (exe, dir string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	t.Setenv(fakeMode, mode)
	t.Setenv(fakeRecord, dir)
	return exe, dir
}

// calls returns the messages the fake has received so far.
func calls(t *testing.T, dir string) []received {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "calls.log"))
	if err != nil {
		t.Fatal(err)
	}
	var out []received
	for l := range strings.SplitSeq(strings.TrimSpace(string(b)), "\n") {
		var m received
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("calls.log line %q: %v", l, err)
		}
		out = append(out, m)
	}
	return out
}

func call(t *testing.T, dir, method string) (received, bool) {
	t.Helper()
	for _, m := range calls(t, dir) {
		if m.Method == method {
			return m, true
		}
	}
	return received{}, false
}

// next returns the process's next item, or fails when none comes in time or the stream has closed.
func next(t *testing.T, p harness.Process) harness.Item {
	t.Helper()
	select {
	case it, ok := <-p.Items():
		if !ok {
			t.Fatal("the items closed early")
		}
		return it
	case <-time.After(20 * time.Second):
		t.Fatal("no item within 20s")
	}
	return harness.Item{}
}

// turnText reads items up to the turn's end and returns the agent's text and the reason the turn ended with.
func turnText(t *testing.T, p harness.Process) (text, reason string) {
	t.Helper()
	var sb strings.Builder
	for {
		ev := next(t, p).Event
		if am := ev.GetAgentMessage(); am != nil {
			sb.WriteString(am.GetText())
		}
		if te := ev.GetTurnEnd(); te != nil {
			return sb.String(), te.GetReason()
		}
	}
}

// waitExit drains the items and returns what Wait reports.
func waitExit(t *testing.T, p harness.Process) error {
	t.Helper()
	deadline := time.After(20 * time.Second)
	for {
		select {
		case _, ok := <-p.Items():
			if !ok {
				return p.Wait()
			}
		case <-deadline:
			p.Kill()
			t.Fatal("the process did not exit within 20s")
		}
	}
}
