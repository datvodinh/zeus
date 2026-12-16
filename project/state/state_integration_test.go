//go:build integration

package state

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/seam"
)

func TestWriteKeepsTheFileUntilItsCommit(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("one"), "Add a"))
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("two"), "Change a"))
	rows := w.waiting("p1")
	if len(rows) != 1 || string(rows[".zeus/a.md"].Body) != "two" || rows[".zeus/a.md"].Message != "Change a" || rows[".zeus/a.md"].Deleted {
		t.Fatalf("waiting = %+v, want one row with the newer write", rows)
	}
	if n := w.s.Unpushed(ctx, "p1"); n != 1 {
		t.Errorf("Unpushed = %d, want 1", n)
	}
	body, found, err := w.s.Read(ctx, "p1", ".zeus/a.md")
	if err != nil || !found || string(body) != "two" {
		t.Errorf("Read = %q, %v, %v; want the waiting write", body, found, err)
	}
	if !slices.Equal(w.h.changed, []string{"p1", "p1"}) {
		t.Errorf("the project's row was refreshed %v, want once a write", w.h.changed)
	}
	if len(w.h.asked) != 0 {
		t.Errorf("a waiting file was read from the git host: %v", w.h.asked)
	}
}

func TestWriteRefusals(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	wantCode(t, w.s.Write(ctx, "nope", ".zeus/a.md", []byte("x"), ""), "not_found")
	wantCode(t, w.s.Delete(ctx, "nope", ".zeus/a.md", ""), "not_found")
	if err := w.s.Write(ctx, "p2", ".zeus/a.md", []byte("x"), ""); !errors.Is(err, ErrNoRepository) {
		t.Errorf("Write to a project with no repository: %v, want ErrNoRepository", err)
	}
	if err := w.s.Delete(ctx, "p2", ".zeus/a.md", ""); !errors.Is(err, ErrNoRepository) {
		t.Errorf("Delete in a project with no repository: %v, want ErrNoRepository", err)
	}
	wantCode(t, w.s.Write(ctx, "p1", ".zeus/a.md", []byte("sk-ant-api03-abcdEFGH"), ""), "secret_in_state")
	wantCode(t, w.s.Write(ctx, "p1", "README.md", []byte("x"), ""), "bad_request")
	if len(w.waiting("p1"))+len(w.waiting("p2")) != 0 || len(w.h.changed) != 0 {
		t.Errorf("a refused write kept something: %v %v", w.waiting("p1"), w.h.changed)
	}
}

func TestReadIsWhatTheWriterMadeNotWhatTheBranchHas(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.h.repo.put(".zeus/a.md", "at the head")
	body, found, err := w.s.Read(ctx, "p1", ".zeus/a.md")
	if err != nil || !found || string(body) != "at the head" {
		t.Fatalf("Read before the writer took the branch = %q, %v, %v", body, found, err)
	}
	w.must(w.s.Watch(ctx, "p1"))
	w.h.repo.put(".zeus/a.md", "changed outside")
	w.h.repo.put(".zeus/b.md", "added outside")
	if body, found, err := w.s.Read(ctx, "p1", ".zeus/a.md"); err != nil || !found || string(body) != "at the head" {
		t.Errorf("Read after a change outside = %q, %v, %v; want the version the writer took", body, found, err)
	}
	if _, found, err := w.s.Read(ctx, "p1", ".zeus/b.md"); found || err != nil {
		t.Errorf("a file only the branch has was read: found %v, err %v", found, err)
	}
	if _, found, err := w.s.Read(ctx, "p2", ".zeus/a.md"); found || err != nil {
		t.Errorf("Read in a project with no repository: found %v, err %v", found, err)
	}
	w.must(w.s.Delete(ctx, "p1", ".zeus/a.md", "Remove a"))
	if _, found, err := w.s.Read(ctx, "p1", ".zeus/a.md"); found || err != nil {
		t.Errorf("Read of a file whose removal waits: found %v, err %v", found, err)
	}
	w.h.repoErr = errors.New("git host is away")
	w.must(w.s.Write(ctx, "p1", ".zeus/c.md", []byte("c"), ""))
	if body, found, err := w.s.Read(ctx, "p1", ".zeus/c.md"); err != nil || !found || string(body) != "c" {
		t.Errorf("a waiting write was not read with the git host away: %q, %v, %v", body, found, err)
	}
}

