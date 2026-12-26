package claudecode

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

// The test binary is also the fake `claude`: started with fakeMode set, it speaks stream-json instead of running tests.
const (
	fakeMode   = "FAKE_CLAUDE_MODE"
	fakeRecord = "FAKE_CLAUDE_RECORD"
	fakeReply  = "FAKE_CLAUDE_REPLY"
)

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeMode); mode != "" {
		os.Exit(fakeClaude(mode))
	}
	os.Exit(m.Run())
}

// started is what the fake saw when it was launched.
type started struct {
	Args     []string `json:"args"`
	Cwd      string   `json:"cwd"`
	Home     string   `json:"home"`
	Extra    string   `json:"extra"`
	MCP      string   `json:"mcp"`
	Settings string   `json:"settings"`
}

func argAfter(args []string, flag string) string {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func fakeClaude(mode string) int {
	out := bufio.NewWriter(os.Stdout)
	say := func(v any) {
		b, _ := json.Marshal(v)
		_, _ = out.Write(append(b, '\n'))
		_ = out.Flush()
	}
	if dir := os.Getenv(fakeRecord); dir != "" {
		cwd, _ := os.Getwd()
		st := started{Args: os.Args[1:], Cwd: cwd, Home: os.Getenv("CLAUDE_CONFIG_DIR"), Extra: os.Getenv("FAKE_EXTRA")}
		if f := argAfter(os.Args, "--mcp-config"); f != "" {
			b, _ := os.ReadFile(f)
			st.MCP = string(b)
		}
		if f := argAfter(os.Args, "--settings"); f != "" {
			b, _ := os.ReadFile(f)
			st.Settings = string(b)
		}
		b, _ := json.Marshal(st)
		_ = os.WriteFile(filepath.Join(dir, "started.json"), b, 0o600)
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	turn := 0
	for sc.Scan() {
		// A crash comes after the first line is read, so the caller's first write never meets a closed pipe.
		switch mode {
		case "crash":
			for i := 1; i <= 8; i++ {
				fmt.Fprintf(os.Stderr, "line %d\n", i)
			}
			return 3
		case "silent-crash":
			return 3
		}
		var in struct {
			Type      string `json:"type"`
			UUID      string `json:"uuid"`
			RequestID string `json:"request_id"`
			Request   struct {
				Subtype string `json:"subtype"`
				Model   string `json:"model"`
			} `json:"request"`
			Message struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &in) != nil {
			continue
		}
		switch {
		case mode == "hang":
		case in.Type == "control_request" && mode == "models":
			if in.Request.Subtype != "initialize" || in.RequestID != "models" {
				continue
			}
			_, _ = out.WriteString(os.Getenv(fakeReply) + "\n")
			_ = out.Flush()
		case in.Type == "control_request":
			say(map[string]any{"type": "control_response", "response": map[string]any{"request_id": in.RequestID, "subtype": "success"}})
			say(map[string]any{"type": "fake_saw", "subtype": in.Request.Subtype, "model": in.Request.Model})
		case in.Type == "user" && len(in.Message.Content) == 1:
			text := in.Message.Content[0].Text
			if text == "quit" {
				return 0
			}
			if mode == "big" {
				text = strings.Repeat("y", 2<<20)
			}
			turn++
			id := fmt.Sprintf("msg%d", turn)
			lifecycle := func(state string) {
				if in.UUID != "" {
					say(map[string]any{"type": "command_lifecycle", "command_uuid": in.UUID, "state": state})
				}
			}
			lifecycle("queued")
			lifecycle("started")
			say(map[string]any{"type": "system", "subtype": "init", "session_id": "fake-session"})
			_, _ = out.WriteString("this line is not JSON\n")
			say(map[string]any{"type": "assistant", "message": map[string]any{"id": id, "content": []any{map[string]any{"type": "text", "text": "echo: " + text}}}})
			say(map[string]any{"type": "result", "duration_ms": 5, "usage": map[string]any{"input_tokens": 3, "output_tokens": 4}})
			lifecycle("completed")
		}
	}
	return 0
}

// fakeSpec starts the test binary as the CLI in the given mode; what it saw at launch lands in the returned folder.
func fakeSpec(t *testing.T, mode string) (harness.Spec, string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	return harness.Spec{Binary: exe, Cwd: dir, Env: map[string]string{fakeMode: mode, fakeRecord: dir}}, dir
}

// begin starts a session and says hello to it.
func begin(t *testing.T, s harness.Spec) harness.Process {
	t.Helper()
	p, err := Adapter{}.Start(context.Background(), s)
	if err == nil {
		err = p.Send(context.Background(), "hello")
	}
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func readStarted(t *testing.T, dir string) started {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "started.json"))
	if err != nil {
		t.Fatal(err)
	}
	var st started
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatal(err)
	}
	return st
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
