package chat

import (
	"context"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestATurnIsSpokenForOnlyByTheComputerThatRunsIt(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	s.turns["wk_1"] = &wakeTurn{machine: "m1", attempt: 2}
	cases := []struct {
		name, machine, wake string
		attempt             int32
		want                bool
	}{
		{"its computer", "m1", "wk_1", 2, true},
		{"an older daemon, which does not say which hand-out it runs", "m1", "wk_1", 0, true},
		{"another computer", "m2", "wk_1", 2, false},
		{"another computer's older daemon", "m2", "wk_1", 0, false},
		{"the hand-out before it", "m1", "wk_1", 1, false},
		{"another wake", "m1", "wk_2", 2, false},
		{"no wake", "m1", "", 0, false},
	}
	for _, c := range cases {
		if got := s.turnOf(c.machine, c.wake, c.attempt) != nil; got != c.want {
			t.Errorf("%s: spoken for = %v, want %v", c.name, got, c.want)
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
		{"live output", &pb.Request{Params: &pb.Request_CoordEvents{CoordEvents: &pb.CoordEvents{Wake: "wk_1", Events: []*pb.StreamEvent{{Id: "a"}}}}}, "forbidden"},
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
			s.turns["wk_1"] = &wakeTurn{machine: "other", attempt: 1}
			res, err := s.FromMachine(context.Background(), computers.NewMachine("m1", "one", nil), c.req)
			if res != nil || codeOf(err) != c.want {
				t.Fatalf("got %v, %v; want %s", res, err, c.want)
			}
			if s.turnOf("other", "wk_1", 1) == nil {
				t.Fatal("a refused request ended the wake on the computer that runs it")
			}
			if len(h.emits) != 0 {
				t.Fatalf("a refused request reached the chat: %+v", h.emits)
			}
		})
	}
}

func TestMachineGoneEndsOnlyThatComputersTurns(t *testing.T) {
	t.Parallel()
	s := unitCoordinator(&fakeHost{})
	for wake, machine := range map[string]string{"wk_1": "m1", "wk_2": "m2", "wk_3": "m1"} {
		s.turns[wake] = &wakeTurn{machine: machine, attempt: 1}
	}
	s.MachineGone(context.Background(), "m1")
	for wake, want := range map[string]bool{"wk_1": false, "wk_2": true, "wk_3": false} {
		if got := s.turn(wake) != nil; got != want {
			t.Errorf("turn of %s kept = %v, want %v", wake, got, want)
		}
	}
}