func TestPushNamesTheVersionEachFileWasMadeFrom(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.h.repo.put(".zeus/old.md", "old")
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("a"), "Add a"))
	w.must(w.s.Write(ctx, "p1", ".zeus/b.md", []byte("b"), "Add b"))
	w.must(w.s.Write(ctx, "p1", ".zeus/c.md", nil, "Add b"))
	w.must(w.s.Delete(ctx, "p1", ".zeus/old.md", ""))
	w.must(w.s.Delete(ctx, "p1", ".zeus/never-there.md", "Remove nothing"))
	w.h.repo.moved = 2
	w.must(w.s.push(ctx, "p1"))

	commits := w.h.repo.made()
	if len(commits) != 1 {
		t.Fatalf("%d commits, want one after two moved heads", len(commits))
	}
	c := commits[0]
	if c.branch != stategit.IntegrationBranch {
		t.Errorf("committed to %q", c.branch)
	}
	if want := "Update 4 files of .zeus\n\n- Add a\n- Add b"; c.message != want {
		t.Errorf("message = %q, want %q", c.message, want)
	}
	bases := map[string]string{}
	for _, ch := range c.changes {
		bases[ch.Path] = ch.Base
	}
	want := map[string]string{".zeus/a.md": seam.NoFile, ".zeus/b.md": seam.NoFile, ".zeus/c.md": seam.NoFile, ".zeus/old.md": BlobSHA([]byte("old"))}
	if !maps.Equal(bases, want) {
		t.Errorf("bases = %v, want %v: the removal of a file the branch never had is left out", bases, want)
	}
	if got := slices.Sorted(maps.Keys(w.h.repo.files)); !slices.Equal(got, []string{".zeus/a.md", ".zeus/b.md", ".zeus/c.md"}) {
		t.Errorf("the branch now has %v", got)
	}
	if got := w.known(); len(got) != 3 || got[".zeus/a.md"] != BlobSHA([]byte("a")) || got[".zeus/old.md"] != "" {
		t.Errorf("the writer knows %v", got)
	}
	if len(w.waiting("p1")) != 0 {
		t.Errorf("rows still wait after the commit: %v", w.waiting("p1"))
	}
	if len(w.h.cards()) != 0 {
		t.Errorf("the writer's own commit was held: %v", w.h.cards())
	}
}

func TestPushWithOneMessageUsesIt(t *testing.T) {
	w := newWorld(t)
	w.write(".zeus/a.md", "a")
	if got := w.h.repo.made()[0].message; got != "Write .zeus/a.md" {
		t.Fatalf("message = %q", got)
	}
}

func TestPushThatFailsKeepsWhatWaits(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("a"), "Add a"))
	away := errors.New("git host is away")
	w.h.repo.failWith = away
	if err := w.s.push(ctx, "p1"); !errors.Is(err, away) {
		t.Fatalf("push error = %v, want the git host's", err)
	}
	w.h.repo.failWith = nil
	w.h.repo.moved = 3
	if err := w.s.push(ctx, "p1"); !errors.Is(err, seam.ErrMoved) {
		t.Fatalf("push after three moved heads: %v, want ErrMoved", err)
	}
	if len(w.waiting("p1")) != 1 {
		t.Fatalf("the write was dropped though it was never committed")
	}
	w.must(w.s.push(ctx, "p1"))
	if len(w.waiting("p1")) != 0 {
		t.Error("the write still waits after its commit")
	}
}

func TestPushOfOnlyAVoidRemovalCommitsNothingAndClearsIt(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.must(w.s.Delete(ctx, "p1", ".zeus/never-there.md", ""))
	w.must(w.s.push(ctx, "p1"))
	if len(w.h.repo.made()) != 0 || len(w.waiting("p1")) != 0 {
		t.Fatalf("commits %v, waiting %v; want neither", w.h.repo.made(), w.waiting("p1"))
	}
}

