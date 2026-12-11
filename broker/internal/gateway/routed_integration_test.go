//go:build integration

package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/broker/internal/gateway/relay"
	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// world is the router over the real store: real homes and relay, and a project side that answers as told.
type world struct {
	r     *Routed
	fl    *homestest.Fleet
	relay *relay.Service
	local *fakeProject
	pool  *pgxpool.Pool
}

func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	fl := homestest.New(pool)
	w := &world{fl: fl, pool: pool, local: &fakeProject{}, relay: relay.New(store.New(pool), fakeSigner{}, fl.Online, 0)}
	w.r = &Routed{Local: w.local, Homes: fl.Homes, Relay: w.relay, PickHost: func(context.Context) string { return "" }}
	return w
}

// far is a computer that holds projects and answers the app requests the broker passes to it.
type far struct {
	mu    sync.Mutex
	asked []*pb.Request
	users []string
}

func (w *world) computer(t *testing.T, answer func(req *pb.Request) *pb.Response) *far {
	t.Helper()
	f := &far{}
	const id = "m1"
	c := w.fl.Connect(t, id, nil)
	c.Events(func(ev *pb.Event) {
		rr := ev.GetRelayRequest()
		if rr == nil {
			return
		}
		call := &pb.RelayCall{}
		req := &pb.Request{}
		if proto.Unmarshal(rr.Call, call) != nil || proto.Unmarshal(call.GetRequest(), req) != nil {
			_ = w.relay.Reply(id, &pb.RelayReply{Id: rr.Id, Result: &pb.RelayResult{}})
			return
		}
		f.mu.Lock()
		f.asked, f.users = append(f.asked, req), append(f.users, call.UserName+" "+call.Project)
		f.mu.Unlock()
		body, _ := proto.Marshal(answer(req))
		_ = w.relay.Reply(id, &pb.RelayReply{Id: rr.Id, Result: &pb.RelayResult{Result: &pb.RelayResult_Response{Response: body}}})
	})
	c.Open(t, 1)
	return f
}

func (f *far) requests() []*pb.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*pb.Request(nil), f.asked...)
}

func projectsOf(ps ...*pb.Project) *pb.Response {
	return &pb.Response{Result: &pb.Response_Projects{Projects: &pb.Projects{Projects: ps}}}
}

func idsOf(res *pb.Response) []string {
	var out []string
	for _, p := range res.GetProjects().GetProjects() {
		out = append(out, p.Id)
	}
	return out
}

func (w *world) ask(t *testing.T, req *pb.Request) (*pb.Response, bool, error) {
	t.Helper()
	return w.r.Request(t.Context(), ada, nil, req)
}

func TestARequestAboutAProjectOnAComputerIsAnsweredByThatComputer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.local.request = func(auth.Identity, desktops.Viewer, *pb.Request) (*pb.Response, bool, error) {
		t.Error("the broker's own project side was asked about a project it does not hold")
		return nil, true, nil
	}
	w.fl.Hold(t, "m1", &pb.Project{Id: "p1", Name: "Far"})
	want := &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}
	f := w.computer(t, func(*pb.Request) *pb.Response { return want })
	req := &pb.Request{Params: &pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: "p1"}}}

	res, ok, err := w.ask(t, req)

	if err != nil || !ok || !proto.Equal(res, want) {
		t.Fatalf("Request = (%v, %v, %v), want the computer's answer", res, ok, err)
	}
	got := f.requests()
	if len(got) != 1 || !proto.Equal(got[0], req) {
		t.Fatalf("the computer was asked %v, want the request as it came", got)
	}
	if f.users[0] != ada.Name+" p1" {
		t.Fatalf("the call names %q, want the person who asks and the project", f.users[0])
	}
}

func TestARequestAboutAProjectWhoseComputerIsAwayIsUnavailable(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.local.request = func(auth.Identity, desktops.Viewer, *pb.Request) (*pb.Response, bool, error) {
		t.Error("the broker answered for a project it does not hold")
		return nil, true, nil
	}
	w.fl.Hold(t, "m1", &pb.Project{Id: "p1"})

	_, ok, err := w.ask(t, &pb.Request{Params: &pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: "p1"}}})

	if we := wantCode(t, err, "unavailable"); !ok || we.Reason != "away" {
		t.Fatalf("ok = %v, reason = %q; want an answer that says the computer is away", ok, we.Reason)
	}
}

