//go:build integration

package state

import (
	"context"
	"errors"
	"slices"
	"testing"

	"example.com/app/shared/db/gen/store"
)

// reviewed has the coordinator review changes under .zeus/memory/, and notes the paths of every batch it is given.
func reviewed(w *world) func() [][]string {
	var got [][]string
	w.s.Reviewer(".zeus/memory/", func(_ context.Context, _ string, holds []store.StateHold) error {
		var ps []string
		for _, h := range holds {
			ps = append(ps, h.Path)
		}
		got = append(got, ps)
		return nil
	})
	return func() [][]string { return slices.Clone(got) }
}

// holdIDs is the id of each hold the coordinator reviews in p1, by path.
func holdIDs(w *world) map[string]string {
	w.t.Helper()
	hs, err := w.s.CoordinatorHolds(context.Background(), "p1")
	w.must(err)
	out := map[string]string{}
	for _, h := range hs {
		out[h.Path] = h.ID
	}
	return out
}

func TestAChangeUnderAReviewersFolderGoesToTheCoordinatorAndNotToAPerson(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	got := reviewed(w)
	w.write(".zeus/policy.yaml", "mode: auto")
	outsideCommit(w)
	w.h.repo.put(".zeus/policy.yaml", "mode: ask")
	w.must(w.s.Watch(ctx, "p1"))
	w.must(w.s.Watch(ctx, "p1"))
	want := [][]string{{".zeus/memory/a.md", ".zeus/memory/gone.md", ".zeus/memory/new.md"}}
	if g := got(); len(g) != 1 || !slices.Equal(g[0], want[0]) {
		t.Fatalf("the coordinator was given %v, want %v once", g, want)
	}
	if cards := w.h.cards(); len(cards) != 1 || !slices.Equal(cards[0], []string{".zeus/policy.yaml"}) {
		t.Fatalf("cards = %v, want one card for the policy alone", cards)
	}
	if ids := holdIDs(w); len(ids) != 3 {
		t.Fatalf("the coordinator's holds = %v", ids)
	}
	if h := w.holds(); h[".zeus/memory/a.md"] != "open" || h[".zeus/policy.yaml"] != "open" {
		t.Errorf("holds = %v", h)
	}
}

func TestTheCoordinatorShowsAndDecidesOneHeldChangeAtATime(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	reviewed(w)
	by := map[string]string{}
	w.s.Importer(".zeus/memory/", func(_ context.Context, _, p string, _ []byte, _ bool, who string) error {
		by[p] = who
		return nil
	})
	w.write(".zeus/policy.yaml", "mode: auto")
	outsideCommit(w)
	w.h.repo.put(".zeus/policy.yaml", "mode: ask")
	w.must(w.s.Watch(ctx, "p1"))
	ids := holdIDs(w)
	for p, want := range map[string][2]string{
		".zeus/memory/a.md": {"one", "two"}, ".zeus/memory/new.md": {"", "new"}, ".zeus/memory/gone.md": {"gone", ""},
	} {
		h, before, after, err := w.s.Held(ctx, "p1", ids[p])
		w.must(err)
		if h.Path != p || string(before) != want[0] || string(after) != want[1] {
			t.Errorf("Held(%s) = %s %q %q, want %q %q", p, h.Path, before, after, want[0], want[1])
		}
	}
	if _, _, _, err := w.s.Held(ctx, "p2", ids[".zeus/memory/a.md"]); !errors.Is(err, ErrNoHold) {
		t.Errorf("another project's hold: %v", err)
	}
	policy, err := w.q.OpenStateHolds(ctx, "p1")
	w.must(err)
	for _, h := range policy {
		if h.Path == ".zeus/policy.yaml" {
			if _, err := w.s.DecideHold(ctx, "p1", h.ID, true, "coordinator"); !errors.Is(err, ErrNoHold) {
				t.Errorf("the coordinator decided a person's card: %v", err)
			}
		}
	}
	_, err = w.s.DecideHold(ctx, "p1", ids[".zeus/memory/a.md"], true, "coordinator")
	w.must(err)
	_, err = w.s.DecideHold(ctx, "p1", ids[".zeus/memory/new.md"], false, "coordinator")
	w.must(err)
	if _, err := w.s.DecideHold(ctx, "p1", ids[".zeus/memory/a.md"], false, "coordinator"); !errors.Is(err, ErrDecided) {
		t.Errorf("a second answer: %v", err)
	}
	w.s.pass(ctx, false)
	w.s.pass(ctx, false)
	if len(by) != 1 || by[".zeus/memory/a.md"] != "coordinator" {
		t.Errorf("imported %v, want a.md by the coordinator alone", by)
	}
	if got, _ := w.h.repo.file(".zeus/memory/a.md"); got != "two" {
		t.Errorf("the kept file is %q", got)
	}
	if _, ok := w.h.repo.file(".zeus/memory/new.md"); ok {
		t.Error("the file put back is still on the branch")
	}
	if h := w.holds(); h[".zeus/memory/a.md"] != "kept" || h[".zeus/memory/new.md"] != "put_back" || h[".zeus/memory/gone.md"] != "open" {
		t.Errorf("holds = %v", h)
	}
}

func TestAChangeTheCoordinatorLeavesUnansweredIsPutBackAfterAWeek(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	reviewed(w)
	outsideCommit(w)
	w.must(w.s.Watch(ctx, "p1"))
	if _, err := w.pool.Exec(ctx, `UPDATE state_holds SET created_at = now() - interval '8 days' WHERE path = '.zeus/memory/a.md'`); err != nil {
		t.Fatal(err)
	}
	w.must(w.s.Watch(ctx, "p1"))
	w.s.pass(ctx, false)
	w.s.pass(ctx, false)
	if got, _ := w.h.repo.file(".zeus/memory/a.md"); got != "one" {
		t.Errorf("a.md is %q a week on, want the writer's version back", got)
	}
	if h := w.holds(); h[".zeus/memory/a.md"] != "put_back" || h[".zeus/memory/new.md"] != "open" {
		t.Errorf("holds = %v", h)
	}
}
