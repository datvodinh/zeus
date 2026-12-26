//go:build integration

package standby

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/broker/internal/gateway/homes/homestest"
	"example.com/app/shared/common/tunnel"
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

func copies(t *testing.T, list map[string]tunnel.CopyBegin) homestest.Answer {
	t.Helper()
	body, err := json.Marshal(list)
	if err != nil {
		t.Fatalf("copy list: %v", err)
	}
	return says(string(body))
}

// pieces answers move.out.next with each frame in turn, then with nothing.
func pieces(t *testing.T, frames ...*pb.HostFrame) homestest.Answer {
	t.Helper()
	var mu sync.Mutex
	next := 0
	return func(*pb.HostFrame) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		if next == len(frames) {
			return nil, nil
		}
		next++
		return proto.Marshal(frames[next-1])
	}
}

type opened struct {
	mu  sync.Mutex
	ids []string
}

func (o *opened) open(_ context.Context, machine string) {
	o.mu.Lock()
	o.ids = append(o.ids, machine)
	o.mu.Unlock()
}

func (o *opened) asked() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.ids...)
}

// newStandby is a service that passes back to back and takes a project over on the first pass that finds its
// computer away, on a broker that started an hour ago.
func newStandby(t *testing.T) (*Service, *homestest.Fleet, *opened) {
	t.Helper()
	return newStandbyAfter(t, 0)
}

func held(id, coordinator, standby string) *pb.Project {
	return &pb.Project{Id: id, Name: "Project " + id, CoordinatorMachine: coordinator, CoordinatorStandby: standby}
}

func bodies(frames []*pb.HostFrame) []string {
	out := make([]string, 0, len(frames))
	for _, f := range frames {
		out = append(out, string(f.Body))
	}
	return out
}

func TestPassCopiesNothingWhenTheStandbyHasTheSameMark(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	from := fl.Run(t, "m1", script{tunnel.KindCopyList: says(`{}`), tunnel.KindCopyMark: says("mark-1")}.answer)
	to := fl.Run(t, "m2", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 1, Mark: "mark-1"}})}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	s.Pass(t.Context())

	if n := len(from.Frames(tunnel.KindCopyMark)); n != 1 {
		t.Fatalf("the mark was asked %d times, want once", n)
	}
	if n := len(from.Frames(tunnel.KindCopyOutBegin)) + len(to.Frames(tunnel.KindCopyBegin)); n != 0 {
		t.Fatal("a copy was started though nothing changed")
	}
}

