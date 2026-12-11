//go:build integration

package kept

import (
	"testing"

	"example.com/app/shared/db/dbtest"
	pb "example.com/app/shared/gen/protocolv1"
)

// What one broker kept, the next reads: the latest of each item, never an older one, and each mark as it was set.
func TestTheNextBrokerReadsWhatWasKept(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store := Postgres{Pool: dbtest.Pool(t)}
	l := New(store)
	l.Failed = func(err error) { t.Fatalf("store: %v", err) }
	l.Keep(ctx, "inbox", "linux", &pb.StreamEvent{Id: "ap:a1", Seq: 3, Kind: "approval.requested"}, 7)
	l.Keep(ctx, "inbox", "linux", &pb.StreamEvent{Id: "ap:a1", Seq: 5, Kind: "approval.resolved"}, 8)
	l.Keep(ctx, "inbox", "mac", &pb.StreamEvent{Id: "ap:a2", Seq: 6, Kind: "approval.requested"}, 2)
	l.Keep(ctx, "projects", "", &pb.StreamEvent{Id: "p:p1", Seq: 4, Kind: "project.changed"}, 0)
	l.Keep(ctx, "projects", "", &pb.StreamEvent{Id: "p:p2", Seq: 9, Kind: "project.changed"}, 0)
	l.DropWhere(ctx, func(ev *pb.StreamEvent) bool { return ev.Id == "p:p2" })
	l.SetMark(ctx, "mac", "inbox", 0)
	// A row written by an older event never replaces a newer one.
	if err := store.Keep(ctx, Row{Stream: "inbox", Machine: "linux", Event: &pb.StreamEvent{Id: "ap:a1", Seq: 4}}, nil, 0); err != nil {
		t.Fatal(err)
	}

	next := New(store)
	if err := next.Load(ctx); err != nil {
		t.Fatalf("load: %v", err)
	}
	inbox := next.Between("inbox", 0, 100)
	if len(inbox) != 2 || inbox[0].Id != "ap:a1" || inbox[0].Kind != "approval.resolved" || inbox[1].Id != "ap:a2" {
		t.Fatalf("inbox kept %v", inbox)
	}
	if got := next.Between("projects", 0, 100); len(got) != 1 || got[0].Id != "p:p1" {
		t.Fatalf("projects kept %v", got)
	}
	if next.Mark("linux", "inbox") != 8 || next.Mark("mac", "inbox") != 0 || next.Mark("", "projects") != 0 {
		t.Fatalf("marks linux %d, mac %d", next.Mark("linux", "inbox"), next.Mark("mac", "inbox"))
	}
}
