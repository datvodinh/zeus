//go:build integration

package state

import (
	"context"
	"maps"
	"slices"
	"testing"
)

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

func TestACommitTheWriterDidNotMakeIsHeldForAPerson(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	outsideCommit(w)
	w.must(w.s.Watch(ctx, "p1"))
	w.must(w.s.Watch(ctx, "p1"))
	cards := w.h.cards()
	if len(cards) != 1 || !slices.Equal(cards[0], []string{".zeus/memory/a.md", ".zeus/memory/gone.md", ".zeus/memory/new.md"}) {
		t.Fatalf("cards = %v, want one card for the three files", cards)
	}
	if got := w.holds("p1"); len(got) != 3 || got[".zeus/memory/a.md"] != "open" {
		t.Errorf("holds = %v", got)
	}
	w.must(w.s.Write(ctx, "p1", ".zeus/memory/a.md", []byte("three"), "Change a"))
	w.must(w.s.Write(ctx, "p1", ".zeus/memory/b.md", []byte("b"), "Add b"))
	w.must(w.s.push(ctx, "p1"))
	if got, _ := w.h.repo.file(".zeus/memory/a.md"); got != "two" {
		t.Errorf("a held file was written over: %q", got)
	}
	if got, _ := w.h.repo.file(".zeus/memory/b.md"); got != "b" {
		t.Errorf("a file not held waited: %q", got)
	}
	if _, ok := w.waiting("p1")[".zeus/memory/a.md"]; !ok {
		t.Error("the write to the held file was dropped instead of waiting")
	}
}

func TestKeepTakesTheChangesIntoTheRecords(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	type imported struct {
		body  string
		found bool
		by    string
	}
	got := map[string]imported{}
	w.s.Importer(".zeus/memory/", func(_ context.Context, _, p string, body []byte, found bool, by string) error {
		got[p] = imported{string(body), found, by}
		return nil
	})
	outsideCommit(w)
	w.must(w.s.Watch(ctx, "p1"))
	w.must(w.s.Write(ctx, "p1", ".zeus/memory/a.md", []byte("three"), "Change a"))
	w.s.Decide(ctx, "ap_1", true, "Dat")
	w.s.pass(ctx, false)
	want := map[string]imported{
		".zeus/memory/a.md": {"two", true, "Dat"}, ".zeus/memory/new.md": {"new", true, "Dat"}, ".zeus/memory/gone.md": {"", false, "Dat"},
	}
	if !maps.Equal(got, want) {
		t.Fatalf("imported %v, want %v", got, want)
	}
	if h := w.holds("p1"); h[".zeus/memory/a.md"] != "kept" || h[".zeus/memory/gone.md"] != "kept" {
		t.Errorf("holds = %v", h)
	}
	if k := w.known(); k[".zeus/memory/a.md"] != BlobSHA([]byte("two")) || k[".zeus/memory/gone.md"] != "" || k[".zeus/memory/new.md"] != BlobSHA([]byte("new")) {
		t.Errorf("the writer knows %v, want the kept versions", k)
	}
	if _, ok := w.waiting("p1")[".zeus/memory/a.md"]; ok {
		t.Error("a write made before the kept change still waits to go over it")
	}
	if b, _ := w.h.repo.file(".zeus/memory/a.md"); b != "two" {
		t.Errorf("the kept file became %q", b)
	}
	w.must(w.s.Watch(ctx, "p1"))
	if len(w.h.cards()) != 1 {
		t.Errorf("a kept change was asked about again: %v", w.h.cards())
	}
}

