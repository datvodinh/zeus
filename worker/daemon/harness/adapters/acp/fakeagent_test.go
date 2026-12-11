package acp

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The test binary stands in for the CLIs: with fakeVar set it is an ACP agent or a device sign-in, not the tests.
const (
	fakeVar  = "ACP_TEST_FAKE"
	optsVar  = "ACP_TEST_OPTS"
	logVar   = "ACP_TEST_LOG"
	envVar   = "ACP_TEST_ENV"
	loginVar = "ACP_TEST_LOGIN"
)

func TestMain(m *testing.M) {
	switch os.Getenv(fakeVar) {
	case "agent":
		fakeAgent()
		os.Exit(0)
	case "login":
		fakeLogin()
	}
	os.Exit(m.Run())
}

type fakeMsg struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type fake struct {
	opts    map[string]bool
	waiting json.RawMessage
}

func (f *fake) write(v any) {
	b, _ := json.Marshal(v)
	_, _ = os.Stdout.Write(append(b, '\n'))
}

func (f *fake) result(id json.RawMessage, v any) {
	f.write(map[string]any{"jsonrpc": "2.0", "id": id, "result": v})
}

func (f *fake) fail(id json.RawMessage, msg string) {
	f.write(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": -32000, "message": msg}})
}

func (f *fake) update(u map[string]any) {
	f.write(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{"sessionId": "s1", "update": u}})
}

func (f *fake) chunk(kind, text string) {
	f.update(map[string]any{"sessionUpdate": kind, "content": map[string]any{"type": "text", "text": text}})
}

func (f *fake) end(id json.RawMessage, stop string) { f.result(id, map[string]any{"stopReason": stop}) }

func dumpEnv() {
	if p := os.Getenv(envVar); p != "" {
		_ = os.WriteFile(p, []byte(strings.Join(os.Args[1:], " ")+"\n"+strings.Join(os.Environ(), "\n")+"\n"), 0o600)
	}
}

func fakeAgent() {
	f := &fake{opts: map[string]bool{}}
	for o := range strings.SplitSeq(os.Getenv(optsVar), ",") {
		f.opts[o] = true
	}
	dumpEnv()
	if f.opts["initcrash"] {
		_, _ = os.Stderr.WriteString("loading config\nfatal: config is broken\n")
		os.Exit(1)
	}
	var log *os.File
	if p := os.Getenv(logVar); p != "" {
		log, _ = os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		if log != nil {
			_, _ = log.Write(append(sc.Bytes(), '\n'))
		}
		var m fakeMsg
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		f.handle(m)
	}
}

func (f *fake) handle(m fakeMsg) {
	switch m.Method {
	case "initialize":
		if f.opts["initerror"] {
			f.fail(m.ID, "unsupported protocol version")
			return
		}
		f.result(m.ID, map[string]any{
			"agentCapabilities": map[string]any{"loadSession": !f.opts["noload"], "mcpCapabilities": map[string]any{"http": f.opts["http"]}},
			"agentInfo":         map[string]any{"name": "fake", "version": "9.8.7"},
		})
	case "authenticate":
		if f.opts["authfail"] {
			f.fail(m.ID, "the key was refused")
			return
		}
		f.result(m.ID, map[string]any{})
	case "session/load":
		f.chunk("agent_message_chunk", "replayed history")
		if f.opts["loadfail"] {
			f.fail(m.ID, "no such session")
			return
		}
		f.result(m.ID, nil)
	case "session/new":
		f.newSession(m.ID)
	case "session/set_config_option":
		if f.opts["noconfig"] {
			f.fail(m.ID, "method not found")
			return
		}
		f.result(m.ID, map[string]any{})
	case "session/set_model":
		if f.opts["nosetmodel"] {
			f.fail(m.ID, "method not found")
			return
		}
		f.result(m.ID, map[string]any{})
	case "session/prompt":
		f.prompt(m)
	case "session/cancel":
		if f.waiting != nil {
			f.end(f.waiting, "cancelled")
			f.waiting = nil
		}
	case "":
		// The answer to a request this agent made: say what came back, then end the turn that waited on it.
		text := string(m.Result)
		if m.Error != nil {
			text = "refused: " + m.Error.Message
		}
		f.chunk("agent_message_chunk", text)
		f.end(f.waiting, "end_turn")
		f.waiting = nil
	}
}

