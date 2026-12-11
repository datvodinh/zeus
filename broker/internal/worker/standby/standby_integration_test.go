//go:build integration

package standby

import (
	"bytes"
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

func TestPassCopiesAChangedProjectToItsStandbyPieceByPiece(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	rows := &pb.HostFrame{Kind: tunnel.KindMoveRows, Body: []byte("rows")}
	blob := &pb.HostFrame{Kind: tunnel.KindMoveBlob, Body: []byte("blob")}
	end := &pb.HostFrame{Kind: tunnel.KindMoveBlobEnd}
	from := fl.Connect(t, "m1", script{
		tunnel.KindCopyList:     says(`{}`),
		tunnel.KindCopyMark:     says("mark-2"),
		tunnel.KindCopyOutBegin: says("mark-2"),
		tunnel.KindMoveOutNext:  pieces(t, rows, blob, end),
	}.answer)
	from.Open(t, 7)
	to := fl.Connect(t, "m2", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 7, Mark: "mark-1"}})}.answer)
	to.Open(t, 7)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	s.Pass(t.Context())

	begins := to.Frames(tunnel.KindCopyBegin)
	var begin tunnel.CopyBegin
	if len(begins) != 1 || json.Unmarshal(begins[0].Body, &begin) != nil {
		t.Fatalf("copy.begin frames = %v", begins)
	}
	if want := (tunnel.CopyBegin{Project: "p1", Schema: 7, Mark: "mark-2", From: "m1"}); begin != want {
		t.Fatalf("copy.begin = %+v, want %+v", begin, want)
	}
	got := to.Frames(tunnel.KindCopyPiece)
	if len(got) != 3 {
		t.Fatalf("%d pieces kept, want 3", len(got))
	}
	for i, want := range []*pb.HostFrame{rows, blob, end} {
		f := &pb.HostFrame{}
		if err := proto.Unmarshal(got[i].Body, f); err != nil || f.Kind != want.Kind || !bytes.Equal(f.Body, want.Body) {
			t.Fatalf("piece %d = %v (%v), want %v", i, f, err, want)
		}
	}
	if c := bodies(to.Frames(tunnel.KindCopyCommit)); len(c) != 1 || c[0] != "p1" {
		t.Fatalf("commits = %v", c)
	}
	if n := len(to.Frames(tunnel.KindCopyAbort)); n != 0 {
		t.Fatalf("%d aborts after a copy that was kept", n)
	}
	if a := bodies(from.Frames(tunnel.KindMoveOutAbort)); len(a) != 1 || a[0] != "p1" {
		t.Fatalf("the snapshot was let go %v times, want once for p1", a)
	}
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