func TestACopyWithAPieceOfAnotherKindIsAbortedAndNotTriedAgainAtOnce(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	from := fl.Run(t, "m1", script{
		tunnel.KindCopyList:     says(`{}`),
		tunnel.KindCopyMark:     says("mark"),
		tunnel.KindCopyOutBegin: says("mark"),
		tunnel.KindMoveOutNext:  pieces(t, &pb.HostFrame{Kind: tunnel.KindMoveRows}, &pb.HostFrame{Kind: tunnel.KindBackupPiece}),
	}.answer)
	to := fl.Run(t, "m2", script{tunnel.KindCopyList: says(`{}`)}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	s.Pass(t.Context())

	if n := len(to.Frames(tunnel.KindCopyPiece)); n != 1 {
		t.Fatalf("%d pieces kept, want only the one before the bad piece", n)
	}
	if n := len(to.Frames(tunnel.KindCopyCommit)); n != 0 {
		t.Fatal("a copy with a piece of another kind was committed")
	}
	if a := bodies(to.Frames(tunnel.KindCopyAbort)); len(a) != 1 || a[0] != "p1" {
		t.Fatalf("aborts on the standby = %v, want one for p1", a)
	}
	if n := len(from.Frames(tunnel.KindMoveOutAbort)); n != 1 {
		t.Fatalf("the snapshot was let go %d times", n)
	}

	s.Pass(t.Context())
	if n := len(from.Frames(tunnel.KindCopyOutBegin)); n != 1 {
		t.Fatalf("%d copies started, want the failed project left alone for a while", n)
	}
}

func TestACopyTheStandbyRefusesIsNotCommitted(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	from := fl.Run(t, "m1", script{tunnel.KindCopyList: says(`{}`), tunnel.KindCopyMark: says("mark"), tunnel.KindCopyOutBegin: says("mark")}.answer)
	to := fl.Run(t, "m2", script{
		tunnel.KindCopyList:  says(`{}`),
		tunnel.KindCopyBegin: func(*pb.HostFrame) ([]byte, error) { return nil, errors.New("disk full") },
	}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	s.Pass(t.Context())

	if n := len(from.Frames(tunnel.KindMoveOutNext)) + len(to.Frames(tunnel.KindCopyCommit)); n != 0 {
		t.Fatal("pieces were read or the copy committed after the standby refused it")
	}
	if n := len(from.Frames(tunnel.KindMoveOutAbort)); n != 1 {
		t.Fatalf("the snapshot was let go %d times, want once", n)
	}
}

func TestAStandbyThatIsConnectedButNotRunningIsAskedToOpenItsRecordsOnce(t *testing.T) {
	t.Parallel()
	s, fl, o := newStandby(t)
	from := fl.Run(t, "m1", script{tunnel.KindCopyList: says(`{}`), tunnel.KindCopyMark: says("mark")}.answer)
	fl.Connect(t, "m2", nil)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	s.Pass(t.Context())
	s.Pass(t.Context())

	if got := o.asked(); len(got) != 1 || got[0] != "m2" {
		t.Fatalf("asked to open = %v, want m2 once across two passes", got)
	}
	if n := len(from.Frames(tunnel.KindCopyMark)); n != 0 {
		t.Fatal("a copy was begun to a standby that does not run")
	}
}

func TestAPassThatFindsAnotherRunningDoesNothing(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var once atomic.Bool
	from := fl.Run(t, "m1", script{tunnel.KindCopyList: func(*pb.HostFrame) ([]byte, error) {
		if once.CompareAndSwap(false, true) {
			close(entered)
			<-release
		}
		return []byte(`{}`), nil
	}}.answer)
	done := make(chan struct{})
	go func() { s.Pass(t.Context()); close(done) }()
	<-entered
	s.Pass(t.Context())
	if n := len(from.Frames(tunnel.KindCopyList)); n != 1 {
		t.Fatalf("the computer was asked %d times while one pass ran, want 1", n)
	}
	close(release)
	<-done
}

func home(t *testing.T, fl *homestest.Fleet, project string) string {
	t.Helper()
	var m string
	if err := fl.Pool.QueryRow(t.Context(), `SELECT machine_id FROM project_homes WHERE project_id = $1`, project).Scan(&m); err != nil {
		t.Fatalf("home of %s: %v", project, err)
	}
	return m
}

func asides(t *testing.T, fl *homestest.Fleet) int {
	const project, machine = "p1", "m1"
	t.Helper()
	var n int
	if err := fl.Pool.QueryRow(t.Context(), `SELECT count(*) FROM project_asides WHERE project_id = $1 AND machine_id = $2`, project, machine).Scan(&n); err != nil {
		t.Fatalf("asides: %v", err)
	}
	return n
}

func TestAProjectIsNotTakenOverWithACopyOfAnotherSchemaOrNoCopy(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	to := fl.Run(t, "m2", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 9, Mark: "mark"}})}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))
	fl.Hold(t, "m1", held("p2", "m1", "m2"))

	s.Pass(t.Context())
	s.Pass(t.Context())

	if n := len(to.Frames(tunnel.KindCopyTake)); n != 0 {
		t.Fatalf("%d take-overs, want none", n)
	}
	if home(t, fl, "p1") != "m1" || home(t, fl, "p2") != "m1" {
		t.Fatal("a project's home changed without a take-over")
	}
}

