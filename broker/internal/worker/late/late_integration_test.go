//go:build integration

package late

import (
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// script is what a computer answers, by frame kind; a kind it does not name is answered with nothing.
type script map[string]homestest.Answer

func (s script) answer(f *pb.HostFrame) ([]byte, error) {
	if a := s[f.Kind]; a != nil {
		return a(f)
	}
	return nil, nil
}

func says(body string) homestest.Answer {
	return func(*pb.HostFrame) ([]byte, error) { return []byte(body), nil }
}

// report is a report's pieces: late.out.begin starts them again, late.out.next gives each in turn, then nothing.
type report struct {
	mu     sync.Mutex
	frames []*pb.HostFrame
	next   int
}

func (r *report) begin(*pb.HostFrame) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next = 0
	return []byte(`{"files":0}`), nil
}

func (r *report) piece(*pb.HostFrame) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.next == len(r.frames) {
		return nil, nil
	}
	r.next++
	return proto.Marshal(r.frames[r.next-1])
}

func newLate(t *testing.T) (*Service, *homestest.Fleet) {
	t.Helper()
	fl := homestest.New(dbtest.Pool(t))
	return New(fl.Homes, func(m string) string { return "name of " + m }, slog.New(slog.DiscardHandler)), fl
}

// kinds are the late.* frames a computer was sent, but the question which projects it set aside.
func kinds(c *homestest.Computer) []string {
	var out []string
	for _, f := range c.Frames() {
		if strings.HasPrefix(f.Kind, "late.") && f.Kind != tunnel.KindLateList {
			out = append(out, f.Kind)
		}
	}
	return out
}

const heads = `{"taken_ms":1700000000000,"streams":{"chat:p1":3}}`

// A computer back with a project set aside reports what it wrote late: the broker carries every piece to the
// computer that holds the project now, and the aside file goes only once that one kept it.
func TestAPassCarriesTheReport(t *testing.T) {
	t.Parallel()
	s, fl := newLate(t)
	r := &report{frames: []*pb.HostFrame{
		{Kind: tunnel.KindMoveBlob, Stream: "late-records.md", Body: []byte("# Work")},
		{Kind: tunnel.KindMoveBlobEnd, Stream: "late-records.md"},
	}}
	from := fl.Connect(t, "m1", script{
		tunnel.KindLateList:     says(`["p1"]`),
		tunnel.KindLateOutBegin: r.begin,
		tunnel.KindLateOutNext:  r.piece,
	}.answer)
	from.Open(t, tunnel.LateSchema)
	commits := 0
	to := fl.Connect(t, "m2", script{
		tunnel.KindLateHeads: says(heads),
		tunnel.KindLateCommit: func(*pb.HostFrame) ([]byte, error) {
			commits++
			if commits == 1 {
				return nil, errors.New("the answer was lost")
			}
			return nil, nil
		},
	}.answer)
	to.Open(t, tunnel.LateSchema)
	fl.Hold(t, "m2", &pb.Project{Id: "p1", CoordinatorMachine: "m2"})

	s.Pass(t.Context())

	if got := kinds(from); slices.Contains(got, tunnel.KindLateOutEnd) {
		t.Fatalf("the aside file went though the commit was not answered: %v", got)
	}
	if len(s.later) != 1 {
		t.Fatalf("a report that failed is not held back: %v", s.later)
	}
	s.later, s.next = map[string]time.Time{}, time.Time{}
	s.Pass(t.Context())

	var out tunnel.LateOut
	begins := from.Frames(tunnel.KindLateOutBegin)
	if len(begins) != 2 || json.Unmarshal(begins[1].Body, &out) != nil || out.FromName != "name of m1" || string(out.Took) != heads {
		t.Fatalf("late.out.begin: %v", begins)
	}
	var lb tunnel.LateBegin
	got := to.Frames(tunnel.KindLateBegin)
	if len(got) != 2 || json.Unmarshal(got[1].Body, &lb) != nil || lb.From != "m1" || lb.TakenMs != 1700000000000 {
		t.Fatalf("late.begin: %v", got)
	}
	if n := len(to.Frames(tunnel.KindLatePiece)); n != 4 {
		t.Fatalf("%d pieces reached the computer that holds the project, want the report's 2 twice", n)
	}
	if ends := from.Frames(tunnel.KindLateOutEnd); len(ends) != 1 || string(ends[0].Body) != "p1" {
		t.Fatalf("late.out.end: %v", ends)
	}
}

// With nothing late the aside file goes at once, and the computer that holds the project is sent nothing but the
// question where its copy ended.
func TestNothingLateDeletesTheAside(t *testing.T) {
	t.Parallel()
	s, fl := newLate(t)
	from := fl.Connect(t, "m1", script{tunnel.KindLateList: says(`["p1"]`), tunnel.KindLateOutBegin: says(`{"empty":true}`)}.answer)
	from.Open(t, tunnel.LateSchema)
	to := fl.Connect(t, "m2", script{tunnel.KindLateHeads: says(heads)}.answer)
	to.Open(t, tunnel.LateSchema)
	fl.Hold(t, "m2", &pb.Project{Id: "p1", CoordinatorMachine: "m2"})

	s.Pass(t.Context())

	if got := kinds(to); !slices.Equal(got, []string{tunnel.KindLateHeads}) {
		t.Fatalf("the computer that holds the project was sent %v", got)
	}
	if ends := from.Frames(tunnel.KindLateOutEnd); len(ends) != 1 {
		t.Fatalf("late.out.end: %v", kinds(from))
	}
}

// An old daemon (records before project_takes) is sent no late.* frame, as the one that set a project aside or as the
// one that holds it: its aside file stays until it updates, and is reported then.
func TestNoLateFramesToAnOldDaemon(t *testing.T) {
	t.Parallel()
	s, fl := newLate(t)
	asides := script{tunnel.KindLateList: says(`["p1"]`), tunnel.KindLateOutBegin: says(`{"empty":true}`), tunnel.KindLateHeads: says(heads)}
	old := fl.Connect(t, "m1", asides.answer)
	old.Open(t, tunnel.LateSchema-1)
	to := fl.Connect(t, "m2", asides.answer)
	to.Open(t, tunnel.LateSchema)
	fl.Hold(t, "m2", &pb.Project{Id: "p1", CoordinatorMachine: "m2"})
	oldHolder := fl.Connect(t, "m3", asides.answer)
	oldHolder.Open(t, tunnel.LateSchema-1)
	fl.Hold(t, "m3", &pb.Project{Id: "p2", CoordinatorMachine: "m3"})
	back := fl.Connect(t, "m4", script{tunnel.KindLateList: says(`["p2"]`)}.answer)
	back.Open(t, tunnel.LateSchema)

	s.Pass(t.Context())

	for _, c := range []*homestest.Computer{old, oldHolder} {
		for _, k := range kinds(c) {
			if strings.HasPrefix(k, "late.") || len(c.Frames(tunnel.KindLateList)) > 0 {
				t.Fatalf("%s, on schema %d, was sent %s", c.ID, tunnel.LateSchema-1, k)
			}
		}
	}
	if got := kinds(back); len(got) != 0 {
		t.Fatalf("a report for a project held by an old daemon went ahead: %v", got)
	}

	// Once it updated, its aside file is reported.
	updated := fl.Connect(t, "m1", asides.answer)
	updated.Open(t, tunnel.LateSchema)
	s.next = time.Time{}
	s.Pass(t.Context())
	if ends := updated.Frames(tunnel.KindLateOutEnd); len(ends) != 1 {
		t.Fatalf("the updated daemon's aside is not reported: %v", kinds(updated))
	}
}
