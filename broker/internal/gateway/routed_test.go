package gateway

import (
	"context"
	"errors"
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// routed is the router over the rig's fakes: no computer holds a project, and nothing may reach the database.
func (r *rig) routed() *Routed {
	return &Routed{Local: r.project, Homes: r.app.Homes, Relay: r.app.Relay, PickHost: func(context.Context) string { return "" }}
}

func TestARequestThatNamesNothingIsTheBrokersOwn(t *testing.T) {
	t.Parallel()
	want := &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}
	refusal := errors.New("refused")
	cases := []struct {
		name string
		req  *pb.Request
		res  *pb.Response
		ok   bool
		err  error
	}{
		{"answered", &pb.Request{Params: &pb.Request_AgentList{AgentList: &pb.AgentList{}}}, want, true, nil},
		{"refused", &pb.Request{Params: &pb.Request_AgentList{AgentList: &pb.AgentList{}}}, nil, true, refusal},
		{"not the project side's", &pb.Request{Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}}, nil, false, nil},
		{"an agent changed", &pb.Request{Params: &pb.Request_AgentSet{AgentSet: &pb.AgentSet{}}}, want, true, nil},
		{"an agent was deleted", &pb.Request{Params: &pb.Request_AgentDelete{AgentDelete: &pb.AgentDelete{Id: "a_1"}}}, want, true, nil},
		{"an agent change refused", &pb.Request{Params: &pb.Request_AgentSet{AgentSet: &pb.AgentSet{}}}, nil, true, refusal},
		{"no params", &pb.Request{}, nil, false, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			var asked *pb.Request
			r.project.request = func(who auth.Identity, _ desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
				if who.UserID != ada.UserID {
					t.Errorf("asked as %q", who.UserID)
				}
				asked = req
				return c.res, c.ok, c.err
			}
			res, ok, err := r.routed().Request(context.Background(), ada, r.as(ada), c.req)
			if res != c.res || ok != c.ok || !errors.Is(err, c.err) {
				t.Errorf("Request = (%v, %v, %v), want the project side's (%v, %v, %v)", res, ok, err, c.res, c.ok, c.err)
			}
			if asked != c.req {
				t.Error("the project side did not get the request as it came")
			}
		})
	}
}

func TestAListThatSpansProjectsIsTheBrokersOwnWhenNoComputerHoldsOne(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		req  *pb.Request
		res  *pb.Response
	}{
		{
			"approvals", &pb.Request{Params: &pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}},
			&pb.Response{Result: &pb.Response_Approvals{Approvals: &pb.Approvals{Approvals: []*pb.Approval{{Id: "ap_1"}}}}},
		},
		{
			"questions", &pb.Request{Params: &pb.Request_QuestionList{QuestionList: &pb.QuestionList{}}},
			&pb.Response{Result: &pb.Response_Questions{Questions: &pb.Questions{Questions: []*pb.Question{{Id: "q_1"}}}}},
		},
		{
			"usage", &pb.Request{Params: &pb.Request_UsageList{UsageList: &pb.UsageList{}}},
			&pb.Response{Result: &pb.Response_Usages{Usages: &pb.Usages{Usages: []*pb.Usage{{Login: "claude", Running: 1}}}}},
		},
		{
			"a node's calls", &pb.Request{Params: &pb.Request_NodeCalls{NodeCalls: &pb.NodeCalls{Machine: "m_1"}}},
			&pb.Response{Result: &pb.Response_NodeCalls{NodeCalls: &pb.NodeCallList{Calls: []*pb.CapabilityCallInfo{{Id: "cc_1"}}}}},
		},
		{
			"every project's schedules", &pb.Request{Params: &pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{}}},
			&pb.Response{Result: &pb.Response_Schedules{Schedules: &pb.Schedules{Schedules: []*pb.Schedule{{Id: "sc_1"}}}}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			want := proto.Clone(c.res)
			r.project.request = func(auth.Identity, desktops.Viewer, *pb.Request) (*pb.Response, bool, error) { return c.res, true, nil }
			res, ok, err := r.routed().Request(context.Background(), ada, r.as(ada), c.req)
			if err != nil || !ok || !proto.Equal(res, want) {
				t.Errorf("Request = (%v, %v, %v), want %v", res, ok, err, want)
			}

			refusal := errors.New("refused")
			r.project.request = func(auth.Identity, desktops.Viewer, *pb.Request) (*pb.Response, bool, error) {
				return nil, true, refusal
			}
			if _, ok, err := r.routed().Request(context.Background(), ada, r.as(ada), c.req); !ok || !errors.Is(err, refusal) {
				t.Errorf("Request = (%v, %v), want the refusal", ok, err)
			}
			r.project.request = nil
			if _, ok, err := r.routed().Request(context.Background(), ada, r.as(ada), c.req); ok || err != nil {
				t.Errorf("Request = (%v, %v), want it left to others", ok, err)
			}
		})
	}
}