func TestAComputerSeenAgainStartsItsTimeAwayAnew(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandbyAfter(t, time.Minute)
	to := fl.Run(t, "m2", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 1}})}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))
	heard(t, fl, "m1", 50*time.Second)

	s.Pass(t.Context())
	back := fl.Connect(t, "m1", nil)
	heard(t, fl, "m1", 0)
	s.Pass(t.Context())
	back.Leave()
	s.Pass(t.Context())

	if n := len(to.Frames(tunnel.KindCopyTake)); n != 0 {
		t.Fatal("the project was taken on the first pass after its computer left again")
	}
}

func TestTakeOverIsRefusedWhenTheComputerIsConnectedAgain(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	fl.Connect(t, "m1", nil)
	to := fl.Run(t, "m2", nil)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	err := s.TakeOver(t.Context(), fl.Homes.HeldProjects(t.Context())[0], true, 0)

	if !errors.Is(err, errBack) {
		t.Fatalf("TakeOver = %v, want the refusal for a computer that is back", err)
	}
	if asides(t, fl) != 0 {
		t.Fatal("the computer is still told to put the project aside")
	}
	if n := len(to.Frames(tunnel.KindCopyTake)); n != 0 || home(t, fl, "p1") != "m1" {
		t.Fatal("the standby was asked to take a project whose computer is here")
	}
}

func TestTakeOverThatTheStandbyRefusesLeavesTheProjectWhereItWas(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	refused := errors.New("no copy")
	fl.Run(t, "m2", script{
		tunnel.KindCopyTake: func(*pb.HostFrame) ([]byte, error) { return nil, refused },
		tunnel.KindOwns:     says("no"),
	}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	err := s.TakeOver(t.Context(), fl.Homes.HeldProjects(t.Context())[0], true, 0)

	if err == nil {
		t.Fatal("TakeOver succeeded though the standby refused")
	}
	if home(t, fl, "p1") != "m1" || asides(t, fl) != 0 {
		t.Fatal("a refused take-over left the project moved or set aside")
	}
}

func TestTakeOverWhoseAnswerWasLostGoesOnWhenTheStandbyOwnsTheProject(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	to := fl.Run(t, "m2", script{
		tunnel.KindCopyTake: func(*pb.HostFrame) ([]byte, error) { return nil, errors.New("timed out") },
		tunnel.KindOwns:     says("yes"),
		tunnel.KindSideCall: says(`{}`),
	}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	if err := s.TakeOver(t.Context(), fl.Homes.HeldProjects(t.Context())[0], true, 0); err != nil {
		t.Fatalf("TakeOver: %v", err)
	}
	if o := bodies(to.Frames(tunnel.KindOwns)); len(o) != 1 || o[0] != "project:p1" {
		t.Fatalf("owns asked = %v", o)
	}
	if home(t, fl, "p1") != "m2" || asides(t, fl) != 1 {
		t.Fatal("the project the standby owns was not recorded as taken")
	}
}

// Bug: a project went back to its computer while that one still kept the rows it had set aside. When it went away again
// before they were reported, the next ones took their place, and nobody ever heard what was late in the first.
func TestAProjectGoesBackOnceWhatWasLateIsReported(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	lists := make(chan homestest.Answer, 3)
	lists <- func(*pb.HostFrame) ([]byte, error) { return nil, errors.New("the line dropped") }
	lists <- says(`["p2","p1"]`)
	lists <- says(`["p2"]`)
	fl.Run(t, "m1", script{
		tunnel.KindCopyList: says(`{}`),
		tunnel.KindLateList: func(f *pb.HostFrame) ([]byte, error) { return (<-lists)(f) },
	}.answer)
	standby := fl.Run(t, "m2", script{tunnel.KindCopyList: says(`{}`)}.answer)
	pr := held("p1", "m2", "")
	pr.StandbyFor = "m1"
	fl.Hold(t, "m2", pr)

	for pass, want := range []int{0, 0, 1} {
		s.Pass(t.Context())
		if n := len(standby.Frames(tunnel.KindCopyReturn)); n != want {
			t.Fatalf("after pass %d the standby was asked %d times to give the project back, want %d", pass+1, n, want)
		}
	}
}
