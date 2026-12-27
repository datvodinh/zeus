//go:build integration

package homes

import (
	"encoding/json"
	"maps"
	"math"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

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
	if got := s.Names(t.Context()); got["p1"].Name != "Alpha" {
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

// Two computers whose projects run on one key: the apps have what both have spent, and as your daily limit is for both,
// each hears what the other has.
func TestAKeyOnTwoComputersHasOneCostAndOneLimit(t *testing.T) {
	t.Parallel()
	const aKey = "claude-code:api_key"
	s := newService(t, dbtest.Pool(t))
	app := eventlog.NewSub(16)
	s.log.Subscribe(eventlog.FleetStream, app)
	m1, m2 := greet(t, s, "m1", nil), greet(t, s, "m2", nil)
	seqs := map[*far]uint64{}
	for i, c := range []struct {
		on             *far
		usd, shown     float64
		told1, told2   float64
		heard1, heard2 int
	}{
		{on: m1, usd: 2.5, shown: 2.5, told2: 2.5, heard2: 1},
		{on: m2, usd: 1.5, shown: 4, told1: 1.5, told2: 2.5, heard1: 1},
		{on: m1, usd: 3, shown: 4.5, told1: 1.5, told2: 3, heard2: 1},
	} {
		was1, was2 := len(m1.frames(tunnel.KindMirror)), len(m2.frames(tunnel.KindMirror))
		seqs[c.on]++
		ev := &pb.StreamEvent{Id: "usage:" + aKey, Seq: seqs[c.on], TsMs: time.Now().UnixMilli(), Body: &pb.StreamEvent_Usage{Usage: &pb.UsageUpdated{Usage: &pb.Usage{Login: aKey, SpendTodayUsd: c.usd}}}}
		if err := c.on.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: eventlog.FleetStream, Body: marshal(t, ev)}); err != nil {
			t.Fatalf("emit: %v", err)
		}
		select {
		case got := <-app.C:
			if usd := got.GetUsage().GetUsage().GetSpendTodayUsd(); usd != c.shown {
				t.Fatalf("%d: the apps have %v dollars, want %v", i, usd, c.shown)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%d: the apps heard nothing", i)
		}
		eventually(t, "it is kept", func() bool {
			evs := s.Kept(eventlog.FleetStream, 0, math.MaxUint64)
			return len(evs) == 1 && evs[0].GetUsage().GetUsage().GetSpendTodayUsd() == c.shown
		})
		s.Sync(t.Context())
		s.Sync(t.Context())
		mirrors1, mirrors2 := m1.frames(tunnel.KindMirror), m2.frames(tunnel.KindMirror)
		if len(mirrors1)-was1 != c.heard1 || len(mirrors2)-was2 != c.heard2 {
			t.Fatalf("%d: %d and %d new mirrors, want %d and %d", i, len(mirrors1)-was1, len(mirrors2)-was2, c.heard1, c.heard2)
		}
		for _, told := range []struct {
			mirrors []*pb.HostFrame
			usd     float64
		}{{mirrors1, c.told1}, {mirrors2, c.told2}} {
			want := map[string]any{}
			if told.usd > 0 {
				want[aKey] = told.usd
			}
			if got := spentIn(t, told.mirrors[len(told.mirrors)-1]); !maps.Equal(got, want) {
				t.Fatalf("%d: a computer is told that the others have spent %v, want %v", i, got, want)
			}
		}
	}
}

func spentIn(t *testing.T, mirror *pb.HostFrame) map[string]any {
	t.Helper()
	var m structpb.Struct
	if err := proto.Unmarshal(mirror.Body, &m); err != nil {
		t.Fatalf("mirror: %v", err)
	}
	return m.Fields["spent"].GetStructValue().AsMap()
}