func TestWhatAComputerSendsWithNoOwnerElsewhereIsTheBrokersOwn(t *testing.T) {
	t.Parallel()
	d := computers.NewMachine("m_1", "one", &fakeLink{})
	want := &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}
	for name, req := range map[string]*pb.Request{
		"a screen frame":        {Params: &pb.Request_ScreenFrame{ScreenFrame: &pb.ScreenFrame{Run: "r_1", Jpeg: []byte{1}}}},
		"a run's sign-in":       {Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Run: "r_1", Harness: "claude"}}},
		"a relay answer":        {Params: &pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: "rl_1"}}},
		"a request with no run": {Params: &pb.Request_ModelsReport{ModelsReport: &pb.ModelsReport{}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			var got *pb.Request
			r.project.fromMachine = func(from *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
				if from != d {
					t.Error("another computer was named")
				}
				got = req
				return want, true, nil
			}
			res, ok, err := r.routed().FromMachine(context.Background(), d, req)
			if res != want || !ok || err != nil {
				t.Errorf("FromMachine = (%v, %v, %v)", res, ok, err)
			}
			if got != req {
				t.Error("the project side did not get the request as it came")
			}
		})
	}
}

func TestAHeartbeatWithNoRunsReachesTheBrokersOwnSide(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	d := computers.NewMachine("m_1", "one", &fakeLink{})
	var got *pb.Request
	r.project.fromMachine = func(_ *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
		got = req
		return nil, true, nil
	}
	hb := &pb.Request{Method: "heartbeat", Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Load: &pb.MachineLoad{}}}}
	if _, ok, err := r.routed().FromMachine(context.Background(), d, hb); !ok || err != nil {
		t.Fatalf("FromMachine = (%v, %v)", ok, err)
	}
	if got.GetHeartbeat() == nil || len(got.GetHeartbeat().Runs) != 0 {
		t.Errorf("the project side got %v, want a heartbeat with its own (no) runs", got)
	}
}

func TestComingsAndGoingsReachTheBrokersOwnSide(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	routed := r.routed()
	d := computers.NewMachine("m_1", "one", &fakeLink{})
	routed.MachineOnline(context.Background(), d)
	routed.MachineGone(context.Background(), "m_1")
	routed.MachineLost(context.Background(), "m_1", "the computer went offline")
	routed.ViewerGone(r.as(ada))
	want := []string{"MachineOnline m_1", "MachineGone m_1", "MachineLost m_1: the computer went offline", "ViewerGone"}
	if got := r.project.all(); !slices.Equal(got, want) {
		t.Errorf("project side heard %q\nwant               %q", got, want)
	}
	// MachineLost gave the hold on the broker's own side back: a project can be carried away again.
	done, ok := r.app.Homes.Hold()
	if !ok {
		t.Fatal("the broker's own side is still held after MachineLost")
	}
	done()
}
