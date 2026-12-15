package gateway

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func (r *rig) daemons(cfg DaemonConfig) *Daemons {
	return NewDaemons(cfg, r.app.q, nil, r.online, nil, nil, quiet(), r.app.Parts, nil)
}

func TestTheProjectSideIsAskedFirstAboutWhatAComputerSends(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	d := computers.NewMachine("m_1", "one", &fakeLink{})
	want := &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}
	refusal := errors.New("refused")
	r.project.fromMachine = func(_ *computers.Machine, req *pb.Request) (*pb.Response, bool, error) {
		if req.GetRunFinish() != nil {
			return nil, true, refusal
		}
		return want, true, nil
	}
	s := r.daemons(DaemonConfig{})
	res, err := s.handle(context.Background(), d, &pb.Request{Params: &pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: "r_1"}}})
	if res != want || err != nil {
		t.Errorf("handle = (%v, %v), want the project side's answer", res, err)
	}
	// Even a request the control side knows goes to the project side when it takes it.
	res, err = s.handle(context.Background(), d, &pb.Request{Params: &pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: "rl_1"}}})
	if res != want || err != nil {
		t.Errorf("handle = (%v, %v), want the project side's answer", res, err)
	}
	if _, err := s.handle(context.Background(), d, &pb.Request{Params: &pb.Request_RunFinish{RunFinish: &pb.RunFinish{Run: "r_1"}}}); !errors.Is(err, refusal) {
		t.Errorf("err = %v, want the project side's refusal", err)
	}
	if got := r.project.all(); !slices.Equal(got, []string{"FromMachine m_1 run.events", "FromMachine m_1 relay.reply", "FromMachine m_1 run.finish"}) {
		t.Errorf("project side heard %q", got)
	}
}

func TestWhatTheControlSideTakesFromAComputer(t *testing.T) {
	t.Parallel()
	for name, req := range map[string]*pb.Request{
		"a relay answer nothing waits for":  {Params: &pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: "rl_late"}}},
		"a report for an editor that ended": {Params: &pb.Request_EditorReport{EditorReport: &pb.EditorReport{Session: "ed_gone"}}},
		"a frame from its project side":     {Params: &pb.Request_HostFrame{HostFrame: &pb.HostFrame{Kind: "no-such-kind"}}},
		"an answer to a frame never sent":   {Params: &pb.Request_HostFrame{HostFrame: &pb.HostFrame{Kind: "reply", Id: "hf_none"}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			d := computers.NewMachine("m_1", "one", &fakeLink{})
			res, err := r.daemons(DaemonConfig{}).handle(context.Background(), d, req)
			if res != nil || err != nil {
				t.Errorf("handle = (%v, %v), want a plain ok", res, err)
			}
		})
	}
}

func TestARequestNeitherSideTakesIsNotADaemonMethod(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	d := computers.NewMachine("m_1", "one", &fakeLink{})
	s := r.daemons(DaemonConfig{})
	for _, req := range []*pb.Request{
		{Method: "project.list", Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}},
		{Method: "run.events", Params: &pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: "r_1"}}},
		{Method: "machine.decide", Params: &pb.Request_MachineDecide{MachineDecide: &pb.MachineDecide{Machine: "m_2", Decision: "approve"}}},
		{},
	} {
		res, err := s.handle(context.Background(), d, req)
		we := wantCode(t, err, "forbidden")
		if res != nil || we.Message != req.Method+" is not a daemon method" {
			t.Errorf("handle = (%v, %q)", res, we.Message)
		}
	}
	if got := r.host.all(); len(got) != 0 {
		t.Errorf("a computer's request reached the app's host: %q", got)
	}
}

func TestAnyRequestShowsTheComputerIsAlive(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	d := computers.NewMachine("m_1", "one", &fakeLink{})
	before := d.LastSeen()
	for d.LastSeen().Equal(before) {
		_, _ = r.daemons(DaemonConfig{}).handle(context.Background(), d, &pb.Request{})
	}
	if !d.LastSeen().After(before) {
		t.Error("the computer's last sign of life did not move")
	}
}

func TestCheckHeartbeatsClosesOnlyTheSilentComputers(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	silent, lively := &fakeLink{}, &fakeLink{}
	old := computers.NewMachine("m_old", "old", silent)
	r.online.Add(old)
	// Silent after half a second here, longer than a busy runner pauses between the lively one speaking and the check.
	s := r.daemons(DaemonConfig{OfflineAfter: 500 * time.Millisecond})
	fresh := computers.NewMachine("m_fresh", "fresh", lively)
	r.online.Add(fresh)
	deadline := time.Now().Add(wait)
	for len(silent.closedWith()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the silent computer was never closed")
		}
		fresh.Seen()
		s.CheckHeartbeats(context.Background())
	}
	if got := silent.closedWith(); got[0] != "missed heartbeats" {
		t.Errorf("closed with %q", got)
	}
	if got := lively.closedWith(); len(got) != 0 {
		t.Errorf("a computer that just spoke was closed: %q", got)
	}
}

func TestCheckHeartbeatsLeavesEveryoneWithinTheLimit(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	l := &fakeLink{}
	r.online.Add(computers.NewMachine("m_1", "one", l))
	r.daemons(DaemonConfig{OfflineAfter: time.Hour}).CheckHeartbeats(context.Background())
	if got := l.closedWith(); len(got) != 0 {
		t.Errorf("closed with %q", got)
	}
}
