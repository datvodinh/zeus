package chat

import (
	"context"
	"fmt"
	"testing"
	"time"

	"example.com/app/shared/computers"
	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestFromMachineRefusesWhatIsNotACoordinatorMethod(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for _, req := range []*pb.Request{
		{Method: "nothing"},
		{Method: "run.accept", Params: &pb.Request_RunAccept{RunAccept: &pb.RunAccept{}}},
		{Method: "lease.get", Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{}}},
	} {
		res, err := s.FromMachine(context.Background(), computers.NewMachine("m1", "one", nil), req)
		if res != nil || codeOf(err) != "forbidden" {
			t.Errorf("%s: got %v, %v; want forbidden", req.Method, res, err)
		}
	}
}

func TestFromMachineAnswersAToolCallWithItsResult(t *testing.T) {
	t.Parallel()
	h := &fakeHost{usages: []*pb.Usage{{Login: "claude"}}}
	s := unitCoordinator(h)
	s.turns["wk_1"] = &wakeTurn{machine: "m1", attempt: 1, start: time.Now()}
	m := computers.NewMachine("m1", "one", nil)
	req := &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{Wake: "wk_1", Project: "p1", Tool: "usage"}}}
	res, err := s.FromMachine(context.Background(), m, req)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.GetCoordToolResult().GetResultJson(); got == "" {
		t.Fatalf("no result in %v", res)
	}
	req = &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{Wake: "wk_1", Project: "p1", Tool: "nonsense"}}}
	if res, err := s.FromMachine(context.Background(), m, req); res != nil || codeOf(err) != "not_found" {
		t.Fatalf("unknown tool: got %v, %v; want not_found", res, err)
	}
}

func TestTheEndOfAWakeWithNoRecordStillFreesTheComputer(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	turn := &wakeTurn{machine: "m1", attempt: 1, kind: "chat.message", start: time.Now()}
	s.turns["wk_1"] = turn
	if err := s.wakeDone(context.Background(), turn, &pb.WakeDone{Wake: "wk_1", Attempt: 1, Outcome: "ok"}); codeOf(err) != "forbidden" {
		t.Errorf("the end of a wake with no record: %v, want forbidden", err)
	}
	if s.turn("wk_1") != nil {
		t.Fatal("the computer still runs the wake it ended")
	}
	if len(h.emits) != 0 {
		t.Errorf("a wake with no record wrote to a chat: %+v", h.emits)
	}
}

// A turn that failed is tried once more. After that, as at a limit and without a sign-in, the next host has the wake,
// until there is none.
func TestWhatBecomesOfAWake(t *testing.T) {
	t.Parallel()
	hosts := []*pb.CoordinatorHost{{Harness: "claude-code", Model: "a"}, {Harness: "codex", Model: "b"}}
	now := time.UnixMilli(1_000_000)
	const hour = 3_600_000
	for _, c := range []struct {
		name  string
		kind  string
		tries int32
		at    int32 // the host that had it
		e     ending
		state string
		until int64 // when the first host is to have it again, if the next one has it now
		says  string
	}{
		{"done", "chat.message", 1, 0, ending{outcome: "ok", took: time.Second, reads: 2}, "done", 0, "completed in 1000 ms with 2 reads"},
		{"your message ran out of time", "chat.message", 1, 0, ending{outcome: "timed_out"}, "failed", 0, "The coordinator ran out of time on this one. Ask again, or ask it to start a thread"},
		{"news ran out of time", "thread.idle", 1, 0, ending{outcome: "timed_out"}, "failed", 0, ""},
		{"canceled", "chat.message", 1, 0, ending{outcome: "canceled"}, "failed", 0, ""},
		{"an error", "chat.message", 1, 0, ending{outcome: "error"}, "queued", 0, ""},
		{"an error again", "chat.message", 2, 0, ending{outcome: "error"}, "queued", 1_000_000 + hour, "codex b instead, error"},
		{"no program starts", "chat.message", 1, 0, ending{outcome: "error", last: true}, "queued", 1_000_000 + hour, "codex b instead, error"},
		{"an error again, with nobody left", "chat.message", 3, 1, ending{outcome: "error"}, "failed", 0, "The coordinator can't answer right now: its turn failed on every host. Ask again in a moment"},
		{"a limit", "chat.message", 1, 0, ending{outcome: "limit", resets: 5_000_000}, "queued", 5_000_000, "codex b instead, limit"},
		{"a limit, with nobody left", "thread.idle", 1, 1, ending{outcome: "limit"}, "failed", 0, "The coordinator can't answer right now: every host is at its limit"},
		{"no sign-in", "chat.message", 1, 0, ending{outcome: "no_login"}, "queued", 1_000_000 + hour, "codex b instead, no_login of a"},
		{"no sign-in, with nobody left", "chat.message", 1, 1, ending{outcome: "no_login"}, "failed", 0, "The coordinator can't answer right now: no machine is signed in for its model"},
	} {
		w := &store.Wake{ID: "wk_1", ProjectID: "p1", Kind: c.kind, Attempts: c.tries}
		v := judge(w, &store.CoordinatorState{HostIndex: c.at}, hosts, &c.e, now)
		var says string
		for _, ev := range v.shown {
			switch b := ev.Body.(type) {
			case *pb.StreamEvent_QuietLine:
				says = b.QuietLine.Text
			case *pb.StreamEvent_TurnEnd:
				says = fmt.Sprintf("%s in %d ms with %d reads", b.TurnEnd.Reason, b.TurnEnd.DurationMs, b.TurnEnd.Reads)
			case *pb.StreamEvent_HostChanged:
				says = fmt.Sprintf("%s %s instead, %s", b.HostChanged.Harness, b.HostChanged.Model, b.HostChanged.Reason)
				if of := b.HostChanged.SkippedModel; of != "" {
					says += " of " + of
				}
			}
		}
		if v.state != c.state || says != c.says || len(v.shown) > 1 {
			t.Errorf("%s: %s, the chat says %q", c.name, v.state, says)
		}
		switch h := v.host; {
		case (h != nil) != (c.until > 0):
			t.Errorf("%s: another host: %v", c.name, h)
		case h != nil && (h.ProjectID != "p1" || h.HostIndex != 1 || h.HostSession != "" || h.SwitchedUntil.Time.UnixMilli() != c.until):
			t.Errorf("%s: the project's host is %+v", c.name, h)
		}
	}
}
