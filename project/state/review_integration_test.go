//go:build integration

package state

import (
	"context"
	"errors"
	"slices"
	"testing"

	"example.com/app/shared/db/gen/store"
)

// write keeps a change and commits it.
func (w *world) write(p, body string) {
	w.t.Helper()
	w.must(w.s.Write(context.Background(), "p1", p, []byte(body), "Write "+p))
	w.must(w.s.push(context.Background(), "p1"))
}

// outsideCommit leaves the writer's a.md and gone.md on the branch, then changes them as a person on GitHub would:
// a.md edited, gone.md removed, new.md added.
func outsideCommit(w *world) {
	w.t.Helper()
	w.write(".zeus/memory/a.md", "one")
	w.write(".zeus/memory/gone.md", "gone")
	w.h.repo.put(".zeus/memory/a.md", "two")
	w.h.repo.remove(".zeus/memory/gone.md")
	w.h.repo.put(".zeus/memory/new.md", "new")
}

// holds is the status of each hold of p1, by path.
func (w *world) holds() map[string]string {
	w.t.Helper()
	rows, err := w.pool.Query(context.Background(), `SELECT path, status FROM state_holds WHERE project_id = 'p1'`)
	w.must(err)
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var p, st string
		w.must(rows.Scan(&p, &st))
		out[p] = st
	}
	return out
}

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

func TestAPassHandsMemoryToTheCoordinatorOnceAndTheRestToOneCard(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	got := reviewed(w)
	w.write(".zeus/policy.yaml", "mode: auto")
	outsideCommit(w)
	w.h.repo.put(".zeus/policy.yaml", "mode: ask")
	w.must(w.s.Watch(ctx, "p1"))
	w.must(w.s.Watch(ctx, "p1"))
	want := []string{".zeus/memory/a.md", ".zeus/memory/gone.md", ".zeus/memory/new.md"}
	if g := got(); len(g) != 1 || !slices.Equal(g[0], want) {
		t.Fatalf("the coordinator was given %v, want %v once", g, want)
	}
	if cards := w.h.cards(); len(cards) != 1 || !slices.Equal(cards[0], []string{".zeus/policy.yaml"}) {
		t.Fatalf("cards = %v, want one card for the policy alone", cards)
	}
	if ids := holdIDs(w); len(ids) != 3 {
		t.Fatalf("the coordinator's holds = %v", ids)
	}
}

func TestTheCoordinatorSeesAndDecidesOnlyItsOwnHoldsOnce(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	reviewed(w)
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
	a := ids[".zeus/memory/a.md"]
	if _, _, _, err := w.s.Held(ctx, "p2", a); !errors.Is(err, ErrNoHold) {
		t.Errorf("another project's hold shown: %v", err)
	}
	if _, err := w.s.DecideHold(ctx, "p2", a, true, "coordinator"); !errors.Is(err, ErrNoHold) {
		t.Errorf("another project's hold decided: %v", err)
	}
	open, err := w.q.OpenStateHolds(ctx, "p1")
	w.must(err)
	for _, h := range open {
		if h.Path == ".zeus/policy.yaml" {
			if _, err := w.s.DecideHold(ctx, "p1", h.ID, true, "coordinator"); !errors.Is(err, ErrNoHold) {
				t.Errorf("the coordinator decided a person's card: %v", err)
			}
		}
	}
	_, err = w.s.DecideHold(ctx, "p1", a, true, "coordinator")
	w.must(err)
	if _, err := w.s.DecideHold(ctx, "p1", a, false, "coordinator"); !errors.Is(err, ErrDecided) {
		t.Errorf("a second answer: %v", err)
	}
	if h := w.holds(); h[".zeus/memory/a.md"] != "keep" || h[".zeus/policy.yaml"] != "open" {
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
	if got, ok := w.h.repo.file(".zeus/memory/a.md"); !ok || got != "one" {
		t.Errorf("a.md is %q a week on, want the writer's version back", got)
	}
	if h := w.holds(); h[".zeus/memory/a.md"] != "put_back" || h[".zeus/memory/new.md"] != "open" {
		t.Errorf("holds = %v", h)
	}
}
