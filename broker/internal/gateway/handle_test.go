package gateway

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	pb "example.com/app/shared/gen/protocolv1"
)

func decide(md *pb.MachineDecide) *pb.Request {
	md.Machine = "m_1"
	return &pb.Request{Method: "machine.decide", Params: &pb.Request_MachineDecide{MachineDecide: md}}
}

func TestMachineDecideDoesEachPartOfTheDecision(t *testing.T) {
	t.Parallel()
	yes, no := true, false
	words := "the build box"
	cases := []struct {
		name string
		md   *pb.MachineDecide
		want []string
	}{
		{"approve", &pb.MachineDecide{Decision: "approve"}, []string{"DecideMachine u_ada m_1 approve"}},
		{"approve with a role", &pb.MachineDecide{Decision: "approve", Role: "coordinator"}, []string{
			"SetMachineRole u_ada m_1 coordinator", "DecideMachine u_ada m_1 approve",
		}},
		{"approve with an environment", &pb.MachineDecide{Decision: "approve", Env: "prod"}, []string{
			"ScopeMachine u_ada m_1 env=prod harnesses=[] scripts=-", "DecideMachine u_ada m_1 approve",
		}},
		{"approve with harnesses", &pb.MachineDecide{Decision: "approve", Harnesses: []string{"claude"}, HostScripts: &yes}, []string{
			"ScopeMachine u_ada m_1 env= harnesses=[claude] scripts=true", "DecideMachine u_ada m_1 approve",
		}},
		{"approve ignores what only an update sets", &pb.MachineDecide{Decision: "approve", HostScreen: &yes, Description: &words}, []string{
			"DecideMachine u_ada m_1 approve",
		}},
		{"update scopes and decides nothing", &pb.MachineDecide{Decision: "update"}, []string{
			"ScopeMachine u_ada m_1 env= harnesses=[] scripts=-",
		}},
		{"update with everything", &pb.MachineDecide{
			Decision: "update", Role: "worker", HostScreen: &yes, AgentsOnHost: &no, Description: &words, Labels: &pb.MachineLabels{}, Env: "dev", HostScripts: &no,
		}, []string{
			"SetMachineRole u_ada m_1 worker",
			"SetHostScreen u_ada m_1 screen=true agents=false",
			"DescribeMachine u_ada m_1 description=the build box labels=true",
			"ScopeMachine u_ada m_1 env=dev harnesses=[] scripts=false",
		}},
		{"update of the agents' screen alone", &pb.MachineDecide{Decision: "update", AgentsOnHost: &yes}, []string{
			"SetHostScreen u_ada m_1 screen=- agents=true", "ScopeMachine u_ada m_1 env= harnesses=[] scripts=-",
		}},
		{"update of the labels alone", &pb.MachineDecide{Decision: "update", Labels: &pb.MachineLabels{}}, []string{
			"DescribeMachine u_ada m_1 description=- labels=true", "ScopeMachine u_ada m_1 env= harnesses=[] scripts=-",
		}},
		{"revoke takes no role or scope", &pb.MachineDecide{Decision: "revoke", Role: "coordinator", Env: "prod", HostScreen: &yes}, []string{
			"DecideMachine u_ada m_1 revoke",
		}},
		{"an unknown decision is the host's to refuse", &pb.MachineDecide{Decision: "explode"}, []string{"DecideMachine u_ada m_1 explode"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			res, err := r.as(ada).handle(context.Background(), decide(c.md))
			if err != nil || res != nil {
				t.Fatalf("handle = (%v, %v), want a plain ok", res, err)
			}
			if got := r.host.all(); !slices.Equal(got, c.want) {
				t.Errorf("host calls = %q\nwant        %q", got, c.want)
			}
		})
	}
}

func TestMachineDecideStopsAtTheFirstRefusal(t *testing.T) {
	t.Parallel()
	yes := true
	words := "x"
	everything := func() *pb.MachineDecide {
		return &pb.MachineDecide{Decision: "update", Role: "worker", HostScreen: &yes, Description: &words}
	}
	approve := func() *pb.MachineDecide {
		return &pb.MachineDecide{Decision: "approve", Role: "worker", Env: "prod"}
	}
	cases := []struct {
		fails string
		md    *pb.MachineDecide
		last  int
	}{
		{"SetMachineRole", everything(), 1},
		{"SetHostScreen", everything(), 2},
		{"DescribeMachine", everything(), 3},
		{"ScopeMachine", everything(), 4},
		{"SetMachineRole", approve(), 1},
		{"ScopeMachine", approve(), 2},
		{"DecideMachine", approve(), 3},
	}
	for _, c := range cases {
		t.Run(c.md.Decision+" "+c.fails, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			refusal := errors.New("refused")
			r.host.fail = map[string]error{c.fails: refusal}
			if _, err := r.as(ada).handle(context.Background(), decide(c.md)); !errors.Is(err, refusal) {
				t.Fatalf("err = %v, want the host's refusal", err)
			}
			if got := r.host.all(); len(got) != c.last {
				t.Errorf("host calls = %q, want the %d up to the refusal", got, c.last)
			}
		})
	}
}