func TestARequestAboutAProjectOnItsWayToAComputerSaysItIsMoving(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fl.Homes.SetMoving("p1", true)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, ok, err := w.r.Request(ctx, ada, nil, &pb.Request{Params: &pb.Request_ProjectFlags{ProjectFlags: &pb.ProjectFlags{Id: "p1"}}})

	if we := wantCode(t, err, "unavailable"); !ok || we.Reason != "moving" {
		t.Fatalf("ok = %v, reason = %q; want moving", ok, we.Reason)
	}
}

func TestTheListOfProjectsIsTheBrokersOwnEachComputersAndTheAwayOnes(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.local.request = func(auth.Identity, desktops.Viewer, *pb.Request) (*pb.Response, bool, error) {
		return projectsOf(&pb.Project{Id: "own-old", CreatedMs: 10}, &pb.Project{Id: "moving", CreatedMs: 5}, &pb.Project{Id: "own-pinned", Pinned: true, CreatedMs: 1}), true, nil
	}
	w.fl.Hold(t, "m1", &pb.Project{Id: "far", Name: "Far"})
	w.fl.Hold(t, "m1", &pb.Project{Id: "moving", Name: "Moving"})
	w.fl.Hold(t, "m-away", &pb.Project{Id: "away", Name: "Away", CreatedMs: 20})
	w.fl.Hold(t, "m-away", &pb.Project{Id: "away-archived", Archived: true})
	w.computer(t, func(*pb.Request) *pb.Response {
		return projectsOf(&pb.Project{Id: "far", LastMessage: &pb.LastMessage{AtMs: 30}}, &pb.Project{Id: "moving", Name: "from its computer", CreatedMs: 5})
	})

	res, ok, err := w.ask(t, &pb.Request{Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}})

	if err != nil || !ok {
		t.Fatalf("Request: %v, %v", ok, err)
	}
	if got, want := idsOf(res), []string{"own-pinned", "far", "away", "own-old", "moving"}; !equal(got, want) {
		t.Fatalf("projects = %v, want %v: pinned first, then the latest message or creation first", got, want)
	}
	for _, p := range res.GetProjects().GetProjects() {
		switch p.Id {
		case "moving":
			if p.Name != "from its computer" {
				t.Errorf("a project in both answers shows the broker's row, want its computer's")
			}
		case "away":
			if p.CoordinatorState != "away" {
				t.Errorf("the away project's state = %q", p.CoordinatorState)
			}
		}
	}
}

func TestANodesCallsAreTheLatestOfTheBrokersAndEachComputers(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.local.request = func(auth.Identity, desktops.Viewer, *pb.Request) (*pb.Response, bool, error) {
		return nodeCalls(30, 10), true, nil
	}
	w.fl.Hold(t, "m1", &pb.Project{Id: "far", Name: "Far"})
	f := w.computer(t, func(*pb.Request) *pb.Response { return nodeCalls(20) })
	req := &pb.Request{Params: &pb.Request_NodeCalls{NodeCalls: &pb.NodeCalls{Machine: "m_node"}}}

	res, ok, err := w.ask(t, req)

	if err != nil || !ok {
		t.Fatalf("Request: %v, %v", ok, err)
	}
	var at []int64
	for _, c := range res.GetNodeCalls().GetCalls() {
		at = append(at, c.AtMs)
	}
	if len(at) != 3 || at[0] != 30 || at[1] != 20 || at[2] != 10 {
		t.Fatalf("calls at %v, want the broker's and the computer's, newest first", at)
	}
	if got := f.requests(); len(got) != 1 || !proto.Equal(got[0], req) {
		t.Fatalf("the computer was asked %v, want the request as it came", got)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestARepositoryBelongsToOneProjectWhereverItsRecordsAre(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	var passed []string
	w.local.request = func(_ auth.Identity, _ desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
		switch p := req.Params.(type) {
		case *pb.Request_ProjectList:
			if p.ProjectList.Archived {
				return projectsOf(&pb.Project{Id: "own-archived", Repository: "acme/old"}), true, nil
			}
			return projectsOf(&pb.Project{Id: "own", Repository: "acme/app"}), true, nil
		case *pb.Request_RepositoryList:
			return &pb.Response{Result: &pb.Response_Repositories{Repositories: &pb.Repositories{Repositories: []*pb.Repository{{Name: "acme/app"}, {Name: "acme/far"}, {Name: "acme/free"}}}}}, true, nil
		case *pb.Request_ProjectCreate:
			passed = append(passed, "create "+p.ProjectCreate.Repository)
		case *pb.Request_ProjectUpdate:
			passed = append(passed, "update "+p.ProjectUpdate.Id)
		}
		return &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}, true, nil
	}
	w.fl.Hold(t, "m-away", &pb.Project{Id: "far", Repository: "acme/far"})
	create := func(repo string) error {
		_, _, err := w.ask(t, &pb.Request{Params: &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "New", Repository: repo}}})
		return err
	}

	_ = wantCode(t, create("acme/app"), "repository_taken")
	_ = wantCode(t, create(" Acme/Far.git "), "repository_taken")
	_ = wantCode(t, create("acme/old"), "repository_taken")
	if err := create("acme/free"); err != nil {
		t.Fatalf("a free repository was refused: %v", err)
	}
	_, _, err := w.ask(t, &pb.Request{Params: &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: "own", Repository: "acme/app"}}})
	if err != nil {
		t.Fatalf("a project was refused its own repository: %v", err)
	}
	_, _, err = w.ask(t, &pb.Request{Params: &pb.Request_ProjectUpdate{ProjectUpdate: &pb.ProjectUpdate{Id: "own", Repository: "acme/far"}}})
	_ = wantCode(t, err, "repository_taken")
	if !equal(passed, []string{"create acme/free", "update own"}) {
		t.Fatalf("the project side got %v, want only what was not refused", passed)
	}

	res, ok, err := w.ask(t, &pb.Request{Params: &pb.Request_RepositoryList{RepositoryList: &pb.RepositoryList{}}})
	if err != nil || !ok {
		t.Fatalf("RepositoryList: %v, %v", ok, err)
	}
	taken := map[string]string{}
	for _, r := range res.GetRepositories().GetRepositories() {
		taken[r.Name] = r.TakenBy
	}
	if taken["acme/app"] != "own" || taken["acme/far"] != "far" || taken["acme/free"] != "" {
		t.Fatalf("taken by = %v", taken)
	}
}

