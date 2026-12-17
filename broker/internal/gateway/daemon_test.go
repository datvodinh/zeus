package gateway

import (
	"context"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func (r *rig) daemons(cfg DaemonConfig) *Daemons {
	return NewDaemons(cfg, r.app.q, nil, r.online, nil, nil, quiet(), r.app.Parts, nil)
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
