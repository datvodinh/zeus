//go:build integration

package state

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"example.com/app/shared/common/stategit"
	"example.com/app/shared/db/dbtest"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/seam"
)

type commit struct {
	branch, message string
	changes         []seam.FileChange
}

// fakeRepo is a repository kept in memory: one set of files, whatever the branch.
type fakeRepo struct {
	seam.Repo
	mu       sync.Mutex
	files    map[string][]byte
	commits  []commit
	moved    int
	failWith error
	branches []string
	opened   []seam.NewPull
	closed   []int
}

func (r *fakeRepo) ReadFile(_ context.Context, _, path string) ([]byte, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.files[path]
	return b, ok, nil
}

func (r *fakeRepo) Commit(_ context.Context, branch, message string, changes []seam.FileChange) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failWith != nil {
		return "", r.failWith
	}
	if r.moved > 0 {
		r.moved--
		return "", seam.ErrMoved
	}
	for _, c := range changes {
		if c.Delete {
			delete(r.files, c.Path)
		} else {
			r.files[c.Path] = c.Body
		}
	}
	r.commits = append(r.commits, commit{branch, message, changes})
	return "sha1", nil
}

func (r *fakeRepo) ListFiles(_ context.Context, _, prefix string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]string{}
	for p, b := range r.files {
		if strings.HasPrefix(p, prefix) {
			out[p] = BlobSHA(b)
		}
	}
	return out, nil
}

func (r *fakeRepo) BranchFrom(_ context.Context, branch, from string) error {
	r.branches = append(r.branches, branch+"<-"+from)
	return nil
}

func (r *fakeRepo) Open(_ context.Context, p seam.NewPull) (seam.Opened, error) {
	r.opened = append(r.opened, p)
	return seam.Opened{Number: 41 + len(r.opened)}, nil
}

func (r *fakeRepo) Close(_ context.Context, n int) error {
	r.closed = append(r.closed, n)
	return nil
}

func (r *fakeRepo) made() []commit {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.commits)
}

type fakeHost struct {
	repo    *fakeRepo
	repoErr error
	mu      sync.Mutex
	changed []string
	asked   []string
}

func (h *fakeHost) Repo(_ context.Context, repo string) (seam.Repo, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.asked = append(h.asked, repo)
	return h.repo, h.repoErr
}

func (h *fakeHost) Changed(_ context.Context, project string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.changed = append(h.changed, project)
}

type world struct {
	t    *testing.T
	s    *Service
	h    *fakeHost
	pool *pgxpool.Pool
	q    *store.Queries
}

