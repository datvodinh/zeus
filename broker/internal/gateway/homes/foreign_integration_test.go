//go:build integration

package homes

import (
	"testing"
	"time"

	"example.com/app/shared/common/tunnel"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func computerEvent(id string, seq uint64) *pb.StreamEvent {
	return &pb.StreamEvent{
		Id: "machine:" + id, Seq: seq, Kind: "computer.updated",
		Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: &pb.Machine{Id: id, Name: id, Status: "approved"}}},
	}
}

func TestAComputersWordAboutAComputerThatIsNotYoursIsDropped(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	addMachine(t, pool, "m1")
	app := eventlog.NewSub(16)
	s.log.Subscribe(eventlog.FleetStream, app)
	rec := &records{t: t}
	f := greet(t, s, "m1", rec.answer)
	ghost, own := computerEvent("m-old-broker", 1), computerEvent("m1", 2)
	rec.put(eventlog.FleetStream, ghost, own)
	for _, ev := range []*pb.StreamEvent{ghost, own} {
		if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: eventlog.FleetStream, Body: marshal(t, ev)}); err != nil {
			t.Fatalf("emit: %v", err)
		}
	}
	select {
	case got := <-app.C:
		if got.Id != own.Id {
			t.Fatalf("the app got %s first, want only the computer that is yours", got.Id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the word about m1 never reached the app")
	}
	if got := keptIDs(s, eventlog.FleetStream, 0); got != own.Id {
		t.Fatalf("kept on fleet = %q, want only %s", got, own.Id)
	}
	if got := s.shared.Mark("m1", eventlog.FleetStream); got != 2 {
		t.Fatalf("the broker read m1's fleet to %d, want 2: the dropped event is read past", got)
	}
}

func TestARowOfAProjectInNoPlaceMakesItsSenderItsHome(t *testing.T) {
	t.Parallel()
	pool := dbtest.Pool(t)
	s := newService(t, pool)
	rec := &records{t: t}
	f := greet(t, s, "mac", rec.answer)
	if got := s.Owner(t.Context(), "project", "p-orphan"); got != "" {
		t.Fatalf("before its row the project is on %q, want nowhere", got)
	}
	if err := s.SetProjectHome(t.Context(), "p-elsewhere", "linux"); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"p-orphan", "p-elsewhere"} {
		ev := &pb.StreamEvent{Id: "p:" + id, Seq: uint64(i + 1), Kind: "project.changed", Body: &pb.StreamEvent_ProjectChanged{ProjectChanged: &pb.ProjectChanged{Project: &pb.Project{Id: id, Name: id}}}}
		rec.put(projectsStream, ev)
		if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: projectsStream, Body: marshal(t, ev)}); err != nil {
			t.Fatalf("emit: %v", err)
		}
	}
	eventually(t, "the orphan's row made mac its home", func() bool { return s.Owner(t.Context(), "project", "p-orphan") == "mac" })
	eventually(t, "both rows were taken", func() bool { return s.Row(t.Context(), "p-elsewhere") != nil })
	if got := s.Owner(t.Context(), "project", "p-elsewhere"); got != "linux" {
		t.Fatalf("a project with a home moved to %q on a row, want it kept on linux", got)
	}
}