func TestPassSkipsAProjectWithNoStandbyOrWhoseStandbyIsItsOwnComputer(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	from := fl.Run(t, "m1", script{tunnel.KindCopyList: says(`{}`), tunnel.KindCopyMark: says("mark")}.answer)
	fl.Hold(t, "m1", held("p1", "m1", ""))
	fl.Hold(t, "m1", held("p2", "m1", "m1"))

	s.Pass(t.Context())

	if n := len(from.Frames(tunnel.KindCopyMark, tunnel.KindCopyOutBegin)); n != 0 {
		t.Fatalf("%d copy frames for projects that have no other computer as standby", n)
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

func TestPassRemovesTheCopyAComputerKeepsOfAProjectItIsNoLongerTheStandbyOf(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	fl.Run(t, "m1", script{tunnel.KindCopyList: says(`{}`), tunnel.KindCopyMark: says("mark")}.answer)
	now := fl.Run(t, "m2", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Mark: "mark"}})}.answer)
	old := fl.Run(t, "m3", script{tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Mark: "old"}})}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))

	s.Pass(t.Context())

	if d := bodies(old.Frames(tunnel.KindCopyDrop)); len(d) != 1 || d[0] != "p1" {
		t.Fatalf("drops on the computer that was the standby = %v, want p1", d)
	}
	if n := len(now.Frames(tunnel.KindCopyDrop)); n != 0 {
		t.Fatal("the standby was told to drop its own copy")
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

func TestAStandbyTakesAProjectOverOnceItsComputerStayedAway(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandbyAfter(t, time.Minute)
	to := fl.Run(t, "m2", script{
		tunnel.KindCopyList: copies(t, map[string]tunnel.CopyBegin{"p1": {Project: "p1", Schema: 1, Mark: "mark"}}),
		tunnel.KindSideCall: says(`{}`),
	}.answer)
	fl.Hold(t, "m1", held("p1", "m1", "m2"))
	heard(t, fl, "m1", 30*time.Second)

	s.Pass(t.Context())
	if n := len(to.Frames(tunnel.KindCopyTake)); n != 0 {
		t.Fatal("the project was taken before its computer was away a minute")
	}
	heard(t, fl, "m1", 2*time.Minute)
	s.Pass(t.Context())

	takes := to.Frames(tunnel.KindCopyTake)
	var take tunnel.CopyTake
	if len(takes) != 1 || json.Unmarshal(takes[0].Body, &take) != nil {
		t.Fatalf("copy.take frames = %v", takes)
	}
	if want := (tunnel.CopyTake{Project: "p1", Machine: "m2", For: "m1"}); take != want {
		t.Fatalf("copy.take = %+v, want %+v", take, want)
	}
	if got := home(t, fl, "p1"); got != "m2" {
		t.Fatalf("the project's home is %q, want its standby", got)
	}
	if asides(t, fl) != 1 {
		t.Fatal("nothing written down for the computer that held it to put its rows aside")
	}
	if d := bodies(to.Frames(tunnel.KindMoveDone)); len(d) != 1 || d[0] != "p1" {
		t.Fatalf("move.done on the standby = %v, want p1", d)
	}
	var side tunnel.SideCall
	if calls := to.Frames(tunnel.KindSideCall); len(calls) != 1 || json.Unmarshal(calls[0].Body, &side) != nil || side.Op != tunnel.SideReplacePaused {
		t.Fatalf("side calls = %v, want one that replaces what was paused", calls)
	}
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

func TestTakeOverForARestoreNamesTheLostComputerAndWhenTheBackupWasMade(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	to := fl.Run(t, "m2", script{tunnel.KindSideCall: says(`{}`)}.answer)
	fl.Hold(t, "m1", held("p1", "m1", ""))
	p := fl.Homes.HeldProjects(t.Context())[0]
	p.Standby = "m2"

	if err := s.TakeOver(t.Context(), p, false, 1234); err != nil {
		t.Fatalf("TakeOver: %v", err)
	}
	var take tunnel.CopyTake
	if takes := to.Frames(tunnel.KindCopyTake); len(takes) != 1 || json.Unmarshal(takes[0].Body, &take) != nil {
		t.Fatalf("copy.take frames = %v", takes)
	}
	if want := (tunnel.CopyTake{Project: "p1", Machine: "m2", Lost: "m1", MadeMs: 1234}); take != want {
		t.Fatalf("copy.take = %+v, want %+v", take, want)
	}
}

func TestAProjectOnItsStandbyGoesBackOnceBothComputersRun(t *testing.T) {
	t.Parallel()
	s, fl, _ := newStandby(t)
	on := fl.Run(t, "m2", script{tunnel.KindCopyList: says(`{}`)}.answer)
	pr := held("p1", "m2", "m2")
	pr.StandbyFor = "m1"
	fl.Hold(t, "m2", pr)

	s.Pass(t.Context())
	if n := len(on.Frames(tunnel.KindCopyReturn)); n != 0 {
		t.Fatal("the project was sent back to a computer that does not run")
	}
	fl.Run(t, "m1", script{tunnel.KindCopyList: says(`{}`)}.answer)
	s.Pass(t.Context())
	s.Pass(t.Context())

	returns := on.Frames(tunnel.KindCopyReturn)
	var take tunnel.CopyTake
	if len(returns) != 1 || json.Unmarshal(returns[0].Body, &take) != nil {
		t.Fatalf("copy.return frames = %v, want one across two passes", returns)
	}
	if want := (tunnel.CopyTake{Project: "p1", Machine: "m2", For: "m1"}); take != want {
		t.Fatalf("copy.return = %+v, want %+v", take, want)
	}
}