// newWorld is the writer on a real database with p1 (repository acme/web) and p2 (no repository).
func newWorld(t *testing.T) *world {
	t.Helper()
	pool := dbtest.Pool(t)
	h := &fakeHost{repo: &fakeRepo{files: map[string][]byte{}}}
	w := &world{t: t, h: h, pool: pool, q: store.New(pool)}
	w.s = New(w.q, slog.New(slog.NewTextHandler(io.Discard, nil)), h)
	for _, sql := range []string{
		`INSERT INTO projects (id, name, repository, instructions) VALUES ('p1', 'One', 'acme/web', 'from the records')`,
		`INSERT INTO projects (id, name) VALUES ('p2', 'Two')`,
	} {
		if _, err := pool.Exec(context.Background(), sql); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func (w *world) waiting(project string) map[string]store.StateChange {
	w.t.Helper()
	rows, err := w.q.PendingStateChanges(context.Background(), project)
	if err != nil {
		w.t.Fatal(err)
	}
	out := map[string]store.StateChange{}
	for _, r := range rows {
		out[r.Path] = r
	}
	return out
}

func TestWriteKeepsTheFileUntilItsCommit(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if err := w.s.Write(ctx, "p1", ".zeus/a.md", []byte("one"), "Add a"); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Write(ctx, "p1", ".zeus/a.md", []byte("two"), "Change a"); err != nil {
		t.Fatal(err)
	}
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

func TestReadFallsBackToTheGitHost(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.h.repo.files[".zeus/a.md"] = []byte("at the head")
	body, found, err := w.s.Read(ctx, "p1", ".zeus/a.md")
	if err != nil || !found || string(body) != "at the head" {
		t.Fatalf("Read = %q, %v, %v", body, found, err)
	}
	if _, found, err := w.s.Read(ctx, "p1", ".zeus/missing.md"); found || err != nil {
		t.Errorf("Read of a missing file: found %v, err %v", found, err)
	}
	if _, found, err := w.s.Read(ctx, "p2", ".zeus/a.md"); found || err != nil {
		t.Errorf("Read in a project with no repository: found %v, err %v", found, err)
	}
	if err := w.s.Delete(ctx, "p1", ".zeus/a.md", "Remove a"); err != nil {
		t.Fatal(err)
	}
	if _, found, err := w.s.Read(ctx, "p1", ".zeus/a.md"); found || err != nil {
		t.Errorf("Read of a file whose removal waits: found %v, err %v", found, err)
	}
	w.h.repoErr = errors.New("git host is away")
	if _, _, err := w.s.Read(ctx, "p1", ".zeus/other.md"); err == nil {
		t.Error("Read succeeded with the git host away")
	}
}

func TestPushCommitsWhatWaitsAsOneCommit(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.h.repo.files[".zeus/old.md"] = []byte("old")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(w.s.Write(ctx, "p1", ".zeus/a.md", []byte("a"), "Add a"))
	must(w.s.Write(ctx, "p1", ".zeus/b.md", []byte("b"), "Add b"))
	must(w.s.Write(ctx, "p1", ".zeus/c.md", nil, "Add b"))
	must(w.s.Delete(ctx, "p1", ".zeus/old.md", ""))
	must(w.s.Delete(ctx, "p1", ".zeus/never-there.md", "Remove nothing"))
	w.h.repo.moved = 2
	must(w.s.push(ctx, "p1"))

	commits := w.h.repo.made()
	if len(commits) != 1 {
		t.Fatalf("%d commits, want one after two moved heads", len(commits))
	}
	c := commits[0]
	if c.branch != stategit.IntegrationBranch {
		t.Errorf("committed to %q", c.branch)
	}
	if want := "Update 5 files of .zeus\n\n- Add a\n- Add b\n- Remove nothing"; c.message != want {
		t.Errorf("message = %q, want %q", c.message, want)
	}
	var paths []string
	for _, ch := range c.changes {
		paths = append(paths, ch.Path)
	}
	slices.Sort(paths)
	if !slices.Equal(paths, []string{".zeus/a.md", ".zeus/b.md", ".zeus/c.md", ".zeus/old.md"}) {
		t.Errorf("committed %v: the removal of a file the branch never had should be left out", paths)
	}
	if got := slices.Sorted(maps.Keys(w.h.repo.files)); !slices.Equal(got, []string{".zeus/a.md", ".zeus/b.md", ".zeus/c.md"}) {
		t.Errorf("the branch now has %v", got)
	}
	if len(w.waiting("p1")) != 0 {
		t.Errorf("rows still wait after the commit: %v", w.waiting("p1"))
	}
}

func TestPushWithOneMessageUsesIt(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if err := w.s.Write(ctx, "p1", ".zeus/a.md", []byte("a"), "Add a"); err != nil {
		t.Fatal(err)
	}
	if err := w.s.push(ctx, "p1"); err != nil {
		t.Fatal(err)
	}
	if got := w.h.repo.made()[0].message; got != "Add a" {
		t.Fatalf("message = %q", got)
	}
}

func TestPushThatFailsKeepsWhatWaits(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if err := w.s.Write(ctx, "p1", ".zeus/a.md", []byte("a"), "Add a"); err != nil {
		t.Fatal(err)
	}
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
	if err := w.s.push(ctx, "p1"); err != nil {
		t.Fatalf("push once the host is back: %v", err)
	}
	if len(w.waiting("p1")) != 0 {
		t.Error("the write still waits after its commit")
	}
}

func TestPushOfOnlyAVoidRemovalCommitsNothingAndClearsIt(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	if err := w.s.Delete(ctx, "p1", ".zeus/never-there.md", ""); err != nil {
		t.Fatal(err)
	}
	if err := w.s.push(ctx, "p1"); err != nil {
		t.Fatal(err)
	}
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
	if err := w.s.Write(ctx, "p1", ".zeus/a.md", []byte("a"), "Add a"); err != nil {
		t.Fatal(err)
	}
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

func TestInstructionsFollowTheFile(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p1, err := w.q.GetProject(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	// No file yet: the records' copy is written out and returned.
	if got := w.s.Instructions(ctx, p1); got != "from the records" {
		t.Fatalf("Instructions = %q", got)
	}
	if row := w.waiting("p1")[InstructionsFile]; string(row.Body) != "from the records" {
		t.Fatalf("the records' copy was not written out: %+v", w.waiting("p1"))
	}
	if err := w.s.push(ctx, "p1"); err != nil {
		t.Fatal(err)
	}
	// The file changed on the branch: the records follow it.
	w.h.repo.files[InstructionsFile] = []byte("from the file")
	if got := w.s.Instructions(ctx, p1); got != "from the file" {
		t.Fatalf("Instructions = %q, want the file's", got)
	}
	if p, _ := w.q.GetProject(ctx, "p1"); p.Instructions != "from the file" {
		t.Errorf("the records keep %q", p.Instructions)
	}
	w.h.repoErr = errors.New("git host is away")
	if got := w.s.Instructions(ctx, p1); got != "from the records" {
		t.Errorf("with the git host away, Instructions = %q, want the copy it was given", got)
	}
}

func TestListShowsTheHeadAndWhatWaits(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.h.repo.files[".zeus/memory/a.md"] = []byte("a")
	w.h.repo.files[".zeus/threads/t.md"] = []byte("t")
	if err := w.s.Write(ctx, "p1", ".zeus/memory/b.md", []byte("b"), ""); err != nil {
		t.Fatal(err)
	}
	l, err := w.s.List(ctx, "p1", ".zeus/memory/")
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Files) != 1 || l.Files[".zeus/memory/a.md"] != BlobSHA([]byte("a")) {
		t.Errorf("Files = %v", l.Files)
	}
	if !l.Waiting[".zeus/memory/b.md"] || len(l.Waiting) != 1 {
		t.Errorf("Waiting = %v", l.Waiting)
	}
	if _, err := w.s.List(ctx, "p2", ".zeus/"); !errors.Is(err, ErrNoRepository) {
		t.Errorf("List in a project with no repository: %v", err)
	}
	if _, err := w.s.List(ctx, "nope", ".zeus/"); err == nil {
		t.Error("List of an unknown project succeeded")
	}
}

func TestProposeOpensAPullRequestIntoTheIntegrationBranch(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	n, err := w.s.Propose(ctx, "p1", Proposal{Branch: "memory/x", Path: ".zeus/memory/x.md", Message: "Remember x", Title: "Remember x", Body: "  why \n", File: []byte("x")})
	if err != nil || n != 42 {
		t.Fatalf("Propose = %d, %v", n, err)
	}
	r := w.h.repo
	if !slices.Equal(r.branches, []string{"memory/x<-" + stategit.IntegrationBranch}) {
		t.Errorf("branches made: %v", r.branches)
	}
	if c := r.made(); len(c) != 1 || c[0].branch != "memory/x" || c[0].message != "Remember x" || string(c[0].changes[0].Body) != "x" {
		t.Errorf("commits: %+v", c)
	}
	if want := (seam.NewPull{Head: "memory/x", Base: stategit.IntegrationBranch, Title: "Remember x", Body: "why"}); r.opened[0] != want {
		t.Errorf("opened %+v, want %+v", r.opened[0], want)
	}
	if len(w.waiting("p1")) != 0 {
		t.Error("a proposal left a write waiting on the integration branch")
	}
	_, err = w.s.Propose(ctx, "nope", Proposal{Path: ".zeus/a.md"})
	wantCode(t, err, "not_found")
	if _, err := w.s.Propose(ctx, "p2", Proposal{Path: ".zeus/a.md"}); !errors.Is(err, ErrNoRepository) {
		t.Errorf("Propose in a project with no repository: %v", err)
	}
	if err := w.s.Close(ctx, "p1", 42); err != nil || !slices.Equal(r.closed, []int{42}) {
		t.Errorf("Close: %v, closed %v", err, r.closed)
	}
	if err := w.s.Close(ctx, "p2", 7); err != nil || len(r.closed) != 1 {
		t.Errorf("Close in a project with no repository: %v, closed %v", err, r.closed)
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
