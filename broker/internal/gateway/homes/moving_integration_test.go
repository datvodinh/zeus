//go:build integration

package homes

import (
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestAMoveIsToldOnTheProjectsStream(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	app := eventlog.NewSub(16)
	s.log.Subscribe(projectsStream, app)
	f := greet(t, s, "linux-01", (&records{t: t}).answer)
	if err := s.SetProjectHome(t.Context(), "p1", "linux-01"); err != nil {
		t.Fatalf("project home: %v", err)
	}
	row := &pb.Project{Id: "p1", Name: "Billing web", CoordinatorMachine: "mac-studio", CoordinatorState: "ready"}
	s.SaveProject(t.Context(), row)
	next := func(what string) *pb.Project {
		t.Helper()
		select {
		case ev := <-app.C:
			return ev.GetProjectChanged().GetProject()
		case <-time.After(5 * time.Second):
			t.Fatalf("the apps were not told %s", what)
			return nil
		}
	}

	s.MoveBegun(t.Context(), "p1", row)
	if got := next("the move began"); got.GetCoordinatorState() != "moving" || got.GetCoordinatorMachine() != "mac-studio" {
		t.Fatalf("at the start the apps got %v", got)
	}
	// What the computer sends during the move says moving too, and is kept as it sent it.
	changed := proto.Clone(row).(*pb.Project)
	changed.NeedsYou = 1
	body := marshal(t, &pb.StreamEvent{Id: "p:p1", Seq: 1, Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: changed}}})
	if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: projectsStream, Body: body}); err != nil {
		t.Fatalf("emit: %v", err)
	}
	if got := next("the computer's row"); got.GetCoordinatorState() != "moving" || got.GetNeedsYou() != 1 {
		t.Fatalf("the computer's row during the move reached the apps as %v", got)
	}
	if got := s.storedRow(t.Context(), "p1"); got.GetCoordinatorState() != "ready" || got.GetNeedsYou() != 1 {
		t.Fatalf("the broker stored %v", got)
	}

	// Called off: the row as its computer last sent it.
	s.MoveEnded(t.Context(), "p1", false, nil)
	if got := next("the move was called off"); got.GetCoordinatorState() != "ready" || got.GetNeedsYou() != 1 {
		t.Fatalf("after the move was called off the apps got %v", got)
	}
	// Landed: the computer it went to says so; the broker says nothing more.
	s.MoveBegun(t.Context(), "p1", row)
	next("the second move began")
	s.MoveEnded(t.Context(), "p1", true, nil)
	s.MoveEnded(t.Context(), "p1", false, nil)
	select {
	case ev := <-app.C:
		t.Fatalf("after a move that landed the broker told %v", ev)
	case <-time.After(200 * time.Millisecond):
	}
}
