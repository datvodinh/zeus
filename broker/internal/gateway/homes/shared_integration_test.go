//go:build integration

package homes

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

// records is a computer's own shared streams: what it answers when the broker reads them.
type records struct {
	mu     sync.Mutex
	events map[string][]*pb.StreamEvent
	done   []string
	t      *testing.T
}

func (r *records) put(stream string, evs ...*pb.StreamEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.events == nil {
		r.events = map[string][]*pb.StreamEvent{}
	}
	r.events[stream] = append(r.events[stream], evs...)
}

func (r *records) answer(fr *pb.HostFrame) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch fr.Kind {
	case tunnel.KindStreamHead:
		var head uint64
		for _, ev := range r.events[fr.Stream] {
			head = max(head, ev.Seq)
		}
		return []byte(strconv.FormatUint(head, 10)), nil
	case tunnel.KindStreamReplay:
		var w tunnel.Window
		if err := json.Unmarshal(fr.Body, &w); err != nil {
			return nil, err
		}
		var in []*pb.StreamEvent
		for _, ev := range r.events[fr.Stream] {
			if ev.Seq > w.After && ev.Seq <= w.Upto {
				in = append(in, ev)
			}
		}
		return delimited(r.t, in...), nil
	case tunnel.KindMoveDone:
		r.done = append(r.done, string(fr.Body))
	}
	return nil, nil
}

func (r *records) handed() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.done...)
}

func emit(t *testing.T, f *far, ev *pb.StreamEvent) {
	t.Helper()
	if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: inboxStream, Body: marshal(t, ev)}); err != nil {
		t.Fatalf("emit: %v", err)
	}
}

// keptIDs are the kept events of a shared stream in order, as "id@seq of the computer's event".
func keptIDs(s *Service, stream string, after uint64) string {
	var out []string
	for _, ev := range s.Kept(stream, after, math.MaxUint64) {
		out = append(out, ev.Id)
	}
	return strings.Join(out, " ")
}

