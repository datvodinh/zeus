package runner

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/doors"
)

// Bug: what an agent typed on a desktop was kept in its thread as it was typed, the value of a connection too.
// Property: whatever it types, no event of its run has the value or, where a label is cut, the beginning of it.
func TestNoStepShowsAValueThatWasTyped(t *testing.T) {
	b := &broker{answer: func(*pb.Request) (*pb.Response, error) {
		return &pb.Response{Ok: true, Result: &pb.Response_ApprovalDecision{ApprovalDecision: &pb.ApprovalDecision{Decision: "allow"}}}, nil
	}}
	r, acted := deskRun(t, b, "codex", "Password")
	if err := r.open(t.Context(), doors.Given{}, true); err != nil {
		t.Fatal(err)
	}
	defer r.doors.Close()
	rapid.Check(t, func(rt *rapid.T) {
		length := rapid.SampledFrom([]int{4, 12, 39, 41, 64}).Draw(rt, "length")
		value := rapid.StringOfN(rapid.RuneFrom(nil, unicode.Lu), length, length, -1).Draw(rt, "value")
		around := rapid.StringMatching(`[a-z ]{0,45}`)
		text := around.Draw(rt, "before") + value + around.Draw(rt, "after")
		if err := r.doors.Let(doors.Given{Values: map[string]string{"password": value}}); err != nil {
			rt.Fatal(err)
		}
		first, old := r.spool.Pending(1000)
		r.spool.Ack(first + uint64(len(old)) - 1)
		args, _ := json.Marshal(map[string]string{"text": text, "why": "sign in with " + value})
		typed := len(acted())
		if res := r.Tool(t.Context(), "computer_type", args); res.Error != "" || len(acted()) != typed+1 {
			rt.Fatalf("typing answered %+v", res)
		}
		_, evs := r.spool.Pending(1000)
		if len(evs) != 2 {
			rt.Fatalf("%d events, want the action and its step", len(evs))
		}
		for _, ev := range evs {
			if s := ev.String(); strings.Contains(s, string([]rune(value)[:4])) {
				rt.Fatalf("%q was typed and kept as %s", text, s)
			}
		}
	})
}