func TestANewProjectIsMadeOnTheComputerNamedForItsCoordinatorAndWrittenDownThere(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.r.NewOnHost = true
	w.local.request = func(_ auth.Identity, _ desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
		if req.GetProjectCreate() != nil {
			t.Error("the broker made the project in its own records")
		}
		return projectsOf(), true, nil
	}
	f := w.computer(t, func(req *pb.Request) *pb.Response {
		if c := req.GetProjectCreate(); c != nil {
			return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: &pb.Project{Id: "p-new", Name: c.Name, CoordinatorMachine: c.CoordinatorMachine}}}}
		}
		return projectsOf()
	})

	res, ok, err := w.ask(t, &pb.Request{Params: &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "New", CoordinatorMachine: "m1"}}})
	if err != nil || !ok || res.GetProject().GetProject().GetId() != "p-new" {
		t.Fatalf("Request = (%v, %v, %v)", res, ok, err)
	}
	if got := w.fl.Homes.Owner(t.Context(), "project", "p-new"); got != "m1" {
		t.Fatalf("the project's home is %q, want m1", got)
	}
	held := w.fl.Homes.HeldProjects(t.Context())
	if len(held) != 1 || held[0].Project != "p-new" || held[0].Machine != "m1" || held[0].Coordinator != "m1" {
		t.Fatalf("held = %+v", held)
	}

	w.r.PickHost = func(context.Context) string { return "m1" }
	if _, _, err := w.ask(t, &pb.Request{Params: &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "Unnamed"}}}); err != nil {
		t.Fatalf("create with no computer named: %v", err)
	}
	var last *pb.ProjectCreate
	for _, r := range f.requests() {
		if c := r.GetProjectCreate(); c != nil {
			last = c
		}
	}
	if last == nil || last.Name != "Unnamed" || last.CoordinatorMachine != "m1" {
		t.Fatalf("the computer was asked to create %v, want the picked computer named", last)
	}
}

func TestANewProjectStaysWithTheBrokerOnlyWhenRecordsOnHostIsOff(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	made := 0
	w.local.request = func(_ auth.Identity, _ desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
		if req.GetProjectCreate() != nil {
			made++
		}
		return projectsOf(), true, nil
	}
	w.computer(t, func(*pb.Request) *pb.Response { return projectsOf() })
	create := &pb.Request{Params: &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "New", CoordinatorMachine: "m1"}}}
	if _, _, err := w.ask(t, create); err != nil || made != 1 {
		t.Fatalf("with records on host off: made %d here, %v", made, err)
	}
}

