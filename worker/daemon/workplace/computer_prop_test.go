package workplace

import (
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
)

// Bug (H8): every computer action reached policy as plain cu_action, so a computer-use agent sent, bought and deleted
// without asking. Property: for any intent and any label holding a word of a class among other words, in any case,
// the action is that class, the strictest when there are several, and never plain cu_action.
func TestARiskyWordIsNeverPlainCuAction(t *testing.T) {
	filler := []string{"now", "the", "draft", "item", "all", "your", "ok", "to", "cart", "message"}
	rapid.Check(t, func(t *rapid.T) {
		want := map[string]bool{}
		var words []string
		for range rapid.IntRange(0, 4).Draw(t, "fillers before") {
			words = append(words, rapid.SampledFrom(filler).Draw(t, "filler"))
		}
		for _, c := range rapid.SliceOfNDistinct(rapid.SampledFrom(classes), 0, 3, rapid.ID).Draw(t, "label classes") {
			w := rapid.SampledFrom(classWords[c]).Draw(t, "word")
			if rapid.Bool().Draw(t, "upper") {
				w = strings.ToUpper(w)
			}
			words = append(words, w, rapid.SampledFrom(filler).Draw(t, "filler after"))
			want[c] = true
		}
		intent := rapid.SampledFrom(append([]string{""}, intents...)).Draw(t, "intent")
		want[intent] = true
		sep := rapid.SampledFrom([]string{" ", "  ", " - ", "\n", ": "}).Draw(t, "separator")
		label := strings.Join(words, sep)
		action := rapid.SampledFrom([]string{"click", "key"}).Draw(t, "action")
		ap := computerAsk(rapid.SampledFrom([]string{"claude-code", "codex", "computer-use"}).Draw(t, "harness"), action,
			map[string]any{"x": 1.0, "y": 2.0, "keys": "enter", "intent": intent}, "", label)
		strictest := ""
		for _, c := range classes {
			if want[c] {
				strictest = c
				break
			}
		}
		if strictest == "" {
			if ap.Action != "cu_action" {
				t.Fatalf("%q with intent %q is %s", label, intent, ap.Action)
			}
			return
		}
		if ap.Action != "cu_action:"+strictest {
			t.Fatalf("%s on %q with intent %q is %s, want cu_action:%s", action, label, intent, ap.Action, strictest)
		}
	})
}

// Bug (H13): only the computer-use harness asked policy before a computer action; Codex, OpenCode, Gemini CLI and
// Grok Build acted without asking. Property: for any harness, action and answer, an action asks exactly once before
// it reaches the screen, and reaches it only when allowed.
func TestNoComputerActionSkipsPolicy(t *testing.T) {
	var allow atomic.Bool
	b := &linktest.Broker{Answer: func(*pb.Request) (*pb.Response, error) {
		d := map[bool]string{true: "allow", false: "deny"}[allow.Load()]
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: d}}}, nil
	}}
	p, acted := atDesk(t, b, (&shown{}).stream(), "codex", "Post")
	rapid.Check(t, func(rt *rapid.T) {
		p.a.Run.Harness = rapid.SampledFrom([]string{"claude-code", "codex", "opencode", "gemini-cli", "grok-build", "computer-use", "something-new"}).Draw(rt, "harness")
		action := rapid.SampledFrom([]string{"screenshot", "click", "type", "key", "scroll"}).Draw(rt, "action")
		allow.Store(rapid.Bool().Draw(rt, "allow"))
		args, _ := json.Marshal(map[string]any{
			"x": 980, "y": 720, "text": "hi", "keys": rapid.SampledFrom([]string{"enter", "ctrl+s"}).Draw(rt, "keys"), "dy": 3,
			"intent": rapid.SampledFrom(intents).Draw(rt, "intent"),
		})
		asks, acts := len(b.Approvals()), len(acted())
		res := p.Tool(t.Context(), "computer_"+action, args)
		if len(b.Approvals()) != asks+1 {
			rt.Fatalf("%s by %s asked %d times", action, p.a.Run.Harness, len(b.Approvals())-asks)
		}
		screen := len(acted()) - acts
		if wantActs := map[bool]int{true: 1, false: 0}[allow.Load() && action != "screenshot"]; screen != wantActs {
			rt.Fatalf("%s by %s (allowed %v) reached the screen %d times: %+v", action, p.a.Run.Harness, allow.Load(), screen, res)
		}
	})
}