func (f *fake) newSession(id json.RawMessage) {
	switch {
	case f.opts["newfail"]:
		f.fail(id, "not signed in")
	case f.opts["nomodels"]:
		f.result(id, map[string]any{"sessionId": "s1"})
	default:
		model := func(id, name string) map[string]any {
			return map[string]any{"modelId": id, "name": name, "description": "about " + id}
		}
		f.result(id, map[string]any{"sessionId": "s1", "models": map[string]any{
			"currentModelId": "openai/gpt-x/high",
			"availableModels": []any{
				model("openai/gpt-x", "OpenAI/GPT X"), model("openai/gpt-x/low", ""), model("openai/gpt-x/high", ""),
				model("", "nameless"), model("solo", ""), model("orphan/high", ""), model("anthropic/opus", "Opus"),
			},
		}})
	}
}

func (f *fake) prompt(m fakeMsg) {
	var p struct {
		Prompt []struct {
			Text string `json:"text"`
		} `json:"prompt"`
	}
	_ = json.Unmarshal(m.Params, &p)
	text := ""
	if len(p.Prompt) > 0 {
		text = p.Prompt[len(p.Prompt)-1].Text
	}
	if i := strings.LastIndex(text, "\n"); i >= 0 {
		text = text[i+1:]
	}
	switch text {
	case "say":
		f.chunk("agent_thought_chunk", "thinking")
		f.chunk("agent_message_chunk", "Hello")
		f.chunk("agent_message_chunk", " world")
		f.update(map[string]any{"sessionUpdate": "plan", "entries": []any{
			map[string]any{"content": "look", "status": "completed"}, map[string]any{"content": "fix", "status": "in_progress"},
			map[string]any{"content": "test", "status": "pending"},
		}})
		f.update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": "c1", "title": "List files", "kind": "execute", "status": "pending", "rawInput": map[string]any{"command": "ls"}})
		f.update(map[string]any{"sessionUpdate": "tool_call_update", "toolCallId": "c1", "status": "completed", "content": []any{
			map[string]any{"type": "content", "content": map[string]any{"type": "text", "text": "a.txt"}},
		}})
		f.chunk("agent_message_chunk", "Done")
		f.end(m.ID, "end_turn")
	case "permission", "permission-none":
		f.waiting = m.ID
		opts := []any{map[string]any{"optionId": "no", "kind": "reject_once"}, map[string]any{"optionId": "yes", "kind": "allow_once"}}
		if text == "permission-none" {
			opts = []any{}
		}
		f.update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": "p1", "title": "Remove files", "kind": "execute", "rawInput": map[string]any{"command": "rm -rf build", "description": "clean up"}})
		f.write(map[string]any{"jsonrpc": "2.0", "id": "perm-1", "method": "session/request_permission", "params": map[string]any{
			"sessionId": "s1", "toolCall": map[string]any{"toolCallId": "p1"}, "options": opts,
		}})
	case "permission-computer":
		f.waiting = m.ID
		f.update(map[string]any{"sessionUpdate": "tool_call", "toolCallId": "p2", "title": "agent_computer_click", "kind": "other", "rawInput": map[string]any{"x": 1, "y": 2, "intent": "send"}})
		f.write(map[string]any{"jsonrpc": "2.0", "id": "perm-2", "method": "session/request_permission", "params": map[string]any{
			"sessionId": "s1", "toolCall": map[string]any{"toolCallId": "p2"},
			"options": []any{map[string]any{"optionId": "no", "kind": "reject_once"}, map[string]any{"optionId": "yes", "kind": "allow_once"}},
		}})
	case "fsread":
		f.waiting = m.ID
		f.write(map[string]any{"jsonrpc": "2.0", "id": 77, "method": "fs/read_text_file", "params": map[string]any{"path": "/etc/passwd"}})
	case "limit":
		f.fail(m.ID, "Rate limit exceeded, retry after 120")
	case "fail":
		f.fail(m.ID, "the model is on fire")
	case "refusal":
		f.end(m.ID, "refusal")
	case "hang":
		f.waiting = m.ID
	case "crash":
		_, _ = os.Stderr.WriteString("warming up\npanic: out of memory\n")
		os.Exit(3)
	case "exit":
		f.end(m.ID, "end_turn")
		os.Exit(0)
	case "garbage":
		for _, line := range []string{
			"plain text the CLI printed", `{"jsonrpc":"2.0","method":"session/update","params":`, `{"jsonrpc":"2.0","method":"session/update","params":"text"}`,
			`{"jsonrpc":"2.0","method":"session/update","params":{"update":[1,2]}}`, `{"jsonrpc":"2.0","method":"session/update","params":{"update":{"sessionUpdate":"tool_call"}}}`,
			`{"jsonrpc":"2.0","method":"session/update","params":{"update":{"sessionUpdate":"agent_message_chunk","content":{"type":"image","data":"AAAA"}}}}`,
			`{"jsonrpc":"2.0","method":"session/update","params":{"update":{"sessionUpdate":"agent_message_chunk","content":42}}}`,
			`{"jsonrpc":"2.0","method":"session/update","params":{"update":{"sessionUpdate":"plan","entries":"none"}}}`,
			`{"jsonrpc":"2.0","method":"session/update","params":{"update":{"sessionUpdate":"tool_call","toolCallId":7}}}`,
			`{"jsonrpc":"2.0","method":"other/note","params":{}}`, `{"jsonrpc":"2.0","id":4242,"result":{}}`,
			`{"jsonrpc":"2.0","method":"session/update","params":{"update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"` + strings.Repeat("z", 2<<20) + `"}}}}`,
		} {
			_, _ = os.Stdout.WriteString(line + "\n")
		}
		f.chunk("agent_message_chunk", "still here")
		f.end(m.ID, "end_turn")
	default:
		f.chunk("agent_message_chunk", "echo: "+text)
		f.end(m.ID, "end_turn")
	}
}

