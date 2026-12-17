//go:build integration

package state

import (
	"context"
	"testing"
)

func TestACommitWhoseAnswerWasLostIsStillTheWritersOwn(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.must(w.s.Watch(ctx, "p1"))
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("one"), "Add a"))
	w.h.repo.lose = 1
	if err := w.s.push(ctx, "p1"); err == nil {
		t.Fatal("push with a lost answer succeeded")
	}
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("two"), "Change a"))
	w.must(w.s.Watch(ctx, "p1"))
	if len(w.h.cards()) != 0 {
		t.Fatalf("the writer's own commit was held: %v", w.h.cards())
	}
	w.must(w.s.push(ctx, "p1"))
	if got, _ := w.h.repo.file(".zeus/a.md"); got != "two" || len(w.waiting("p1")) != 0 {
		t.Errorf("a.md = %q, waiting %v", got, w.waiting("p1"))
	}
}
