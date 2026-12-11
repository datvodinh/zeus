package gateway

import (
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestAskedNamesWhatAnAppRequestIsAbout(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		req      *pb.Request
		kind, id string
	}{
		{"no params", &pb.Request{Method: "x"}, "", ""},
		{"project update", &pb.Request{Params: &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: "p_1"}}}, "project", "p_1"},
		{"project flags", &pb.Request{Params: &pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: "p_2"}}}, "project", "p_2"},
		{"project delete", &pb.Request{Params: &pb.Request_ProjectDelete{ProjectDelete: &pb.ProjectDelete{Id: "p_3"}}}, "project", "p_3"},
		{"approval resolve", &pb.Request{Params: &pb.Request_ApprovalResolve{ApprovalResolve: &pb.ApprovalResolve{Id: "ap_1"}}}, "approval", "ap_1"},
		{"question answer", &pb.Request{Params: &pb.Request_QuestionAnswer{QuestionAnswer: &pb.QuestionAnswer{Id: "q_1"}}}, "question", "q_1"},
		{"schedule act", &pb.Request{Params: &pb.Request_ScheduleAct{ScheduleAct: &pb.ScheduleAct{Id: "sc_1"}}}, "schedule", "sc_1"},
		{"schedule runs", &pb.Request{Params: &pb.Request_ScheduleRuns{ScheduleRuns: &pb.ScheduleRuns{Id: "sc_2"}}}, "schedule", "sc_2"},
		{"schedule set names its project", &pb.Request{Params: &pb.Request_ScheduleSet{ScheduleSet: &pb.ScheduleSet{Schedule: &pb.Schedule{Id: "sc_3", Project: "p_3"}}}}, "project", "p_3"},
		{"schedule set with no schedule", &pb.Request{Params: &pb.Request_ScheduleSet{ScheduleSet: &pb.ScheduleSet{}}}, "project", ""},
		{"spawn from a thread", &pb.Request{Params: &pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{FromThread: "t_1"}}}, "thread", "t_1"},
		{"spawn in a project", &pb.Request{Params: &pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{Project: "p_4", FromThread: "t_1"}}}, "project", "p_4"},
		{"spawn from nowhere", &pb.Request{Params: &pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{}}}, "thread", ""},
		{"a project field", &pb.Request{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p_5", Text: "hi"}}}, "project", "p_5"},
		{"a thread field", &pb.Request{Params: &pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: "t_2"}}}, "thread", "t_2"},
		{"thread over stream", &pb.Request{Params: &pb.Request_MessageForward{MessageForward: &pb.MessageForward{Stream: "chat:p_6", Thread: "t_3"}}}, "thread", "t_3"},
		{"a chat stream", &pb.Request{Params: &pb.Request_MessageReact{MessageReact: &pb.MessageReact{Stream: "chat:p_6"}}}, "project", "p_6"},
		{"a thread stream", &pb.Request{Params: &pb.Request_MessageDelete{MessageDelete: &pb.MessageDelete{Stream: "thread:t_4"}}}, "thread", "t_4"},
		{"a stream of no project", &pb.Request{Params: &pb.Request_MessageDelete{MessageDelete: &pb.MessageDelete{Stream: "inbox"}}}, "", ""},
		{"an empty project field", &pb.Request{Params: &pb.Request_ThreadList{ThreadList: &pb.ThreadList{}}}, "", ""},
		{"a request that names nothing", &pb.Request{Params: &pb.Request_UsageList{UsageList: &pb.UsageList{}}}, "", ""},
		{"a run is not what an app request is about", &pb.Request{Params: &pb.Request_ScreenWatch{ScreenWatch: &pb.ScreenWatch{Run: "r_1"}}}, "", ""},
		{"a list of streams is not a stream", &pb.Request{Params: &pb.Request_Subscribe{Subscribe: &pb.Subscribe{Streams: []*pb.StreamCursor{{Stream: "chat:p_1"}}}}}, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if kind, id := asked(c.req); kind != c.kind || id != c.id {
				t.Errorf("asked = (%q, %q), want (%q, %q)", kind, id, c.kind, c.id)
			}
		})
	}
}

func TestOfStream(t *testing.T) {
	t.Parallel()
	cases := []struct{ stream, kind, id string }{
		{"chat:p_1", "project", "p_1"},
		{"files:p_1", "project", "p_1"},
		{"schedules:p_1", "project", "p_1"},
		{"thread:t_1", "thread", "t_1"},
		{"thread:a:b", "thread", "a:b"},
		{"chat:", "project", ""},
		{"inbox", "", ""},
		{"fleet", "", ""},
		{"projects", "", ""},
		{"", "", ""},
		{":p_1", "", ""},
		{"run:r_1", "", ""},
		{"Chat:p_1", "", ""},
	}
	for _, c := range cases {
		if kind, id := ofStream(c.stream); kind != c.kind || id != c.id {
			t.Errorf("ofStream(%q) = (%q, %q), want (%q, %q)", c.stream, kind, id, c.kind, c.id)
		}
	}
}