func TestLoopCommitsWhenKicked(t *testing.T) {
	w := newWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		w.s.Loop(ctx, time.Hour)
		close(done)
	}()
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("a"), "Add a"))
	deadline := time.Now().Add(10 * time.Second)
	for len(w.h.repo.made()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the loop made no commit within 10s of a write")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the loop did not end with its context")
	}
}

// single-writer: a computer back from away waits for the broker's mirror before it writes, so a project its standby
// took over meanwhile is set aside first. Paused, a write waits; resumed, it is committed at once.
func TestAPausedLoopCommitsOnlyOnceResumed(t *testing.T) {
	w := newWorld(t)
	ctx := t.Context()
	w.s.Pause()
	go w.s.Loop(ctx, 20*time.Millisecond)
	w.must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("a"), "Add a"))
	time.Sleep(300 * time.Millisecond)
	if made := w.h.repo.made(); len(made) != 0 {
		t.Fatalf("a paused writer committed %v", made)
	}
	w.s.Resume()
	deadline := time.Now().Add(10 * time.Second)
	for len(w.h.repo.made()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the resumed writer made no commit within 10s")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestInstructionsAreTheRecordsAndTheFileFollowsThem(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	project := func() store.Project {
		p, err := w.q.GetProject(ctx, "p1")
		w.must(err)
		return p
	}
	w.must(w.s.Watch(ctx, "p1"))
	if got := w.s.Instructions(ctx, project()); got != "from the records" {
		t.Fatalf("Instructions = %q", got)
	}
	if row := w.waiting("p1")[InstructionsFile]; string(row.Body) != "from the records" {
		t.Fatalf("the records' copy was not written out: %+v", w.waiting("p1"))
	}
	w.must(w.s.push(ctx, "p1"))
	w.h.repo.put(InstructionsFile, "from the file")
	if got := w.s.Instructions(ctx, project()); got != "from the records" {
		t.Fatalf("Instructions = %q after a change on the branch, want the records'", got)
	}
	if len(w.waiting("p1")) != 0 {
		t.Fatalf("the writer wrote the file again over a change it has not seen: %v", w.waiting("p1"))
	}
	if p := project(); p.Instructions != "from the records" {
		t.Errorf("the records took the branch's change: %q", p.Instructions)
	}
	w.must(w.q.SetProjectInstructions(ctx, store.SetProjectInstructionsParams{ID: "p1", Instructions: "newer"}))
	w.h.repoErr = errors.New("git host is away")
	if got := w.s.Instructions(ctx, project()); got != "newer" || string(w.waiting("p1")[InstructionsFile].Body) != "newer" {
		t.Errorf("Instructions = %q, waiting %v; want the records' new text, written out", got, w.waiting("p1"))
	}
	w.must(w.q.SetProjectInstructions(ctx, store.SetProjectInstructionsParams{ID: "p1", Instructions: ""}))
	w.s.Instructions(ctx, project())
	if row := w.waiting("p1")[InstructionsFile]; !row.Deleted {
		t.Errorf("cleared instructions left their file: %+v", row)
	}
}

func TestThreadResolvedKeepsTheSummaryAndLeavesASecretOut(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.s.ThreadResolved(ctx, store.Thread{ID: "th_1", ProjectID: "p1", Title: "Fix login"}, "It works now.")
	row := w.waiting("p1")[ThreadFile("th_1")]
	if !strings.Contains(string(row.Body), "It works now.") || row.Message != "Summary of the thread Fix login" {
		t.Fatalf("row = %q / %q", row.Body, row.Message)
	}
	w.s.ThreadResolved(ctx, store.Thread{ID: "th_2", ProjectID: "p1", Title: "Rotate"}, "the new key is AKIAIOSFODNN7EXAMPLE")
	body := string(w.waiting("p1")[ThreadFile("th_2")].Body)
	if strings.Contains(body, "AKIA") || !strings.Contains(body, "held what looks like a secret") {
		t.Fatalf("a summary with a secret was kept as:\n%s", body)
	}
	w.s.ThreadResolved(ctx, store.Thread{ID: "th_3", ProjectID: "p2", Title: "No repo"}, "x")
	if len(w.waiting("p2")) != 0 {
		t.Error("a summary was kept for a project with no repository")
	}
}