// T8.1 in the broker: with no computer that can take a new project, or one named that does not wake, the project is
// refused in the words the apps show, and nothing is made anywhere.
func TestANewProjectNeedsAComputer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	made := 0
	w.local.request = func(_ auth.Identity, _ desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
		if req.GetProjectCreate() != nil {
			made++
		}
		return projectsOf(), true, nil
	}
	w.r.NewOnHost, w.r.WakeWait = true, 300*time.Millisecond
	w.r.MachineName = func(_ context.Context, id string) string { return map[string]string{"m2": "linux-01"}[id] }
	for _, c := range []struct {
		named, reason, message string
	}{
		{"", "no_host", "Pair a computer that can run a coordinator first"},
		{"m2", "away", "linux-01 is offline: choose another computer or wait for it"},
		{"m3", "away", "m3 is offline: choose another computer or wait for it"},
	} {
		_, ok, err := w.ask(t, &pb.Request{Params: &pb.Request_ProjectCreate{ProjectCreate: &pb.ProjectCreate{Name: "New", CoordinatorMachine: c.named}}})
		var we *wire.Error
		if !ok || !errors.As(err, &we) || we.Code != "unavailable" || we.Reason != c.reason || we.Message != c.message {
			t.Fatalf("named %q: %v, want unavailable %s %q", c.named, err, c.reason, c.message)
		}
	}
	if made != 0 || w.fl.Homes.Owner(t.Context(), "project", "New") != "" {
		t.Fatalf("a refused project was made: %d here", made)
	}
	var homes int
	if err := w.pool.QueryRow(t.Context(), `SELECT count(*) FROM project_homes`).Scan(&homes); err != nil || homes != 0 {
		t.Fatalf("project homes after refusals: %d, %v", homes, err)
	}
}

type emitted struct {
	mu  sync.Mutex
	evs []*pb.StreamEvent
	re  chan struct{}
}

func (e *emitted) Emit(_ context.Context, stream string, ev *pb.StreamEvent) *pb.StreamEvent {
	e.mu.Lock()
	defer e.mu.Unlock()
	ev.Stream = stream
	e.evs = append(e.evs, ev)
	return ev
}

func (e *emitted) MachineView(_ context.Context, m store.Machine) *pb.Machine {
	f := computers.FactsOf(m)
	return &pb.Machine{Id: m.ID, SignIns: f.SignIns}
}

func (e *emitted) ReplacePaused(context.Context) { e.re <- struct{}{} }

func TestSignInsAreKeptOnlyWhenTheyDifferFromWhatIsStored(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	q := store.New(pool)
	if _, err := q.CreateMachine(t.Context(), store.CreateMachineParams{ID: "m1", Name: "m1", Role: "worker", Os: "linux", Arch: "arm64", Facts: []byte(`{"harnesses":["codex"]}`), PublicKey: []byte("k")}); err != nil {
		t.Fatal(err)
	}
	fl := homestest.New(pool)
	host := &emitted{re: make(chan struct{}, 4)}
	s := &Daemons{q: q, logger: quiet(), host: host}
	s.Homes = fl.Homes
	d := computers.NewMachine("m1", "m1", nil)
	said := &pb.MachineSignIns{SignIns: []*pb.MachineSignIn{{Harness: "codex", State: "yes", Account: "ada@example.com"}}}

	s.signIns(t.Context(), d, nil)
	s.signIns(t.Context(), computers.NewMachine("m-unknown", "x", nil), said)
	if len(host.evs) != 0 {
		t.Fatalf("emitted %v for nothing said or an unknown computer", host.evs)
	}

	s.signIns(t.Context(), d, said)
	<-host.re
	m, err := q.GetMachine(t.Context(), "m1")
	if err != nil {
		t.Fatal(err)
	}
	f := computers.FactsOf(m)
	if len(f.SignIns) != 1 || f.SignIns[0].Harness != "codex" || f.SignIns[0].State != "yes" || len(f.Harnesses) != 1 {
		raw, _ := json.Marshal(f)
		t.Fatalf("stored facts = %s, want the sign-in added and the rest kept", raw)
	}
	if len(host.evs) != 1 || host.evs[0].Stream != eventlog.FleetStream || host.evs[0].Id != "machine:m1" || len(host.evs[0].GetComputer().GetMachine().GetSignIns()) != 1 {
		t.Fatalf("emitted %v, want the computer's new row on the fleet stream", host.evs)
	}

	s.signIns(t.Context(), d, said)
	if len(host.evs) != 1 {
		t.Fatal("the same sign-ins said again were emitted again")
	}
}
