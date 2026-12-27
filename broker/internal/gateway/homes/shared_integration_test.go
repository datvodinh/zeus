//go:build integration

package homes

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db/dbtest"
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