func TestRequestsTheHostAnswers(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		req  *pb.Request
		call string
		want *pb.Response
	}{
		{
			"setup code", &pb.Request{Params: &pb.Request_SetupCodeCreate{SetupCodeCreate: &pb.SetupCodeCreate{Name: "mini"}}}, "CreateSetupCode mini",
			&pb.Response{Result: &pb.Response_SetupCode{SetupCode: &pb.SetupCode{Code: "code-for-mini"}}},
		},
		{
			"computers", &pb.Request{Params: &pb.Request_MachineList{MachineList: &pb.MachineList{}}}, "Machines",
			&pb.Response{Result: &pb.Response_Machines{Machines: &pb.Machines{Machines: []*pb.Machine{{Id: "m_1"}, {Id: "m_2"}}}}},
		},
		{
			"open an editor", &pb.Request{Params: &pb.Request_EditorOpen{EditorOpen: &pb.EditorOpen{Machine: "m_1"}}}, "EditorOpen u_ada m_1",
			&pb.Response{Result: &pb.Response_EditorSession{EditorSession: &pb.EditorSession{Id: "ed_1", Machine: "m_1"}}},
		},
		{
			"repos", &pb.Request{Params: &pb.Request_RepoList{RepoList: &pb.RepoList{}}}, "RepoList",
			&pb.Response{Result: &pb.Response_Repos{Repos: &pb.Repos{}}},
		},
		{"register a device", &pb.Request{Params: &pb.Request_DeviceRegister{DeviceRegister: &pb.DeviceRegister{Token: "tok"}}}, "RegisterDevice u_ada tok", nil},
		{
			"the key a computer takes sealed messages on", &pb.Request{Params: &pb.Request_BackupBox{BackupBox: &pb.BackupBox{Machine: "m_2"}}}, "BoxKey m_2",
			&pb.Response{Result: &pb.Response_BoxKey{BoxKey: &pb.BoxKey{Machine: "m_2"}}},
		},
		{
			"restore a backup", &pb.Request{Params: &pb.Request_BackupRestore{BackupRestore: &pb.BackupRestore{Project: "p_1", Machine: "m_2"}}}, "RestoreBackup u_ada p_1 on m_2",
			&pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}},
		},
		{
			"backups", &pb.Request{Params: &pb.Request_BackupList{BackupList: &pb.BackupList{}}}, "Backups",
			&pb.Response{Result: &pb.Response_Backups{Backups: &pb.Backups{PublicKey: "age1key"}}},
		},
		{
			"save settings", &pb.Request{Params: &pb.Request_SettingsSet{SettingsSet: &pb.Settings{TimeZone: "Asia/Ho_Chi_Minh"}}}, "SaveSettings Asia/Ho_Chi_Minh",
			&pb.Response{Result: &pb.Response_Settings{Settings: &pb.Settings{TimeZone: "Asia/Ho_Chi_Minh"}}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			res, err := r.as(ada).handle(context.Background(), c.req)
			if err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(res, c.want) {
				t.Errorf("response = %v\nwant       %v", res, c.want)
			}
			if got := r.host.all(); !slices.Equal(got, []string{c.call}) {
				t.Errorf("host calls = %q, want [%q]", got, c.call)
			}
			if got := r.project.all(); len(got) != 0 {
				t.Errorf("the project side was asked too: %q", got)
			}

			refused := newRig(t)
			refusal := errors.New("refused")
			name, _, _ := strings.Cut(c.call, " ")
			refused.host.fail = map[string]error{name: refusal}
			if _, err := refused.as(ada).handle(context.Background(), c.req); !errors.Is(err, refusal) {
				t.Errorf("err = %v, want the host's refusal", err)
			}
		})
	}
}

func TestSettingsGetMarksTheHostsThatAreNotSignedIn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.host.settings = &pb.Settings{TimeZone: "UTC", CoordinatorHosts: []*pb.CoordinatorHost{
		{Harness: "claude", NoLogin: true}, {Harness: "codex"}, {Harness: "gemini", NoLogin: true},
	}}
	r.host.signedIn = map[string]bool{"claude": true}
	res, err := r.as(ada).handle(context.Background(), &pb.Request{Params: &pb.Request_SettingsGet{SettingsGet: &pb.SettingsGet{}}})
	if err != nil {
		t.Fatal(err)
	}
	st := res.GetSettings()
	if st.GetTimeZone() != "UTC" || len(st.GetCoordinatorHosts()) != 3 {
		t.Fatalf("settings = %v", st)
	}
	for i, want := range []bool{false, true, true} {
		if got := st.CoordinatorHosts[i].NoLogin; got != want {
			t.Errorf("%s: no_login = %v, want %v", st.CoordinatorHosts[i].Harness, got, want)
		}
	}
}

