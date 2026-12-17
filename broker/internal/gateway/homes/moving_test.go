package homes

import (
	"testing"

	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestSettledAnswersAtOnceWhenNothingMoves(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	if !s.Settled(t.Context(), "project", "p1") {
		t.Fatal("a project that does not move is not settled")
	}
	s.SetMoving("p1", true)
	if !s.Settled(t.Context(), "project", "p2") {
		t.Fatal("another project waits for the one that moves")
	}
}

func TestMovedForgetsWhoHeldWhatAndHasAppsReadAgain(t *testing.T) {
	t.Parallel()
	s := newService(t, noDatabase(t))
	s.remember("thread", "t1", "")
	s.remember("run", "r1", "old")
	sub := eventlog.NewSub(1)
	s.Subscribe("chat:p1", sub)
	s.Moved("p1", "new")
	if got := s.Owner(t.Context(), "project", "p1"); got != "new" {
		t.Fatalf("owner of the project = %q, want where it went", got)
	}
	s.mu.Lock()
	n := len(s.owners)
	s.mu.Unlock()
	if n != 1 {
		t.Fatalf("%d owners remembered after a move, want only the project's", n)
	}
	select {
	case <-sub.Behind:
	default:
		t.Fatal("an app that follows a stream was not told to read again")
	}
	// A subscriber already told is not blocked on.
	s.Moved("p1", "newer")
	s.Moved("p1", "newest")
	if got := s.Owner(t.Context(), "project", "p1"); got != "newest" {
		t.Fatalf("owner = %q", got)
	}
}

func TestMovingIsLaidOverTheRow(t *testing.T) {
	t.Parallel()
	pool := noDatabase(t)
	s := newService(t, pool)
	row := &pb.Project{Id: "p1", Name: "Billing web", CoordinatorMachine: "mac-studio", CoordinatorState: "ready"}
	other := &pb.Project{Id: "p2", CoordinatorState: "away"}
	if got := s.Lay(row); got.CoordinatorState != "ready" {
		t.Fatalf("before the move the row says %q", got.CoordinatorState)
	}

	s.MoveBegun(t.Context(), "p1", row)
	laid := s.Lay(row)
	if laid.CoordinatorState != "moving" || laid.CoordinatorMachine != "mac-studio" || laid.Name != "Billing web" {
		t.Fatalf("during the move the row is %v, want moving to mac-studio", laid)
	}
	if row.CoordinatorState != "ready" {
		t.Fatal("laying moving changed the row it was given")
	}
	if got := s.Lay(other); got.CoordinatorState != "away" {
		t.Fatalf("another project says %q", got.CoordinatorState)
	}
	ev := &pb.StreamEvent{Id: "p:p1", Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: row}}}
	if got := s.layEvent(ev).GetProjectChanged().GetProject().GetCoordinatorState(); got != "moving" {
		t.Fatalf("a row its computer sends during the move says %q", got)
	}
	if ev.GetProjectChanged().GetProject().GetCoordinatorState() != "ready" {
		t.Fatal("laying moving changed the computer's event")
	}

	s.MoveEnded(t.Context(), "p1", false, nil)
	if got := s.Lay(row); got.CoordinatorState != "ready" {
		t.Fatalf("after a move called off the row says %q", got.CoordinatorState)
	}
	s.MoveBegun(t.Context(), "p1", row)
	s.MoveEnded(t.Context(), "p1", true, nil)
	if got := s.Lay(row); got.CoordinatorState != "ready" {
		t.Fatalf("after a move that landed the row says %q", got.CoordinatorState)
	}

	// The broker stops in the middle of a move: the move ends with it, and nothing says moving after the start.
	s.MoveBegun(t.Context(), "p1", row)
	again := newService(t, pool)
	if got := again.Lay(row); got.CoordinatorState != "ready" {
		t.Fatalf("after a restart the row says %q", got.CoordinatorState)
	}
}
