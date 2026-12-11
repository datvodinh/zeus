package chat

import (
	"context"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestHandleCoordRefusesWhatIsNotACoordinatorMethod(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for _, req := range []*pb.Request{
		{Method: "nothing"},
		{Method: "run.accept", Params: &pb.Request_RunAccept{RunAccept: &pb.RunAccept{}}},
		{Method: "lease.get", Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{}}},
	} {
		res, err := s.handleCoord(context.Background(), "m1", req)
		if res != nil || codeOf(err) != "forbidden" {
			t.Errorf("%s: got %v, %v; want forbidden", req.Method, res, err)
		}
	}
}

func TestHandleCoordPassesASignInReportToTheLogins(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	rep := &pb.LoginReport{Run: "wk_1"}
	res, err := s.handleCoord(context.Background(), "m1", &pb.Request{Params: &pb.Request_LoginReport{LoginReport: rep}})
	if res != nil || err != nil {
		t.Fatalf("got %v, %v", res, err)
	}
	got := s.Logins.(*fakeLogins).reports
	if len(got) != 1 || got[0] != rep {
		t.Fatalf("logins got %v, want the report", got)
	}
}

func TestHandleCoordAnswersAToolCallWithItsResult(t *testing.T) {
	t.Parallel()
	h := &fakeHost{usages: []*pb.Usage{{Login: "claude"}}}
	s := unitCoordinator(h)
	req := &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{Wake: "wk_1", Project: "p1", Tool: "usage"}}}
	res, err := s.handleCoord(context.Background(), "m1", req)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.GetCoordToolResult().GetResultJson(); got == "" {
		t.Fatalf("no result in %v", res)
	}
	req = &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{Wake: "wk_1", Project: "p1", Tool: "nonsense"}}}
	if res, err := s.handleCoord(context.Background(), "m1", req); res != nil || codeOf(err) != "not_found" {
		t.Fatalf("unknown tool: got %v, %v; want not_found", res, err)
	}
}

func TestWakeDoneOfAnUnknownWakeStillFreesTheComputer(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	s.inflight["wk_1"] = "m1"
	s.replied.Store("wk_1", &wakeReply{})
	s.wakes.Store("wk_1", &wakeTurn{kind: "chat.message", start: time.Now()})
	s.wakeDone(context.Background(), &pb.WakeDone{Wake: "wk_1", Outcome: "ok"})
	if s.runs("m1", "") {
		t.Fatal("the computer still runs the wake it ended")
	}
	if _, ok := s.replied.Load("wk_1"); ok {
		t.Error("the reply mark of an ended wake was kept")
	}
	if _, ok := s.wakes.Load("wk_1"); ok {
		t.Error("the turn of an ended wake was kept")
	}
	if len(h.emits) != 0 {
		t.Errorf("a wake with no record wrote to a chat: %+v", h.emits)
	}
}

func TestCoordEventsFromAnotherComputerAreDropped(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	s.inflight["wk_1"] = "m1"
	s.replied.Store("wk_1", &wakeReply{})
	s.coordEvents(context.Background(), "m2", &pb.CoordEvents{Wake: "wk_1", Events: []*pb.StreamEvent{
		{Id: "a", Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{Tool: &pb.ToolInfo{Native: "post_message"}}}},
	}})
	r, _ := s.replied.Load("wk_1")
	if r.(*wakeReply).cut {
		t.Fatal("output from a computer that does not run the wake cut the wake's reply")
	}
}

func TestNoHostLeftSpeaksOfSignIns(t *testing.T) {
	t.Parallel()
	if got := noHostLeft("no_login"); got != "The coordinator can't answer right now: no worker is signed in for its model" {
		t.Fatalf("no_login: %q", got)
	}
	for _, outcome := range []string{"limit", "error"} {
		if got := noHostLeft(outcome); got != "The coordinator can't answer right now: every host is at its limit" {
			t.Fatalf("%s: %q", outcome, got)
		}
	}
}