func TestParamsIsTheMessageARequestCarries(t *testing.T) {
	t.Parallel()
	if m := params(&pb.Request{}); m != nil {
		t.Errorf("params of a request with none = %v", m)
	}
	m := params(&pb.Request{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p_1"}}})
	if m == nil || m.Descriptor().Name() != "ChatSend" {
		t.Fatalf("params = %v, want the ChatSend", m)
	}
	// A variant set to nil still names its message; reading it gives the empty one.
	if m := params(&pb.Request{Params: &pb.Request_ChatSend{}}); m == nil || m.IsValid() {
		t.Errorf("params of a nil variant = %v, want an invalid (empty) message", m)
	}
}

func TestAskedOnANilVariantDoesNotPanic(t *testing.T) {
	t.Parallel()
	for _, req := range []*pb.Request{
		{Params: &pb.Request_ChatSend{}},
		{Params: &pb.Request_ProjectUpdate{}},
		{Params: &pb.Request_ScheduleSet{}},
		{Params: &pb.Request_ThreadSpawn{}},
		{Params: &pb.Request_MessageReact{}},
	} {
		if _, id := asked(req); id != "" {
			t.Errorf("asked(%v) named %q", req, id)
		}
	}
	for _, req := range []*pb.Request{
		{Params: &pb.Request_WakeDone{}},
		{Params: &pb.Request_LoginReport{}},
		{Params: &pb.Request_GitCredentialGet{}},
		{Params: &pb.Request_RunEvents{}},
	} {
		if _, id := madeBy(req); id != "" {
			t.Errorf("madeBy(%v) named %q", req, id)
		}
	}
}

func TestMadeByNamesWhatAComputersRequestIsAbout(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		req      *pb.Request
		kind, id string
	}{
		{"no params", &pb.Request{}, "", ""},
		{"wake done", &pb.Request{Params: &pb.Request_WakeDone{WakeDone: &pb.WakeDone{Wake: "wk_1"}}}, "wake", "wk_1"},
		{"coordinator tool", &pb.Request{Params: &pb.Request_CoordTool{CoordTool: &pb.CoordToolCall{Wake: "wk_2", Project: "p_1"}}}, "wake", "wk_2"},
		{"coordinator events", &pb.Request{Params: &pb.Request_CoordEvents{CoordEvents: &pb.CoordEvents{Wake: "wk_3"}}}, "wake", "wk_3"},
		{"diff report", &pb.Request{Params: &pb.Request_DiffReport{DiffReport: &pb.DiffReport{Id: "df_1"}}}, "diff", "df_1"},
		{"a node's answer", &pb.Request{Params: &pb.Request_CapabilityResult{CapabilityResult: &pb.CapabilityResult{Call: "cc_1"}}}, "capability", "cc_1"},
		{"a run's sign-in is the control side's", &pb.Request{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Run: "r_1"}}}, "", ""},
		{"a sign-in with no run", &pb.Request{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{}}}, "", ""},
		{"a coordinator turn's sign-in", &pb.Request{Params: &pb.Request_LoginReport{LoginReport: &pb.LoginReport{Run: "wk_4"}}}, "wake", "wk_4"},
		{"a clone's credential", &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &pb.GitCredentialGet{Project: "p_2", Run: "r_2"}}}, "project", "p_2"},
		{"a run's credential", &pb.Request{Params: &pb.Request_GitCredentialGet{GitCredentialGet: &pb.GitCredentialGet{Run: "r_2"}}}, "run", "r_2"},
		{"a run field", &pb.Request{Params: &pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: "r_3"}}}, "run", "r_3"},
		{"a run field that is a wake", &pb.Request{Params: &pb.Request_LeaseGet{LeaseGet: &pb.LeaseGet{Run: "wk_5"}}}, "wake", "wk_5"},
		{"an empty run field", &pb.Request{Params: &pb.Request_RunFinish{RunFinish: &pb.RunFinish{}}}, "run", ""},
		{"a request with no run", &pb.Request{Params: &pb.Request_Heartbeat{Heartbeat: &pb.Heartbeat{Runs: []string{"r_1"}}}}, "", ""},
		{"a relay answer", &pb.Request{Params: &pb.Request_RelayReply{RelayReply: &pb.RelayReply{Id: "rl_1"}}}, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if kind, id := madeBy(c.req); kind != c.kind || id != c.id {
				t.Errorf("madeBy = (%q, %q), want (%q, %q)", kind, id, c.kind, c.id)
			}
		})
	}
}
