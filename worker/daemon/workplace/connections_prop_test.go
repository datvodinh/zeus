package workplace

import (
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"unicode"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/link/linktest"
	"example.com/app/worker/daemon/runenv"
)

// Bug: what an agent typed on a desktop was kept in its thread as it was typed, the value of a connection too.
// Property: whatever it types, no event of its run has the value or, where a label is cut, the beginning of it.
func TestNoStepShowsAValueThatWasTyped(t *testing.T) {
	var value atomic.Value
	b := &linktest.Broker{Answer: func(req *pb.Request) (*pb.Response, error) {
		if req.GetLeaseGet() != nil {
			return &pb.Response{Ok: true, Result: &pb.Response_Lease{Lease: &pb.Lease{Env: map[string]string{"password": value.Load().(string)}}}}, nil
		}
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "allow"}}}, nil
	}}
	thread := &shown{}
	p, acted := atDesk(t, b, thread.stream(), "codex", "Password")
	rapid.Check(t, func(rt *rapid.T) {
		length := rapid.SampledFrom([]int{4, 12, 39, 41, 64}).Draw(rt, "length")
		secret := rapid.StringOfN(rapid.RuneFrom(nil, unicode.Lu), length, length, -1).Draw(rt, "value")
		around := rapid.StringMatching(`[a-z ]{0,45}`)
		text := around.Draw(rt, "before") + secret + around.Draw(rt, "after")
		value.Store(secret)
		if err := p.Lease(t.Context()); err != nil {
			rt.Fatal(err)
		}
		args, _ := json.Marshal(map[string]string{"text": text, "why": "sign in with " + secret})
		typed := len(acted())
		if res := p.Tool(t.Context(), "computer_type", args); res.Error != "" || len(acted()) != typed+1 {
			rt.Fatalf("typing answered %+v", res)
		}
		evs := thread.take()
		if len(evs) != 2 {
			rt.Fatalf("%d events, want the action and its step", len(evs))
		}
		for _, ev := range evs {
			if s := ev.String(); strings.Contains(s, string([]rune(secret)[:4])) {
				rt.Fatalf("%q was typed and kept as %s", text, s)
			}
		}
	})
}

// Property: whatever one of our tools says, as JSON or not, none of the values that the agent has is in it.
func TestWhatAToolSaysHasNoValue(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		value := rapid.OneOf(rapid.StringMatching(`[0-3"\\\\<é\n]{4,9}`), rapid.StringMatching(`[1-9]{4,9}`)).Draw(t, "value")
		p := &Place{hide: runenv.NewRedactor(map[string]string{"A": value})}
		inJSON := func(v any) string {
			b, _ := json.Marshal(v)
			return string(b)
		}
		text := rapid.StringMatching(`[a-z ]{0,5}`).Draw(t, "before") + value + rapid.StringMatching(`[a-z ]{0,5}`).Draw(t, "after")
		for _, said := range []string{text, "12 " + text, inJSON(text), inJSON(map[string]any{text: []any{1, text}, "text": text}), `{"pin":` + value + `}`} {
			if got := p.Hidden(said); strings.Contains(got, value) || strings.Contains(got, strings.Trim(inJSON(value), `"`)) {
				t.Fatalf("%q is in %s, said as %s", value, got, said)
			}
		}
	})
}
