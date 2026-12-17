//go:build integration

package artifacts

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"example.com/app/shared/common/artifact"
	"example.com/app/shared/db/gen/store"
)

// T2.6: another thread's version is a proposal the coordinator is told of; show compares it with the live version,
// accept makes it the next version as that thread made it, and the thread hears the answer.
func TestProposalFromAnotherThreadIsAcceptedAsTheNextVersion(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=doc&title=Q4+plan", map[string]string{"index.md": "# Q4\n\nold line\n", "a.png": "p"})
	out := w.published("r2", "kind=doc&artifact=q4-plan&base=1&note=tighter", map[string]string{"index.md": "# Q4\n\nnew line\n", "b.png": "q"})
	id, _ := out["proposal"].(string)
	if out["status"] != "proposed" || id == "" {
		t.Fatalf("answered %v", out)
	}
	if w.live().Version != 1 {
		t.Fatal("a proposal went live before the coordinator accepted it")
	}
	if len(w.h.wakes) != 1 || !strings.Contains(w.h.wakes[0], `Thread "Other work" proposes v2 of "Q4 plan" (q4-plan), which thread "Plan Q4" made: tighter`) {
		t.Fatalf("wakes = %v", w.h.wakes)
	}
	shown, err := w.s.Review(ctx, "p1", map[string]any{"proposal": id, "action": "show"})
	if err != nil {
		t.Fatal(err)
	}
	if shown["stale"] != false || !strings.Contains(shown["entry_diff"].(string), "-old line\n+new line") ||
		len(shown["added"].([]string)) != 1 || len(shown["removed"].([]string)) != 1 || len(shown["changed"].([]string)) != 1 {
		t.Fatalf("show = %v", shown)
	}
	if _, err := w.s.Review(ctx, "p2", map[string]any{"proposal": id, "action": "accept"}); err == nil {
		t.Fatal("another project's coordinator accepted it")
	}
	done, err := w.s.Review(ctx, "p1", map[string]any{"proposal": id, "action": "accept"})
	if err != nil || done["status"] != "accepted" || done["version"] != int32(2) {
		t.Fatalf("accept = %v, %v", done, err)
	}
	live := w.live()
	if live.Version != 2 || live.ThreadID != "th_2" || live.Note != "tighter" {
		t.Fatalf("live = %+v", live)
	}
	if a, _ := w.q.GetArtifact(ctx, store.GetArtifactParams{ProjectID: "p1", Name: "q4-plan"}); a.ThreadID != "th_1" {
		t.Fatalf("the artifact changed hands: %+v", a)
	}
	if last := w.h.delivered[len(w.h.delivered)-1]; !strings.HasPrefix(last, "th_2 system The coordinator accepted your proposal "+id+": it is v2") {
		t.Fatalf("delivered %v", w.h.delivered)
	}
	if _, err := w.s.Review(ctx, "p1", map[string]any{"proposal": id, "action": "reject", "note": "no"}); err == nil {
		t.Fatal("decided twice")
	}
}

// T2.6: a proposal made on a version that is no longer live is never accepted; reject needs a reason.
func TestAStaleProposalIsNeverAcceptedAndARejectSaysWhy(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=doc&title=Q4+plan", map[string]string{"index.md": "a"})
	first := w.published("r2", "kind=doc&artifact=q4-plan&base=1", map[string]string{"index.md": "b"})["proposal"].(string)
	second := w.published("r2", "kind=doc&artifact=q4-plan&base=1", map[string]string{"index.md": "c"})["proposal"].(string)
	w.published("r1", "kind=doc&artifact=q4-plan&base=1", map[string]string{"index.md": "d"})
	got, err := w.s.Review(ctx, "p1", map[string]any{"proposal": first, "action": "accept"})
	if err != nil || got["status"] != "stale" || w.live().Version != 2 {
		t.Fatalf("accepted a stale one: %v, %v", got, err)
	}
	if !strings.Contains(w.h.delivered[len(w.h.delivered)-1], "make your change on v2 and publish again") {
		t.Fatalf("delivered %v", w.h.delivered)
	}
	if _, err := w.s.Review(ctx, "p1", map[string]any{"proposal": second, "action": "reject"}); err == nil {
		t.Fatal("rejected with no reason")
	}
	if got, err := w.s.Review(ctx, "p1", map[string]any{"proposal": second, "action": "reject", "note": "the owner is on it"}); err != nil || got["status"] != "rejected" {
		t.Fatalf("reject = %v, %v", got, err)
	}
	if rec := w.publish("r2", "kind=doc&artifact=q4-plan&base=1", map[string]string{"index.md": "e"}); rec.Code != http.StatusConflict {
		t.Fatalf("a proposal on an old version: %d %s", rec.Code, rec.Body)
	}
}

// T2.6: retract takes the artifact off every app: its records and comments go, the blobs only it kept go, its folder
// is deleted from git, and the apps are told.
func TestRetractTakesAnArtifactOffEveryApp(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.published("r1", "kind=doc&title=Q4+plan", map[string]string{"index.md": "only here", "shared.png": "both"})
	w.published("r2", "kind=doc&title=Other", map[string]string{"index.md": "elsewhere", "shared.png": "both"})
	w.git.take()
	if _, err := w.s.Retract(ctx, "p1", "q4-plan", ""); err == nil {
		t.Fatal("retracted with no reason")
	}
	if _, err := w.s.Retract(ctx, "p1", "q4-plan", "Dana asked to take it down"); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Version(ctx, "p1", "q4-plan", 0); err == nil {
		t.Fatal("its versions are still kept")
	}
	if w.s.blobs.Has(artifact.BlobName("p1", shaHex([]byte("only here")))) || !w.s.blobs.Has(artifact.BlobName("p1", shaHex([]byte("both")))) {
		t.Fatal("the blobs kept are wrong")
	}
	got := w.git.take()
	if len(got) != 3 || got[0] != "-"+dir+"artifact.yaml" {
		t.Fatalf("git = %v", got)
	}
	last := w.h.emits[len(w.h.emits)-1]
	if a := last.ev.GetArtifactChanged().GetArtifact(); a == nil || !a.Retracted || a.Name != "q4-plan" {
		t.Fatalf("the apps were told %v", last.ev)
	}
}
