package doors

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/shared/common/mcpstdio"
	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/harness"
)

// behind answers from what a test gives it, and keeps what it was asked.
type behind struct {
	allow      func(*pb.Approval) (bool, string)
	credential func(*pb.GitCredentialGet) (*pb.GitCredential, error)

	mu    sync.Mutex
	asked []*pb.Approval
}

func (b *behind) Allow(_ context.Context, ap *pb.Approval) (bool, string) {
	b.mu.Lock()
	b.asked = append(b.asked, ap)
	b.mu.Unlock()
	return b.allow(ap)
}

func (b *behind) Credential(_ context.Context, g *pb.GitCredentialGet) (*pb.GitCredential, error) {
	return b.credential(g)
}

func (*behind) Tool(_ context.Context, name string, args json.RawMessage) toolsock.Response {
	return toolsock.Response{Text: name + " " + string(args)}
}

func open(t *testing.T, c Config) *Doors {
	t.Helper()
	c.ID, c.Cwd, c.Self, c.Push = ids.New("t"), t.TempDir(), "/opt/daemon/daemon", http.NotFoundHandler()
	d, err := Open(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	return d
}

func (d *Doors) call(t *testing.T, req toolsock.Request) toolsock.Response {
	t.Helper()
	res, err := toolsock.Call(t.Context(), d.Env()["DAEMON_SOCK"], req, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func decision(t *testing.T, res toolsock.Response) (what, reason, command string) {
	t.Helper()
	var out struct {
		H struct {
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
			Input    struct {
				Command string `json:"command"`
			} `json:"updatedInput"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(res.Hook, &out); err != nil {
		t.Fatalf("hook answer %q: %v", res.Hook, err)
	}
	return out.H.Decision, out.H.Reason, out.H.Input.Command
}

func TestAStepIsDecidedBehindTheDoorsExceptForOurOwnTools(t *testing.T) {
	t.Parallel()
	b := &behind{allow: func(ap *pb.Approval) (bool, string) {
		if ap.Action == "push" {
			return false, "not on Fridays"
		}
		return true, ""
	}}
	d := open(t, Config{Harness: "claude-code", Behind: b})
	for _, c := range []struct{ name, body, decision, reason string }{
		{"one of our own tools", `{"tool_name":"mcp__agent__post_progress"}`, "allow", ""},
		{"a command that may run", `{"tool_name":"Bash","tool_input":{"command":"ls"}}`, "allow", ""},
		{"a push that may not", `{"tool_name":"Bash","tool_input":{"command":"git push"}}`, "deny", "not on Fridays"},
		{"input that is not JSON", `{"tool_name":5}`, "deny", "unreadable hook input"},
		{"no input", ``, "deny", "unreadable hook input"},
	} {
		if dec, why, command := decision(t, d.call(t, toolsock.Request{Op: "hook", Hook: json.RawMessage(c.body)})); dec != c.decision || why != c.reason || command != "" {
			t.Errorf("%s: %s %q %q, want %s %q", c.name, dec, why, command, c.decision, c.reason)
		}
	}
	if len(b.asked) != 2 || b.asked[0].Harness != "claude-code" {
		t.Errorf("asked %v, want the command and the push only", b.asked)
	}
}

func TestAHarnessThatAsksItselfIsAskedForWithWhatItLeavesOut(t *testing.T) {
	t.Parallel()
	b := &behind{allow: func(*pb.Approval) (bool, string) { return true, "fine" }}
	d := open(t, Config{Harness: "codex", Behind: b})
	if ok, why := d.Ask(t.Context(), &pb.Approval{Action: "shell", Detail: "git push origin HEAD"}); !ok || why != "fine" {
		t.Errorf("Ask = %v %q", ok, why)
	}
	_, _ = d.Ask(t.Context(), &pb.Approval{Action: "shell", Detail: "ls", Cwd: "/elsewhere"})
	if a := b.asked[0]; a.Action != "push" || a.Harness != "codex" || a.Cwd != d.c.Cwd {
		t.Errorf("asked %v, want a push from the program's folder", a)
	}
	if a := b.asked[1]; a.Action != "shell" || a.Cwd != "/elsewhere" {
		t.Errorf("asked %v, want it as it is", a)
	}
}

func TestWhatElseIsAskedOnTheSocket(t *testing.T) {
	t.Parallel()
	d := open(t, Config{Behind: &behind{credential: func(g *pb.GitCredentialGet) (*pb.GitCredential, error) {
		if g.Host == "down.example" {
			return nil, errors.New("no token")
		}
		return &pb.GitCredential{Username: "x-access-token", Password: "tok-" + g.Host}, nil
	}}})
	if res := d.call(t, toolsock.Request{Op: "tool", Tool: "post_progress", Args: json.RawMessage(`{"a":1}`)}); res.Text != `post_progress {"a":1}` {
		t.Errorf("a tool answered %+v", res)
	}
	res := d.call(t, toolsock.Request{Op: "git_credential", Args: json.RawMessage(`{"host":"github.com"}`)})
	var cred pb.GitCredential
	if err := json.Unmarshal([]byte(res.Text), &cred); err != nil || cred.Password != "tok-github.com" {
		t.Errorf("a credential answered %+v", res)
	}
	if res := d.call(t, toolsock.Request{Op: "git_credential", Args: json.RawMessage(`{"host":"down.example"}`)}); res.Error != "no token" || res.Text != "" {
		t.Errorf("a refused credential answered %+v", res)
	}
	for _, op := range []string{"", "exec", "HOOK"} {
		if res := d.call(t, toolsock.Request{Op: op}); res.Error != "unknown op" {
			t.Errorf("op %q answered %+v", op, res)
		}
	}
}

func TestAHostIsAskedFor(t *testing.T) {
	t.Parallel()
	b := &behind{allow: func(ap *pb.Approval) (bool, string) { return ap.Detail == "api.example.com", "blocked in Settings" }}
	d := open(t, Config{Behind: b})
	if ok, _ := d.host(t.Context(), "api.example.com"); !ok {
		t.Error("an allowed host was refused")
	}
	if ok, why := d.host(t.Context(), "evil.example"); ok || why != "blocked in Settings" {
		t.Errorf("a blocked host: %v %q", ok, why)
	}
	if ap := b.asked[0]; ap.Action != "network" || ap.Why != "Connect to api.example.com" {
		t.Errorf("asked %v", ap)
	}
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	if ok, why := d.host(gone, "slow.example"); ok || why != "no answer in the Inbox yet; allow slow.example there and try again" {
		t.Errorf("a host with no answer: %v %q", ok, why)
	}
}

// A coordinator's program has its tools, over HTTP with a token of its own or on a socket, and no other door is open.
func TestAProgramThatHasOnlyItsTools(t *testing.T) {
	t.Parallel()
	tools := []mcpstdio.Tool{{Name: "fleet", Description: "The computers", Schema: mcpstdio.Obj(map[string]any{})}}
	d := open(t, Config{Behind: &behind{}, Only: &Server{Name: "coordinator", Tools: tools, Helper: "coordinator-mcp"}})
	if env := d.Env(); len(env) != 0 {
		t.Errorf("its environment is %q", env)
	}
	var s harness.Spec
	d.Give(&s, false)
	sock := d.socket.Path()
	if s.HookCommand != nil || s.Ask != nil || s.Sandbox != nil || s.MCP.Command != "/opt/daemon/daemon" || !slices.Equal(s.MCP.Args, []string{"coordinator-mcp", "-sock", sock}) {
		t.Errorf("it is started with %+v and %+v", s, s.MCP)
	}
	for op, want := range map[string]toolsock.Response{"tool": {Text: "fleet {}"}, "hook": {Error: "unknown op"}, "git_credential": {Error: "unknown op"}} {
		got, err := toolsock.Call(t.Context(), sock, toolsock.Request{Op: op, Tool: "fleet", Args: json.RawMessage(`{}`)}, 10*time.Second)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s answers %+v (%v), not %+v", op, got, err, want)
		}
	}
	ask := func(header string) int {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, s.MCP.URL, strings.NewReader("{}"))
		req.Header.Set("Authorization", header)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0
		}
		defer func() { _ = res.Body.Close() }()
		return res.StatusCode
	}
	if none, own := ask("Bearer other"), ask(s.MCP.Headers["Authorization"]); none != http.StatusUnauthorized || own == http.StatusUnauthorized || own == 0 {
		t.Errorf("another token is answered %d, its own %d", none, own)
	}
	d.Close()
	if left := ask(s.MCP.Headers["Authorization"]); left != 0 {
		t.Errorf("a closed door answers %d", left)
	}
}

func TestNothingIsLeftOfClosedDoors(t *testing.T) {
	t.Parallel()
	d := open(t, Config{Behind: &behind{}, File: true, Given: Given{Values: map[string]string{"TOKEN": "tok-0123456789"}}})
	left := func() []string {
		found, _ := filepath.Glob(filepath.Join(filepath.Dir(d.File()), "a?-"+d.c.ID+".*"))
		return found
	}
	if !slices.Contains(left(), d.File()) {
		t.Fatalf("there is %v, want the file of values among it", left())
	}
	reads, err := os.Open(d.File())
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(50*time.Millisecond, func() { _ = reads.Close() })
	d.Close()
	d.Close()
	if err := d.Let(Given{Values: map[string]string{"TOKEN": "tok-9876543210"}}); err != nil || len(left()) != 0 {
		t.Errorf("there is %s after the doors closed (%v)", strings.Join(left(), ", "), err)
	}
}
