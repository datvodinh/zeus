package side

import (
	"context"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestRequestLeavesControlSideRequestsToTheControlSide(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	for _, req := range []*pb.Request{
		{},
		{Params: &pb.Request_Subscribe{Subscribe: &pb.Subscribe{}}},
		{Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}},
		{Params: &pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}},
		{Params: &pb.Request_CredentialList{CredentialList: &pb.CredentialList{}}},
		{Params: &pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{}}},
		{Params: &pb.Request_ModelsList{ModelsList: &pb.ModelsList{}}},
		{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{}}},
		{Params: &pb.Request_WakeDone{WakeDone: &pb.WakeDone{Wake: "wk_1"}}},
	} {
		res, ok, err := s.Request(context.Background(), ada, nil, req)
		if res != nil || ok || err != nil {
			t.Errorf("%T: got %v, %v, %v; want it left alone", req.Params, res, ok, err)
		}
	}
}

func TestRequestAnswersItsOwnRequestsEvenWithARefusal(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		req  *pb.Request
		code string
	}{
		{"chat with no text", &pb.Request{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p1", Text: "  "}}}, "bad_request"},
		{"chat in no project", &pb.Request{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "nowhere", Text: "hi"}}}, "not_found"},
		{"reaction outside the five", &pb.Request{Params: &pb.Request_MessageReact{MessageReact: &pb.MessageReact{Stream: "chat:p1", Message: "m1", Emoji: "x", On: true}}}, "bad_request"},
		{"edit to nothing", &pb.Request{Params: &pb.Request_MessageEdit{MessageEdit: &pb.MessageEdit{Stream: "chat:p1", Message: "m1"}}}, "bad_request"},
		{"delete on no stream", &pb.Request{Params: &pb.Request_MessageDelete{MessageDelete: &pb.MessageDelete{Stream: "inbox", Message: "m1"}}}, "bad_request"},
		{"forward from no project", &pb.Request{Params: &pb.Request_MessageForward{MessageForward: &pb.MessageForward{Stream: "chat:nowhere", Message: "m1"}}}, "not_found"},
		{"pull request of no thread", &pb.Request{Params: &pb.Request_ThreadDiff{ThreadDiff: &pb.ThreadDiff{Thread: "nowhere"}}}, "not_found"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s, _ := unitSide(fakeDB{})
			res, ok, err := s.Request(context.Background(), ada, nil, c.req)
			if res != nil || !ok || codeOf(err) != c.code {
				t.Fatalf("got %v, %v, %v; want it answered with %s", res, ok, err, c.code)
			}
		})
	}
}

func TestRequestPassesOnAStoreFailure(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	for _, req := range []*pb.Request{
		{Params: &pb.Request_ThreadList{ThreadList: &pb.ThreadList{Project: "p1"}}},
		{Params: &pb.Request_OutputList{OutputList: &pb.OutputList{Project: "p1"}}},
		{Params: &pb.Request_NodeCalls{NodeCalls: &pb.NodeCalls{Machine: "m1"}}},
	} {
		res, ok, err := s.Request(context.Background(), ada, nil, req)
		if res != nil || !ok || err == nil {
			t.Errorf("%T: got %v, %v, %v; want the store's error", req.Params, res, ok, err)
		}
	}
}

func TestRequestListsWhatAnEmptyStoreHolds(t *testing.T) {
	t.Parallel()
	s, _ := unitSide(fakeDB{})
	res, ok, err := s.Request(context.Background(), ada, nil, &pb.Request{Params: &pb.Request_AgentList{AgentList: &pb.AgentList{}}})
	if !ok || err != nil || res.GetAgents() == nil {
		t.Fatalf("agents: got %v, %v, %v", res, ok, err)
	}
	res, ok, err = s.Request(context.Background(), ada, nil, &pb.Request{Params: &pb.Request_RuleList{RuleList: &pb.RuleList{}}})
	if !ok || err != nil || res.GetRules() == nil {
		t.Fatalf("rules: got %v, %v, %v", res, ok, err)
	}
}

// The broker answers none of a project's requests itself: it asks Answers which they are.
func TestAnswersNamesTheProjectSidesRequests(t *testing.T) {
	for _, req := range []*pb.Request{
		{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{}}},
		{Params: &pb.Request_ThreadDiff{ThreadDiff: &pb.ThreadDiff{}}},
		{Params: &pb.Request_DesktopClose{DesktopClose: &pb.DesktopClose{}}},
	} {
		if !Answers(req) {
			t.Errorf("Answers(%T) = false", req.Params)
		}
	}
	for _, req := range []*pb.Request{{}, {Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}}} {
		if Answers(req) {
			t.Errorf("Answers(%T) = true", req.Params)
		}
	}
}
