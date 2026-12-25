package side

import (
	"context"
	"testing"

	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestFromMachineLeavesControlSideRequestsToTheControlSide(t *testing.T) {
	t.Parallel()
	s := unitSide(fakeDB{})
	d := computers.NewMachine("m1", "one", nil)
	for _, req := range []*pb.Request{
		{},
		{Params: &pb.Request_DaemonHello{DaemonHello: &pb.DaemonHello{}}},
		{Params: &pb.Request_ModelsReport{ModelsReport: &pb.ModelsReport{}}},
		{Params: &pb.Request_RelayReply{RelayReply: &pb.RelayReply{}}},
		{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p1", Text: "hi"}}},
		{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Run: "run_1"}}},
		{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{}}},
	} {
		res, ok, err := s.FromMachine(context.Background(), d, req)
		if res != nil || ok || err != nil {
			t.Errorf("%T: got %v, %v, %v; want it left alone", req.Params, res, ok, err)
		}
	}
}

func TestFromMachineRefusesTheSignInOfAnUnknownWake(t *testing.T) {
	t.Parallel()
	req := &pb.Request{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Run: "wk_1"}}}
	res, ok, err := unitSide(fakeDB{}).FromMachine(context.Background(), computers.NewMachine("m1", "one", nil), req)
	if res != nil || !ok || codeOf(err) != "forbidden" {
		t.Fatalf("got %v, %v, %v; want it answered with forbidden", res, ok, err)
	}
}

func TestFromMachineRefusesARunThatIsNotTheComputers(t *testing.T) {
	t.Parallel()
	s := unitSide(fakeDB{})
	d := computers.NewMachine("m1", "one", nil)
	for _, req := range []*pb.Request{
		{Params: &pb.Request_RunAccept{RunAccept: &pb.RunAccept{Run: "run_nowhere"}}},
		{Params: &pb.Request_RunFinish{RunFinish: &pb.RunFinish{Run: "run_nowhere"}}},
		{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: "run_nowhere"}}},
		{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{}}},
		{Params: &pb.Request_ApprovalAsk{ApprovalAsk: &pb.ApprovalAsk{Run: "run_nowhere"}}},
		{Params: &pb.Request_AgentTool{AgentTool: &pb.AgentToolCall{Run: "run_nowhere", Tool: "react"}}},
		{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &pb.GitCredentialGet{Run: "run_nowhere"}}},
	} {
		res, ok, err := s.FromMachine(context.Background(), d, req)
		if res != nil || !ok || codeOf(err) != "not_found" {
			t.Errorf("%T: got %v, %v, %v; want it answered with not_found", req.Params, res, ok, err)
		}
	}
}