func TestPutBackRestoresWhatTheWriterHad(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	outsideCommit(w)
	w.must(w.s.Watch(ctx, "p1"))
	w.s.Decide(ctx, "ap_1", false, "")
	w.s.pass(ctx, false)
	w.s.pass(ctx, false)
	for p, want := range map[string]string{".zeus/memory/a.md": "one", ".zeus/memory/gone.md": "gone"} {
		if got, ok := w.h.repo.file(p); !ok || got != want {
			t.Errorf("%s is %q (%v) after put back, want %q", p, got, ok, want)
		}
	}
	if _, ok := w.h.repo.file(".zeus/memory/new.md"); ok {
		t.Error("a file added outside is still there after put back")
	}
	if h := w.holds("p1"); h[".zeus/memory/a.md"] != "put_back" || h[".zeus/memory/new.md"] != "put_back" {
		t.Errorf("holds = %v", h)
	}
	w.must(w.s.Watch(ctx, "p1"))
	if len(w.h.cards()) != 1 || len(w.waiting("p1")) != 0 {
		t.Errorf("after put back: cards %v, waiting %v", w.h.cards(), w.waiting("p1"))
	}
}

func TestPutBackLetsANewerWriteGoOverTheChange(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	outsideCommit(w)
	w.must(w.s.Watch(ctx, "p1"))
	w.must(w.s.Write(ctx, "p1", ".zeus/memory/a.md", []byte("three"), "Change a"))
	w.s.Decide(ctx, "ap_1", false, "")
	w.s.pass(ctx, false)
	w.s.pass(ctx, false)
	if got, _ := w.h.repo.file(".zeus/memory/a.md"); got != "three" {
		t.Errorf("a.md is %q, want the writer's newer version", got)
	}
}

func TestAStaleCommitIsHeldAndTheRestGoOut(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.write(".zeus/a.md", "one")
	w.h.repo.put(".zeus/a.md", "outside")
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("mine"), "Change a"))
	w.must(w.s.Write(ctx, "p1", ".zeus/b.md", []byte("b"), "Add b"))
	w.must(w.s.push(ctx, "p1"))
	if cards := w.h.cards(); len(cards) != 1 || !slices.Equal(cards[0], []string{".zeus/a.md"}) {
		t.Fatalf("cards = %v, want one for a.md", cards)
	}
	w.must(w.s.push(ctx, "p1"))
	if got, _ := w.h.repo.file(".zeus/a.md"); got != "outside" {
		t.Errorf("a.md = %q: a version the writer never saw was written over", got)
	}
	if got, _ := w.h.repo.file(".zeus/b.md"); got != "b" {
		t.Errorf("b.md = %q, want it committed once a.md was held", got)
	}
}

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

func TestTheWriterTakesTheBranchAsItIsOnce(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.h.repo.put(".zeus/memory/x.md", "from before")
	w.h.repo.put(InstructionsFile, "from before")
	w.must(w.s.Watch(ctx, "p1"))
	if len(w.h.cards()) != 0 {
		t.Fatalf("what the branch had before was held: %v", w.h.cards())
	}
	if k := w.known(); len(k) != 2 || k[".zeus/memory/x.md"] != BlobSHA([]byte("from before")) {
		t.Errorf("the writer knows %v", k)
	}
	head, err := w.q.GetStateHead(ctx, "p1")
	if err != nil || head.Repository != "acme/web" {
		t.Errorf("state head = %+v, %v", head, err)
	}
	w.h.repo.put(".zeus/memory/x.md", "after")
	w.must(w.s.Watch(ctx, "p1"))
	if len(w.h.cards()) != 1 {
		t.Errorf("a change after the branch was taken was not held: %v", w.h.cards())
	}
	if _, err := w.pool.Exec(ctx, `UPDATE projects SET repository = 'acme/other' WHERE id = 'p1'`); err != nil {
		t.Fatal(err)
	}
	w.h.repo.put(".zeus/memory/y.md", "in the other repository")
	w.must(w.s.Watch(ctx, "p1"))
	if k := w.known(); k[".zeus/memory/y.md"] == "" {
		t.Errorf("a new repository was not taken as it is: %v", k)
	}
	if len(w.h.cards()) != 1 {
		t.Errorf("the new repository's files were held: %v", w.h.cards())
	}
}
