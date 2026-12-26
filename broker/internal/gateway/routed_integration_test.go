//go:build integration

package gateway

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/broker/internal/gateway/relay"
	"example.com/app/broker/pkg/auth"
	"example.com/app/project/desktops"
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
	w := &world{fl: fl, pool: pool, local: &fakeProject{}, relay: relay.New(fakeSigner{}, fl.Online, 0)}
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

func (w *world) ask(t *testing.T, req *pb.Request) (*pb.Response, bool, error) {
	t.Helper()
	return w.r.Request(t.Context(), ada, nil, req)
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

// A computer whose connection just ended still counts as running for an instant. Its projects stay in the list, as
// it last sent them and marked away: they do not drop out until the broker has noticed.
func TestAProjectStaysInTheListWhileItsComputerIsLeaving(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fl.Run(t, "m1", nil)
	w.fl.Hold(t, "m1", &pb.Project{Id: "p1", Name: "Site", CoordinatorMachine: "m1"})
	w.fl.Online.Remove(w.fl.Online.Get("m1"))

	res, _, err := w.ask(t, &pb.Request{Params: &pb.Request_ProjectList{ProjectList: &pb.ProjectList{}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.GetProjects().GetProjects(); len(got) != 1 || got[0].Id != "p1" || got[0].CoordinatorState != "away" {
		t.Fatalf("the list = %v, want the project, away", got)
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
	w.local.request = func(_ auth.Identity, _ desktops.Viewer, req *pb.Request) (*pb.Response, bool, error) {
		if req.GetRepositoryList() != nil {
			return &pb.Response{Result: &pb.Response_Repositories{Repositories: &pb.Repositories{Repositories: []*pb.Repository{{Name: "acme/app"}, {Name: "acme/far"}, {Name: "acme/free"}}}}}, true, nil
		}
		return nil, false, nil
	}
	w.r.PickHost = func(context.Context) string { return "m1" }
	w.fl.Hold(t, "m1", &pb.Project{Id: "own", Repository: "acme/app"})
	w.fl.Hold(t, "m-away", &pb.Project{Id: "far", Repository: "acme/far"})
	f := w.computer(t, func(req *pb.Request) *pb.Response {
		switch p := req.Params.(type) {
		case *pb.Request_ProjectList:
			if p.ProjectList.Archived {
				return projectsOf(&pb.Project{Id: "own-archived", Repository: "acme/old"})
			}
			return projectsOf(&pb.Project{Id: "own", Repository: "acme/app"})
		case *pb.Request_ProjectCreate:
			return &pb.Response{Result: &pb.Response_Project{Project: &pb.ProjectResult{Project: &pb.Project{Id: "p-new", Repository: p.ProjectCreate.Repository}}}}
		}
		return &pb.Response{Result: &pb.Response_Done{Done: &pb.Ok{}}}
	})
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
	var passed []string
	for _, r := range f.requests() {
		switch p := r.Params.(type) {
		case *pb.Request_ProjectCreate:
			passed = append(passed, "create "+p.ProjectCreate.Repository)
		case *pb.Request_ProjectUpdate:
			passed = append(passed, "update "+p.ProjectUpdate.Id)
		}
	}
	if !equal(passed, []string{"create acme/free", "update own"}) {
		t.Fatalf("the computer got %v, want only what was not refused", passed)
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

func (*emitted) Audit(context.Context, string, string, any) {}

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

	// Codex is removed and Gemini CLI installed while the computer is connected; its script runner has no sign-in.
	if _, err := q.MergeMachineFacts(t.Context(), store.MergeMachineFactsParams{ID: "m1", Patch: []byte(`{"harnesses":["codex","script"]}`)}); err != nil {
		t.Fatal(err)
	}
	s.signIns(t.Context(), d, &pb.MachineSignIns{SignIns: []*pb.MachineSignIn{{Harness: "gemini-cli", State: "no"}}})
	<-host.re
	if m, err = q.GetMachine(t.Context(), "m1"); err != nil {
		t.Fatal(err)
	}
	if has := computers.FactsOf(m).Harnesses; !slices.Equal(has, []string{"gemini-cli", "script"}) {
		t.Fatalf("agents = %v, want the one installed and not the one removed", has)
	}
}
