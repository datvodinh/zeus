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

// fakeCards are the cards of computers that want to join.
type fakeCards struct {
	pending []*pb.Approval
	err     error
}

func (c fakeCards) Pending(context.Context) ([]*pb.Approval, error) { return c.pending, c.err }

func (c fakeCards) Resolve(_ context.Context, _ auth.Identity, res *pb.ApprovalResolve) (bool, error) {
	return res.GetId() == "ap_card", c.err
}

func TestAListThatSpansProjectsHasOnlyTheBrokersOwnWhenNoComputerHoldsOne(t *testing.T) {
	t.Parallel()
	usage := &pb.Response{Result: &pb.Response_Usages{Usages: &pb.Usages{Usages: []*pb.Usage{{Login: "claude"}}}}}
	cases := []struct {
		name  string
		req   *pb.Request
		local *pb.Response
		want  *pb.Response
	}{
		{
			"the pair cards", &pb.Request{Params: &pb.Request_ApprovalList{ApprovalList: &pb.ApprovalList{}}}, nil,
			&pb.Response{Result: &pb.Response_Approvals{Approvals: &pb.Approvals{Approvals: []*pb.Approval{{Id: "ap_card"}}}}},
		},
		{
			"questions", &pb.Request{Params: &pb.Request_QuestionList{QuestionList: &pb.QuestionList{}}}, nil,
			&pb.Response{Result: &pb.Response_Questions{Questions: &pb.Questions{}}},
		},
		{"usage", &pb.Request{Params: &pb.Request_UsageList{UsageList: &pb.UsageList{}}}, usage, usage},
		{
			"no usage meter yet", &pb.Request{Params: &pb.Request_UsageList{UsageList: &pb.UsageList{}}}, nil,
			&pb.Response{Result: &pb.Response_Usages{Usages: &pb.Usages{}}},
		},
		{
			"a node's calls", &pb.Request{Params: &pb.Request_NodeCalls{NodeCalls: &pb.NodeCalls{Machine: "m_1"}}}, nil,
			&pb.Response{Result: &pb.Response_NodeCalls{NodeCalls: &pb.NodeCallList{}}},
		},
		{
			"every project's schedules", &pb.Request{Params: &pb.Request_ScheduleList{ScheduleList: &pb.ScheduleList{}}}, nil,
			&pb.Response{Result: &pb.Response_Schedules{Schedules: &pb.Schedules{}}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			routed := r.routed()
			routed.Cards = fakeCards{pending: []*pb.Approval{{Id: "ap_card"}}}
			r.project.request = func(_ auth.Identity, _ desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
				if req.GetUsageList() == nil {
					t.Errorf("the broker's own side was asked %T", req.Params)
				}
				return c.local, c.local != nil, nil
			}
			res, ok, err := routed.Request(context.Background(), ada, r.as(ada), c.req)
			if err != nil || !ok || !proto.Equal(res, c.want) {
				t.Errorf("Request = (%v, %v, %v), want %v", res, ok, err, c.want)
			}
		})
	}
}

func TestAPairCardIsDecidedByTheBroker(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	routed := r.routed()
	refusal := errors.New("refused")
	routed.Cards = fakeCards{err: refusal}
	card := &pb.Request{Params: &pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: "ap_card"}}}
	if _, ok, err := routed.Request(context.Background(), ada, r.as(ada), card); !ok || !errors.Is(err, refusal) {
		t.Fatalf("Request = (%v, %v), want the cards' answer", ok, err)
	}
	other := &pb.Request{Params: &pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: "ap_other"}}}
	_, ok, err := routed.Request(context.Background(), ada, r.as(ada), other)
	if _ = wantCode(t, err, "not_found"); !ok {
		t.Fatal("an approval no computer holds was left to others")
	}
}

func TestWhatAComputerSendsThatNamesNoProjectIsTheBrokersOwn(t *testing.T) {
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

func TestWhatAComputerSendsAboutARunNoComputerHoldsIsNotFound(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	d := computers.NewMachine("m_1", "one", &fakeLink{})
	req := &pb.Request{Params: &pb.Request_RunFinish{RunFinish: &pb.RunFinish{Run: "r_gone"}}}
	_, ok, err := r.routed().FromMachine(context.Background(), d, req)
	if _ = wantCode(t, err, "not_found"); !ok {
		t.Fatal("a run no computer holds was left to others")
	}
	if got := r.project.all(); len(got) != 0 {
		t.Fatalf("the broker's own side heard %v", got)
	}
}

func TestAHeartbeatCancelsARunNoComputerHolds(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	link := &fakeLink{}
	d := computers.NewMachine("m_1", "one", link)
	hb := &pb.Request{Method: "heartbeat", Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: []string{"r_gone"}, Load: &pb.MachineLoad{}}}}
	if _, ok, err := r.routed().FromMachine(context.Background(), d, hb); !ok || err != nil {
		t.Fatalf("FromMachine = (%v, %v)", ok, err)
	}
	link.mu.Lock()
	defer link.mu.Unlock()
	if len(link.events) != 1 || link.events[0].GetRunCancel().GetRun() != "r_gone" {
		t.Fatalf("the computer was sent %v, want the run cancelled", link.events)
	}
	if got := r.project.all(); len(got) != 0 {
		t.Fatalf("the broker's own side heard %v", got)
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
}
