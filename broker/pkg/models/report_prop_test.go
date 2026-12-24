package models

import (
	"context"
	"testing"

	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// Bug: for a moment a list that a computer was asked for counted as there before it was stored, so whoever looked was shown
// the old one as the new one.
// Property: whenever somebody looks, the list is the new one or it is still being asked for.
func TestPropNobodyIsShownAnOldListAsTheNewOne(t *testing.T) {
	t.Parallel()
	models := rapid.SampledFrom([]*pb.Models{{Error: "not signed in"}, {Models: list("gpt-a")}, {Models: list("gpt-a", "gpt-b")}})
	rapid.Check(t, func(rt *rapid.T) {
		f, ctx := newFixture(), context.Background()
		d, looks := f.online(), 0
		for at := int64(1); at <= 3; at++ {
			nu := proto.CloneOf(models.Draw(rt, "list"))
			nu.Harness, nu.FetchedMs = "codex", nowMs()+at
			if m, err := f.svc.List(ctx, "codex", true); err != nil || !m.Refreshing {
				rt.Fatalf("asked for a new one: %v %v", m, err)
			}
			f.db.meanwhile = func() {
				look := f.db.meanwhile
				f.db.meanwhile = nil
				m, err := f.svc.List(ctx, "codex", false)
				if had := f.catalog(t, "codex"); err != nil || !m.Refreshing && (had == nil || !sameList(had, nu)) {
					rt.Fatalf("list %d is shown as the last one while it is %v (%v)", at, had, err)
				}
				looks++
				f.db.meanwhile = look
			}
			if err := f.svc.Report(ctx, d, report(proto.CloneOf(nu))); err != nil {
				rt.Fatal(err)
			}
			f.db.meanwhile = nil
		}
		if looks < 12 {
			rt.Fatalf("nobody looked: %d", looks)
		}
	})
}

// sameList says that a stored list is what a computer brought last: a failed probe only says why.
func sameList(had, nu *pb.Models) bool {
	return had.Error == nu.Error && (nu.Error != "" || proto.Equal(&pb.Models{Models: had.Models}, &pb.Models{Models: nu.Models}) && had.FetchedMs == nu.FetchedMs)
}
