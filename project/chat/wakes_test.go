package chat

import (
	"context"
	"testing"
	"time"

	"example.com/app/shared/computers"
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

func TestNoHostLeftSpeaksOfSignIns(t *testing.T) {
	t.Parallel()
	if got := noHostLeft("no_login"); got != "The coordinator can't answer right now: no machine is signed in for its model" {
		t.Fatalf("no_login: %q", got)
	}
	if got := noHostLeft("limit"); got != "The coordinator can't answer right now: every host is at its limit" {
		t.Fatalf("limit: %q", got)
	}
	if got := noHostLeft("error"); got != "The coordinator can't answer right now: its turn failed on every host. Ask again in a moment" {
		t.Fatalf("error: %q", got)
	}
}
