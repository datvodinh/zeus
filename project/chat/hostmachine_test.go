package chat

import (
	"context"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestIsWakeGoesByThePrefix(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{"wk_abc": true, "wk_": true, "wk": false, "run_abc": false, "": false, "xwk_1": false, "WK_1": false}
	for id, want := range cases {
		if got := IsWake(id); got != want {
			t.Errorf("IsWake(%q) = %v, want %v", id, got, want)
		}
	}
}

func TestRunsIsTrueOnlyForTheComputerThatHasTheWake(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	s.inflight["wk_1"] = "m1"
	cases := []struct {
		machine, wake string
		want          bool
	}{
		{"m1", "wk_1", true},
		{"m2", "wk_1", false},
		{"m1", "wk_2", false},
		{"m1", "", true},
		{"m2", "", false},
	}
	for _, c := range cases {
		if got := s.runs(c.machine, c.wake); got != c.want {
			t.Errorf("runs(%q, %q) = %v, want %v", c.machine, c.wake, got, c.want)
		}
	}
}

func TestFromMachineRefusesAComputerThatDoesNotRunTheWake(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		req  *pb.Request
		want string
	}{
		{"wake done", &pb.Request{Params: &pb.Request_WakeDone{WakeDone: &pb.WakeDone{Wake: "wk_1", Outcome: "ok"}}}, "forbidden"},
		{"tool", &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{Wake: "wk_1", Tool: "usage"}}}, "forbidden"},
		{"tool with no wake", &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{Tool: "usage"}}}, "forbidden"},
		{"lease", &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{}}}, "forbidden"},
		{"login of an unknown wake", &pb.Request{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Run: "wk_9"}}}, "forbidden"},
		{"not a coordinator method", &pb.Request{Method: "heartbeat", Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{}}}, "forbidden"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			h := &fakeHost{}
			s := unitCoordinator(h)
			s.inflight["wk_1"] = "other"
			res, err := s.FromMachine(context.Background(), computers.NewMachine("m1", "one", nil), c.req)
			if res != nil || codeOf(err) != c.want {
				t.Fatalf("got %v, %v; want %s", res, err, c.want)
			}
			if !s.runs("other", "wk_1") {
				t.Fatal("a refused request ended the wake on the computer that runs it")
			}
			if len(h.emits) != 0 {
				t.Fatalf("a refused request reached the chat: %+v", h.emits)
			}
		})
	}
}

func TestFromMachineDropsLiveOutputOfAWakeTheComputerDoesNotRun(t *testing.T) {
	t.Parallel()
	h := &fakeHost{}
	s := unitCoordinator(h)
	s.inflight["wk_1"] = "other"
	req := &pb.Request{Params: &pb.Request_CoordEvents{CoordEvents: &pb.CoordEvents{Wake: "wk_1", Events: []*pb.StreamEvent{
		{Id: "a", Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "hello"}}},
	}}}}
	res, err := s.FromMachine(context.Background(), computers.NewMachine("m1", "one", nil), req)
	if res != nil || err != nil {
		t.Fatalf("got %v, %v; want it dropped quietly", res, err)
	}
}

func TestMachineGoneEndsOnlyThatComputersWakes(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	s.inflight["wk_1"], s.inflight["wk_2"], s.inflight["wk_3"] = "m1", "m2", "m1"
	for _, id := range []string{"wk_1", "wk_2", "wk_3"} {
		s.replied.Store(id, &wakeReply{})
		s.wakes.Store(id, &wakeTurn{kind: "chat.message"})
	}
	s.MachineGone(context.Background(), "m1")
	if s.runs("m1", "") {
		t.Fatal("the computer that left still runs a wake")
	}
	if !s.runs("m2", "wk_2") {
		t.Fatal("another computer lost its wake")
	}
	for id, want := range map[string]bool{"wk_1": false, "wk_2": true, "wk_3": false} {
		if _, ok := s.wakes.Load(id); ok != want {
			t.Errorf("turn of %s kept = %v, want %v", id, ok, want)
		}
		if _, ok := s.replied.Load(id); ok != want {
			t.Errorf("reply mark of %s kept = %v, want %v", id, ok, want)
		}
	}
}

func TestHostMachineIsNilForAnUnknownProject(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	if d := s.hostMachine(context.Background(), "nowhere"); d != nil {
		t.Fatalf("got computer %s for a project that does not exist", d.ID)
	}
	if s.handWake(context.Background(), "nowhere") {
		t.Fatal("handWake asked to go on with no computer to hand a wake to")
	}
}