func TestBackupKeySetAnswersWithTheBackups(t *testing.T) {
	t.Parallel()
	req := &pb.Request{Params: &pb.Request_BackupKeySet{BackupKeySet: &pb.BackupKeySet{PublicKey: "age1new"}}}
	r := newRig(t)
	res, err := r.as(ada).handle(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if res.GetBackups().GetPublicKey() != "age1key" {
		t.Errorf("response = %v, want the list of backups", res)
	}
	if got := r.host.all(); !slices.Equal(got, []string{"SetBackupKey u_ada age1new", "Backups"}) {
		t.Errorf("host calls = %q", got)
	}

	refused := newRig(t)
	refusal := errors.New("not a key")
	refused.host.fail = map[string]error{"SetBackupKey": refusal}
	if res, err := refused.as(ada).handle(context.Background(), req); !errors.Is(err, refusal) || res != nil {
		t.Errorf("handle = (%v, %v), want only the refusal", res, err)
	}
	if got := refused.host.all(); len(got) != 1 {
		t.Errorf("host calls = %q: the backups were listed after the key was refused", got)
	}
}

func TestEditorCloseOfAnEditorThatIsNotYours(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	_, err := r.as(ada).handle(context.Background(), &pb.Request{Params: &pb.Request_EditorClose{EditorClose: &pb.EditorClose{Id: "ed_none"}}})
	_ = wantCode(t, err, "not_found")
}

func TestRelayCallWithNothingToAsk(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	_, err := r.as(ada).handle(context.Background(), &pb.Request{Params: &pb.Request_RelayCall{RelayCall: &pb.RelayCall{Project: "p_1"}}})
	_ = wantCode(t, err, "bad_request")
	_, err = r.as(ada).handle(context.Background(), &pb.Request{Params: &pb.Request_RelayCall{RelayCall: &pb.RelayCall{
		Project: "p_1", Call: &pb.RelayCall_Request{Request: []byte("wrapped")},
	}}})
	_ = wantCode(t, err, "forbidden")
}

func TestUnsubscribeFromNothingIsOK(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	res, err := r.as(ada).handle(context.Background(), &pb.Request{Params: &pb.Request_Unsubscribe{Unsubscribe: &pb.Unsubscribe{Streams: []string{"chat:p_1", ""}}}})
	if res != nil || err != nil {
		t.Errorf("handle = (%v, %v)", res, err)
	}
}

func TestEverythingElseGoesToTheProjectSide(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.as(ada)
	want := &pb.Response{Result: &pb.Response_Projects{Projects: &pb.Projects{Projects: []*pb.Project{{Id: "p_1"}}}}}
	refusal := errors.New("the project side refused")
	var gotWho auth.Identity
	var gotViewer desktops.Viewer
	r.project.request = func(who auth.Identity, viewer desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
		gotWho, gotViewer = who, viewer
		if req.GetChatSend() != nil {
			return nil, true, refusal
		}
		return want, true, nil
	}
	req := &pb.Request{Method: "project.list", Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}}
	res, err := a.handle(context.Background(), req)
	if err != nil || !proto.Equal(res, want) {
		t.Errorf("handle = (%v, %v), want the project side's answer", res, err)
	}
	if gotWho.UserID != ada.UserID || gotWho.Name != ada.Name {
		t.Errorf("the project side was asked as %+v", gotWho)
	}
	if gotViewer == nil || gotViewer.ViewerID() != "v_test" || gotViewer.Who().UserID != ada.UserID {
		t.Errorf("viewer = %v, want this session", gotViewer)
	}
	_, err = a.handle(context.Background(), &pb.Request{Params: &pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: "p_1"}}})
	if !errors.Is(err, refusal) {
		t.Errorf("err = %v, want the project side's refusal", err)
	}
	if got := r.host.all(); len(got) != 0 {
		t.Errorf("host calls = %q, want none", got)
	}
}

func TestARequestNobodyTakesIsForbidden(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, req := range []*pb.Request{
		{Method: "run.events", Params: &pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: "r_1"}}},
		{Method: "daemon.hello", Params: &pb.Request_DaemonHello{DaemonHello: &pb.DaemonHello{}}},
		{Method: "nothing"},
		{},
	} {
		res, err := r.as(ada).handle(context.Background(), req)
		we := wantCode(t, err, "forbidden")
		if res != nil {
			t.Errorf("%q: response = %v", req.Method, res)
		}
		if want := req.Method + " is not an app method"; we.Message != want {
			t.Errorf("message = %q, want %q", we.Message, want)
		}
	}
}