// fakeLogin is a CLI's device sign-in: it prints the address and code, then signs in or fails as told.
func fakeLogin() {
	dumpEnv()
	mode := os.Getenv(loginVar)
	say := func(s string) { _, _ = os.Stdout.WriteString(s) }
	signIn := func() {
		if home := os.Getenv("GROK_HOME"); home != "" {
			_ = os.WriteFile(filepath.Join(home, "auth.json"), []byte(`{"default":{"key":"k","refresh_token":"r"}}`), 0o600)
			return
		}
		dir := filepath.Join(os.Getenv("XDG_DATA_HOME"), "opencode")
		_ = os.MkdirAll(dir, 0o700)
		_ = os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"openai":{"type":"oauth"}}`), 0o600)
	}
	code := func() {
		say("\x1b[1mSign in\x1b[0m\nGo to: \x1b[4mhttps://auth.example/device\x1b[0m\n")
		say("open this URL in your browser: https://x.example/device\n")
		say("Enter code: \x1b[32mABCD-1234\x1b[0m\nConfirm this code in your browser: WXYZ-9876\n")
	}
	switch mode {
	case "ok":
		code()
		signIn()
		os.Exit(0)
	case "nocode":
		say("checking\nnetwork is unreachable\n")
		os.Exit(1)
	case "notsigned":
		code()
		say("the browser was closed\n")
		os.Exit(0)
	case "failafter":
		code()
		say("the code was denied\n")
		os.Exit(2)
	case "wait":
		code()
		time.Sleep(5 * time.Minute)
	case "silent":
		time.Sleep(5 * time.Minute)
	}
	os.Exit(0)
}
