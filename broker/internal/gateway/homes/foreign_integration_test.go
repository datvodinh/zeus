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

func computerEvent(id string) *pb.StreamEvent {
	return &pb.StreamEvent{
		Id: "machine:" + id, Kind: "computer.updated",
		Body: &pb.StreamEvent_Computer{Computer: &pb.ComputerChanged{Machine: &pb.Machine{Id: id, Name: id, Status: "approved"}}},
	}
}

// A computer may speak of what another broker knew. And one that was away while its project was restored on another
// computer speaks of it until its own rows are set aside.
func TestAComputersWordAboutWhatIsNotItsOwnIsDropped(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		stream       string
		strange, own *pb.StreamEvent
	}{
		"a computer that is not yours":     {eventlog.FleetStream, computerEvent("m-old-broker"), computerEvent("m1")},
		"a project another computer holds": {projectsStream, projectEvent("p-restored"), projectEvent("p-own")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := dbtest.Pool(t)
			s := newService(t, pool)
			addMachine(t, pool, "m1")
			if err := s.SetProjectHome(t.Context(), "p-restored", "m2"); err != nil {
				t.Fatal(err)
			}
			app := eventlog.NewSub(16)
			s.log.Subscribe(c.stream, app)
			c.strange.Seq, c.own.Seq = 1, 2
			rec := &records{t: t}
			f := greet(t, s, "m1", rec.answer)
			rec.put(c.stream, c.strange, c.own)
			for _, ev := range []*pb.StreamEvent{c.strange, c.own} {
				if err := f.tun.Send(t.Context(), &pb.HostFrame{Kind: tunnel.KindEmit, Stream: c.stream, Body: marshal(t, ev)}); err != nil {
					t.Fatalf("emit: %v", err)
				}
			}
			select {
			case got := <-app.C:
				if got.Id != c.own.Id {
					t.Fatalf("the app got %s first, want only %s", got.Id, c.own.Id)
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("the word about %s never reached the app", c.own.Id)
			}
			if got := keptIDs(s, c.stream, 0); got != c.own.Id {
				t.Fatalf("kept = %q, want only %s", got, c.own.Id)
			}
			if got := s.shared.Mark("m1", c.stream); got != 2 {
				t.Fatalf("the broker read m1's stream to %d, want 2: the dropped event is read past", got)
			}
		})
	}
}
