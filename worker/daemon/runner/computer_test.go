package runner

import (
	"encoding/json"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"example.com/app/shared/common/toolsock"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestComputerActionClass(t *testing.T) {
	t.Parallel()
	cases := []struct {
		intent, label, want string
	}{
		{"fill", "", ""},
		{"look", "Search", ""},
		{"navigate", "Inbox", ""},
		{"send", "", "send"},
		{"fill", "Send", "send"},
		{"navigate", "Reply all", "send"},
		{"", "Place order", "buy"},
		{"", "place  ORDER now", "buy"},
		{"fill", "Empty Trash", "delete"},
		{"send", "Buy now", "buy"},
		{"delete", "Send", "delete"},
		{"buy", "Delete", "buy"},
		{"send", "Remove", "delete"},
		{"fill", "Sender", ""},
		{"fill", "Unsubscribe", ""},
		{"fill", "Postpone", ""},
		{"fill", "Close", ""},
		{"fill", "Close account?", "delete"},
		{"fill", "Pay-now", "buy"},
	}
	for _, c := range cases {
		if got := actionClass(c.intent, c.label); got != c.want {
			t.Errorf("actionClass(%q, %q) = %q, want %q", c.intent, c.label, got, c.want)
		}
	}
	for _, k := range []string{"enter", "Return", "space", "ctrl+enter", "cmd + Enter"} {
		if !commits(k) {
			t.Errorf("%q does not commit", k)
		}
	}
	for _, k := range []string{"ctrl+s", "tab", "a", "", "shift+enter+x"} {
		if commits(k) {
			t.Errorf("%q commits", k)
		}
	}
}

func TestAClassedActionAsksWithTheQuestionAndItsFacts(t *testing.T) {
	t.Parallel()
	in := map[string]any{"x": 980.0, "y": 720.0, "intent": "send", "why": "post the reply"}
	ap := computerAsk("claude-code", "click", in, "/w", "Send")
	if ap.Action != "cu_action:send" || ap.Detail != "click Send" || ap.Why != "Send on the desktop: click Send (intent send)" {
		t.Errorf("click = %q %q %q", ap.Action, ap.Detail, ap.Why)
	}
	if !slices.Equal(ap.Facts, []string{"intent send", "label Send", "why post the reply"}) || ap.Cwd != "/w" || ap.Harness != "claude-code" {
		t.Errorf("click facts %v", ap)
	}
	ap = computerAsk("computer-use", "key", map[string]any{"keys": "Return"}, "", "Delete draft")
	if ap.Action != "cu_action:delete" || ap.Why != "Delete on the desktop: press Return on Delete draft" || !slices.Equal(ap.Facts, []string{"label Delete draft"}) {
		t.Errorf("key = %q %q %v", ap.Action, ap.Why, ap.Facts)
	}
	ap = computerAsk("codex", "click", map[string]any{"x": 3.0, "y": 4.0, "intent": "buy"}, "", "")
	if ap.Action != "cu_action:buy" || ap.Detail != "click (3, 4)" {
		t.Errorf("unlabelled click = %q %q", ap.Action, ap.Detail)
	}
	ap = computerAsk("codex", "click", map[string]any{"x": 3.0, "y": 4.0, "intent": "fill", "why": "focus"}, "", "Name")
	if ap.Action != "cu_action" || ap.Detail != "click" || ap.Why != "focus" || len(ap.Facts) != 0 {
		t.Errorf("a plain click = %v", ap)
	}
}

func TestAClickOrKeyWithoutAnIntentIsRefusedBeforeAnythingHappens(t *testing.T) {
	t.Parallel()
	b := &broker{}
	r, acted := deskRun(t, b, "codex", "Send")
	for _, c := range []struct{ tool, args string }{
		{"computer_click", `{"x":1,"y":2}`},
		{"computer_click", `{"x":1,"y":2,"intent":"maybe"}`},
		{"computer_key", `{"keys":"enter"}`},
	} {
		res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: c.tool, Args: json.RawMessage(c.args)})
		if !strings.HasPrefix(res.Error, "State the intent of this ") {
			t.Errorf("%s %s answered %+v", c.tool, c.args, res)
		}
	}
	if len(asked(b)) != 0 || len(acted()) != 0 {
		t.Errorf("a call with no intent reached the broker (%d) or the screen (%v)", len(asked(b)), acted())
	}
	res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: "computer_wave", Args: json.RawMessage(`{}`)})
	if res.Error != "unknown computer action wave" {
		t.Errorf("an unknown action answered %+v", res)
	}
}

// Every harness asks before it acts, with the label the desktop read; denied, nothing reaches the screen.
func TestEveryHarnessAsksBeforeAComputerAction(t *testing.T) {
	t.Parallel()
	for _, harness := range []string{"claude-code", "codex", "opencode", "gemini-cli", "grok-build", "computer-use"} {
		t.Run(harness, func(t *testing.T) {
			t.Parallel()
			var allow atomic.Bool
			b := &broker{answer: func(*pb.Request) (*pb.Response, error) {
				d := map[bool]string{true: "allow", false: "deny"}[allow.Load()]
				return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: d, Reason: "no"}}}, nil
			}}
			r, acted := deskRun(t, b, harness, "Send")
			click := json.RawMessage(`{"x":980,"y":720,"intent":"fill"}`)
			if res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: "computer_click", Args: click}); res.Error != "Denied: no" {
				t.Fatalf("a denied click answered %+v", res)
			}
			if len(acted()) != 0 {
				t.Fatalf("a denied click reached the screen: %v", acted())
			}
			ap := asked(b)[0]
			if ap.GetAction() != "cu_action:send" || !slices.Contains(ap.GetFacts(), "label Send") {
				t.Fatalf("asked %v", ap)
			}
			allow.Store(true)
			if res := r.handleSock(t.Context(), toolsock.Request{Op: "tool", Tool: "computer_key", Args: json.RawMessage(`{"keys":"enter","intent":"fill"}`)}); res.Error != "" {
				t.Fatalf("an allowed key answered %+v", res)
			}
			if !slices.Equal(acted(), []string{"key"}) {
				t.Fatalf("acted %v, want the key", acted())
			}
		})
	}
}
