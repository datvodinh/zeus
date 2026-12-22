package daemon

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/shared/media"
	"example.com/app/worker/daemon/snapshots"
)

// TestPicturesStopWithTheConnection: the switch may go off while the computer is away, so its pictures end with the
// connection and start again only when the broker says on.
func TestPicturesStopWithTheConnection(t *testing.T) {
	alone(t)
	a := newAuthority(t)
	st := pairedState(t, a)
	b := newTLSBroker(t, a, "/v1/daemon", nil, func(*wire.Conn, *pb.Request) (*pb.Response, error) { return nil, nil })
	st.DaemonURL = b.srv.URL
	d, err := New(st, Config{RecordsURL: noRecords}, quiet)
	if err != nil {
		t.Fatal(err)
	}
	var taken atomic.Int32
	d.snaps = snapshots.New(snapshots.Config{
		Rules: snapshots.Rules{Every: time.Millisecond, ActiveWithin: time.Minute}, Poll: 2 * time.Millisecond,
		Can:    func() string { return "" },
		Read:   func() (snapshots.Reading, error) { return snapshots.Reading{}, nil },
		Take:   func() (media.Still, error) { taken.Add(1); return media.Still{}, nil },
		Send:   func(context.Context, media.Still) {},
		Report: func(context.Context, string, string) {},
	})
	t.Cleanup(d.snaps.Off)
	until := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); !ok(); time.Sleep(2 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("never: %s", what)
			}
		}
	}
	ended := make(chan struct{})
	go func() {
		_ = d.session(t.Context(), nil)
		close(ended)
	}()
	until("the connection", func() bool { return len(b.connections()) == 1 })
	conn := b.connections()[0]
	if err := conn.Push(t.Context(), &pb.Event{Kind: &pb.Event_SnapshotSwitch{SnapshotSwitch: &pb.SnapshotSwitch{On: true}}}); err != nil {
		t.Fatal(err)
	}
	until("a picture", func() bool { return taken.Load() > 0 })
	conn.Close("gone")
	<-ended
	time.Sleep(20 * time.Millisecond)
	n := taken.Load()
	time.Sleep(100 * time.Millisecond)
	if taken.Load() != n {
		t.Fatal("the computer kept taking pictures with no broker to say on")
	}
}