func stored(t *testing.T, pool *pgxpool.Pool, stream string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM events WHERE stream = $1`, stream).Scan(&n); err != nil {
		t.Fatalf("count events: %v", err)
	}
	return n
}

func TestAnInboxEventOfAProjectOnAComputerGetsItsPlaceAndIsNotStored(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	if !s.Shared(inboxStream) || !s.Shared(projectsStream) || s.Shared("thread:t1") {
		t.Fatal("the shared streams are not the Inbox and the list of projects")
	}
	app := eventlog.NewSub(16)
	s.log.Subscribe(inboxStream, app)
	if _, err := s.log.Append(t.Context(), inboxStream, &pb.StreamEvent{Id: "own", Kind: "note"}); err != nil {
		t.Fatalf("append the broker's own event: %v", err)
	}
	<-app.C
	rec := &records{t: t}
	f := greet(t, s, "m1", rec.answer)

	// The computer's own records hold what it emits, as a real one's do: the read at hello may come first.
	said := func(ev *pb.StreamEvent) {
		rec.put(inboxStream, ev)
		emit(t, f, ev)
	}
	said(&pb.StreamEvent{Id: "a1", Seq: 1, Kind: "approval.requested"})
	got := <-app.C
	if got.Id != "a1" || got.Seq != 2 || got.Stream != inboxStream {
		t.Fatalf("the app got %v, want a1 at the broker's next seq 2", got)
	}
	said(&pb.StreamEvent{Id: "a2", Seq: 2, Kind: "approval.requested"})
	emit(t, f, &pb.StreamEvent{Id: "again", Seq: 1, Kind: "approval.requested"})
	said(&pb.StreamEvent{Id: "a1", Seq: 3, Kind: "approval.resolved"})
	for _, want := range []string{"a2", "a1"} {
		if got := <-app.C; got.Id != want {
			t.Fatalf("the app got %q, want %q: an event the broker already took must be skipped", got.Id, want)
		}
	}
	if got := keptIDs(s, inboxStream, 0); got != "a2 a1" {
		t.Fatalf("kept = %q, want the latest of each item in order", got)
	}
	if got := keptIDs(s, inboxStream, 3); got != "a1" {
		t.Fatalf("kept after seq 3 = %q", got)
	}
	if got := s.Kept(inboxStream, 0, 3); len(got) != 1 || got[0].Id != "a2" || got[0].Seq != 3 {
		t.Fatalf("kept up to seq 3 = %v", got)
	}
	if got := keptIDs(s, projectsStream, 0); got != "" {
		t.Fatalf("kept on another stream = %q", got)
	}
	if n := stored(t, pool, inboxStream); n != 1 {
		t.Fatalf("%d Inbox events stored, want only the broker's own", n)
	}
	if head, err := s.log.Head(t.Context(), inboxStream); err != nil || head != 4 {
		t.Fatalf("head = %d, %v; want every passed event to move it", head, err)
	}
}

// A sign-in's usage that a project's computer reports reaches the apps on the broker's fleet stream, after the
// broker's own fleet events, and an app that opens later still reads it.
func TestAFleetEventOfAProjectOnAComputerGetsItsPlaceOnTheBrokersFleet(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	app := eventlog.NewSub(16)
	s.log.Subscribe(eventlog.FleetStream, app)
	for _, id := range []string{"machine:m1", "machine:m2"} {
		if _, err := s.log.Append(t.Context(), eventlog.FleetStream, &pb.StreamEvent{Id: id, Kind: "computer.joined"}); err != nil {
			t.Fatalf("append the broker's own event: %v", err)
		}
		<-app.C
	}
	rec := &records{t: t}
	f := greet(t, s, "m1", rec.answer)
	usage := &pb.StreamEvent{Id: "usage:claude-code:subscription", Seq: 1, Kind: "usage.updated"}
	rec.put(eventlog.FleetStream, usage)
	if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: eventlog.FleetStream, Body: marshal(t, usage)}); err != nil {
		t.Fatalf("emit: %v", err)
	}
	select {
	case got := <-app.C:
		if got.Id != usage.Id || got.Seq != 3 || got.Stream != eventlog.FleetStream {
			t.Fatalf("the app got %v, want the usage at the broker's next fleet seq 3", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the usage never reached the app that follows fleet")
	}
	if got := keptIDs(s, eventlog.FleetStream, 2); got != usage.Id {
		t.Fatalf("kept on fleet = %q, want the usage for an app that opens later", got)
	}
}

func TestAMissedEventIsReadFromTheComputersOwnStream(t *testing.T) {
	t.Parallel()
	s := newService(t, dbtest.Pool(t))
	rec := &records{t: t}
	rec.put(inboxStream, &pb.StreamEvent{Id: "a1", Seq: 1})
	f := greet(t, s, "m1", rec.answer)
	eventually(t, "a1 read at hello", func() bool { return keptIDs(s, inboxStream, 0) == "a1" })

	rec.put(inboxStream, &pb.StreamEvent{Id: "a2", Seq: 2}, &pb.StreamEvent{Id: "a3", Seq: 3}, &pb.StreamEvent{Id: "a4", Seq: 4})
	emit(t, f, &pb.StreamEvent{Id: "a4", Seq: 4})
	eventually(t, "the gap was filled in order", func() bool { return keptIDs(s, inboxStream, 0) == "a1 a2 a3 a4" })
	asked := f.frames(tunnel.KindStreamReplay)
	var w tunnel.Window
	if len(asked) != 2 || json.Unmarshal(asked[1].Body, &w) != nil || w.After != 1 || w.Upto != 4 {
		t.Fatalf("replays asked = %v (last window %+v), want the hello's and one for what is missing", asked, w)
	}
	emit(t, f, &pb.StreamEvent{Id: "a5", Seq: 5})
	eventually(t, "the next live event is taken", func() bool { return keptIDs(s, inboxStream, 0) == "a1 a2 a3 a4 a5" })
	if n := len(f.frames(tunnel.KindStreamReplay)); n != 2 {
		t.Fatalf("%d replays, want none after the gap closed", n)
	}
}

func TestAComputerThatComesBackIsReadFromTheStart(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	if err := s.SetProjectHome(t.Context(), "p1", "m1"); err != nil {
		t.Fatalf("SetProjectHome: %v", err)
	}
	rec := &records{t: t}
	row := &pb.StreamEvent{Id: "p:p1", Seq: 7, Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: &pb.Project{Id: "p1", Name: "Alpha"}}}}
	rec.put(projectsStream, row)
	rec.put(inboxStream, &pb.StreamEvent{Id: "a1", Seq: 2}, &pb.StreamEvent{Id: "a2", Seq: 5})
	greet(t, s, "m1", rec.answer)
	eventually(t, "its Inbox was read", func() bool { return keptIDs(s, inboxStream, 0) == "a1 a2" })
	eventually(t, "its project row was read", func() bool { return keptIDs(s, projectsStream, 0) == "p:p1" })
	if got := s.Names(t.Context()); got["p1"] != "Alpha" {
		t.Fatalf("names = %v, want the project the computer told of", got)
	}
}

func projectEvent(project string) *pb.StreamEvent {
	return &pb.StreamEvent{Id: "p:" + project, Kind: "project.changed", Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: &pb.Project{Id: project}}}}
}

func approvalEvent(id, project string) *pb.StreamEvent {
	return &pb.StreamEvent{Id: id, Kind: "approval.requested", Body: &pb.StreamEvent_ApprovalRequested{ApprovalRequested: &pb.ApprovalRequested{Approval: &pb.Approval{Id: id, Project: project}}}}
}

func storeShared(t *testing.T, s *Service) {
	t.Helper()
	for stream, evs := range map[string][]*pb.StreamEvent{
		projectsStream: {projectEvent("p1"), projectEvent("p2")},
		inboxStream:    {approvalEvent("a1", "p1"), approvalEvent("a2", "p2"), approvalEvent("a3", "p1")},
	} {
		if _, err := s.log.AppendMany(t.Context(), stream, evs); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
}

func TestArrivedHandsAProjectsStoredEventsToItsComputer(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	storeShared(t, s)
	err := s.Arrived(t.Context(), "m1", "p1")
	wantAway(t, err)
	if stored(t, pool, inboxStream) != 3 || stored(t, pool, projectsStream) != 2 {
		t.Fatal("events were removed though the computer never took the project")
	}
	rec := &records{t: t}
	f := ready(t, s, "m1")
	f.answers(rec.answer)
	if err := s.Arrived(t.Context(), "m1", "p1"); err != nil {
		t.Fatalf("Arrived: %v", err)
	}
	if got := rec.handed(); len(got) != 1 || got[0] != "p1" {
		t.Fatalf("the computer was told of %v, want p1", got)
	}
	if in, pr := stored(t, pool, inboxStream), stored(t, pool, projectsStream); in != 1 || pr != 1 {
		t.Fatalf("left stored: %d Inbox, %d project rows; want only the other project's", in, pr)
	}
}

func TestAComputerThatSaysHelloIsHandedWhatTheBrokerStillStoresOfItsProjects(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	storeShared(t, s)
	if err := s.SetProjectHome(t.Context(), "p1", "m1"); err != nil {
		t.Fatalf("SetProjectHome: %v", err)
	}
	rec := &records{t: t}
	greet(t, s, "m1", rec.answer)
	eventually(t, "the computer was handed p1", func() bool { return len(rec.handed()) == 1 })
	eventually(t, "p1's stored events are gone", func() bool { return stored(t, pool, inboxStream) == 1 && stored(t, pool, projectsStream) == 1 })
	if got := rec.handed(); got[0] != "p1" {
		t.Fatalf("handed %v, want only the project that is on this computer", got)
	}
}
