package github

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"reflect"
	"testing"

	"example.com/app/shared/seam"
)

const fileRoute = "GET /repos/acme/api/contents/docs/a%20b.md?ref=feat%2Fx"

func TestReadFileDecodesWhatGitHubWraps(t *testing.T) {
	t.Parallel()
	want := []byte("hello\nworld, with enough text to be wrapped over more than one line of base64 output\n")
	enc := base64.StdEncoding.EncodeToString(want)
	wrapped := enc[:20] + `\n` + enc[20:60] + `\n` + enc[60:] + `\n`
	h := newHub(t).on(fileRoute, 200, `{"type":"file","encoding":"base64","content":"`+wrapped+`"}`)
	body, found, err := h.repo().ReadFile(context.Background(), "feat/x", "docs/a b.md")
	if err != nil || !found || !bytes.Equal(body, want) {
		t.Fatalf("ReadFile = %q, %v, %v", body, found, err)
	}
}

func TestReadFileOfAnEmptyFileIsFound(t *testing.T) {
	t.Parallel()
	h := newHub(t).on(fileRoute, 200, `{"type":"file","encoding":"base64","content":""}`)
	body, found, err := h.repo().ReadFile(context.Background(), "feat/x", "docs/a b.md")
	if err != nil || !found || len(body) != 0 {
		t.Fatalf("ReadFile = %q, %v, %v", body, found, err)
	}
}

func TestReadFileThatIsNotThereIsNotFoundAndNoError(t *testing.T) {
	t.Parallel()
	body, found, err := newHub(t).repo().ReadFile(context.Background(), "feat/x", "docs/a b.md")
	if body != nil || found || err != nil {
		t.Fatalf("ReadFile = %q, %v, %v", body, found, err)
	}
}

func TestReadFileRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, body string
		status     int
	}{
		{"a folder", `[{"type":"file","name":"x"}]`, 200},
		{"a symlink", `{"type":"symlink","encoding":"base64","content":""}`, 200},
		{"a file too big to come whole", `{"type":"file","encoding":"none","content":""}`, 200},
		{"content that is not base64", `{"type":"file","encoding":"base64","content":"!!!not base64!!!"}`, 200},
		{"truncated base64", `{"type":"file","encoding":"base64","content":"aGVsbG8"}`, 200},
		{"a refusal", `{"message":"rate limited"}`, 403},
		{"truncated json", `{"type":"file","enc`, 200},
	}
	for _, c := range cases {
		h := newHub(t).on(fileRoute, c.status, c.body)
		_, found, err := h.repo().ReadFile(context.Background(), "feat/x", "docs/a b.md")
		if found || err == nil {
			t.Errorf("%s: found=%v err=%v, want an error", c.name, found, err)
		}
	}
}

const (
	headRef     = "GET /repos/acme/api/git/ref/heads/feat/x"
	headCommit  = "GET /repos/acme/api/git/commits/c0"
	makeTree    = "POST /repos/acme/api/git/trees"
	makeCommit  = "POST /repos/acme/api/git/commits"
	moveRef     = "PATCH /repos/acme/api/git/refs/heads/feat/x"
	headRefBody = `{"object":{"sha":"c0"}}`
)

func commitHub(t *testing.T) *fakeHub {
	return newHub(t).
		on(headRef, 200, headRefBody).
		on(headCommit, 200, `{"tree":{"sha":"t0"}}`).
		on(makeTree, 201, `{"sha":"t1"}`).
		on(makeCommit, 201, `{"sha":"c1"}`)
}

func TestCommitPutsOneCommitOnTheHeadWithoutForcing(t *testing.T) {
	t.Parallel()
	h := commitHub(t).on(moveRef, 200, `{}`)
	sha, err := h.repo().Commit(context.Background(), "feat/x", "Update docs", []seam.FileChange{
		{Path: "docs/a.md", Body: []byte("new text")},
		{Path: "docs/old.md", Delete: true},
	})
	if err != nil || sha != "c1" {
		t.Fatalf("Commit = %q, %v", sha, err)
	}
	tree := h.last(makeTree).Body
	wantTree := []any{
		map[string]any{"path": "docs/a.md", "mode": "100644", "type": "blob", "content": "new text"},
		map[string]any{"path": "docs/old.md", "mode": "100644", "type": "blob", "sha": nil},
	}
	if tree["base_tree"] != "t0" || !reflect.DeepEqual(tree["tree"], wantTree) {
		t.Fatalf("the tree sent is %v", tree)
	}
	commit := h.last(makeCommit).Body
	if commit["message"] != "Update docs" || commit["tree"] != "t1" || !reflect.DeepEqual(commit["parents"], []any{"c0"}) {
		t.Fatalf("the commit sent is %v", commit)
	}
	move := h.last(moveRef).Body
	if move["sha"] != "c1" || move["force"] != false {
		t.Fatalf("the ref was moved with %v", move)
	}
}

func TestCommitOnABranchThatMovedIsErrMoved(t *testing.T) {
	t.Parallel()
	h := commitHub(t).on(moveRef, 422, `{"message":"Update is not a fast forward"}`)
	sha, err := h.repo().Commit(context.Background(), "feat/x", "m", nil)
	if !errors.Is(err, seam.ErrMoved) || sha != "" {
		t.Fatalf("Commit = %q, %v; want ErrMoved", sha, err)
	}
}

func TestCommitStopsAtTheFirstStepGitHubRefuses(t *testing.T) {
	t.Parallel()
	steps := []string{headRef, headCommit, makeTree, makeCommit}
	for i, refused := range steps {
		h := newHub(t)
		for _, s := range steps[:i] {
			h.on(s, 200, `{"sha":"x","object":{"sha":"c0"},"tree":{"sha":"t0"}}`)
		}
		h.on(refused, 500, `{"message":"boom"}`)
		sha, err := h.repo().Commit(context.Background(), "feat/x", "m", nil)
		if err == nil || sha != "" {
			t.Errorf("refused at %s: Commit = %q, %v", refused, sha, err)
		}
		if n := len(h.seen()); n != i+1 {
			t.Errorf("refused at %s: %d requests, want %d: %v", refused, n, i+1, h.seen())
		}
	}
}

func TestCommitWhoseRefMoveIsRefusedOtherwisePassesTheRefusalOn(t *testing.T) {
	t.Parallel()
	h := commitHub(t).on(moveRef, 403, `{"message":"protected branch"}`)
	_, err := h.repo().Commit(context.Background(), "feat/x", "m", nil)
	if errors.Is(err, seam.ErrMoved) {
		t.Fatal("a protected branch read as a moved one")
	}
	mustContain(t, err, "protected branch (403)")
}

const treeRoute = "GET /repos/acme/api/git/trees/c0?recursive=1"

func TestListFilesListsOnlyThePrefixsFolder(t *testing.T) {
	t.Parallel()
	h := newHub(t).on(headRef, 200, headRefBody).
		on("GET /repos/acme/api/git/trees/c0", 200, `{"tree":[
			{"path":"docs","type":"tree","sha":"d"},{"path":"docs2","type":"tree","sha":"d2"},{"path":"src","type":"tree","sha":"s"}]}`).
		on("GET /repos/acme/api/git/trees/d?recursive=1", 200, `{"tree":[
			{"path":"a.md","type":"blob","sha":"1"},
			{"path":"sub","type":"tree","sha":"x"},
			{"path":"sub/b.md","type":"blob","sha":"2"},
			{"path":"mod","type":"commit","sha":"5"}]}`).
		on(treeRoute, 200, `{"tree":[{"path":"a","type":"blob","sha":"1"},{"path":"b/c","type":"blob","sha":"2"}]}`)
	got, err := h.repo().ListFiles(context.Background(), "feat/x", "docs/")
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]string{"docs/a.md": "1", "docs/sub/b.md": "2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if h.count(treeRoute) != 0 {
		t.Fatal("the whole repository was listed for one folder")
	}
	one, err := h.repo().ListFiles(context.Background(), "feat/x", "docs/a")
	if want := map[string]string{"docs/a.md": "1"}; err != nil || !reflect.DeepEqual(one, want) {
		t.Fatalf("a file's prefix: %v, %v", one, err)
	}
	none, err := h.repo().ListFiles(context.Background(), "feat/x", "nothere/")
	if err != nil || len(none) != 0 {
		t.Fatalf("a folder that is not there: %v, %v", none, err)
	}
	all, err := h.repo().ListFiles(context.Background(), "feat/x", "")
	if err != nil || len(all) != 2 {
		t.Fatalf("with no prefix: %v, %v", all, err)
	}
}

func TestListFilesRefusals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	if got, err := newHub(t).repo().ListFiles(ctx, "feat/x", ""); err == nil || got != nil {
		t.Fatalf("a missing branch gave %v, %v", got, err)
	}
	h := newHub(t).on(headRef, 200, headRefBody)
	if got, err := h.repo().ListFiles(ctx, "feat/x", ""); err == nil || got != nil {
		t.Fatalf("a missing tree gave %v, %v", got, err)
	}
	h = newHub(t).on(headRef, 200, headRefBody).on(treeRoute, 200, `{"tree":[{"path":"a","type":"blob","sha":"1"}],"truncated":true}`)
	got, err := h.repo().ListFiles(ctx, "feat/x", "")
	if got != nil {
		t.Fatalf("a truncated tree was listed as whole: %v", got)
	}
	mustContain(t, err, "too big")
}

// zeusHub has a head whose tree holds .zeus/a.md at blob "a1" and README.md at "r1".
func zeusHub(t *testing.T) *fakeHub {
	return commitHub(t).on(moveRef, 200, `{}`).
		on("GET /repos/acme/api/git/trees/t0", 200, `{"tree":[{"path":".zeus","type":"tree","sha":"z"},{"path":"README.md","type":"blob","sha":"r1"}]}`).
		on("GET /repos/acme/api/git/trees/z?recursive=1", 200, `{"tree":[{"path":"a.md","type":"blob","sha":"a1"}]}`).
		on("GET /repos/acme/api/git/trees/t0?recursive=1", 200, `{"tree":[{"path":"README.md","type":"blob","sha":"r1"},{"path":".zeus/a.md","type":"blob","sha":"a1"}]}`)
}

func TestCommitChecksEachChangesBase(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ok := [][]seam.FileChange{
		{{Path: ".zeus/a.md", Body: []byte("x"), Base: "a1"}},
		{{Path: ".zeus/new.md", Body: []byte("x"), Base: seam.NoFile}, {Path: ".zeus/a.md", Delete: true, Base: "a1"}},
		{{Path: "README.md", Body: []byte("x"), Base: "r1"}},
		{{Path: ".zeus/a.md", Body: []byte("x")}},
	}
	for _, changes := range ok {
		if sha, err := zeusHub(t).repo().Commit(ctx, "feat/x", "m", changes); err != nil || sha != "c1" {
			t.Errorf("%+v: Commit = %q, %v", changes, sha, err)
		}
	}
	stale := [][]seam.FileChange{
		{{Path: ".zeus/a.md", Body: []byte("x"), Base: "a0"}},
		{{Path: ".zeus/a.md", Body: []byte("x"), Base: seam.NoFile}},
		{{Path: ".zeus/gone.md", Delete: true, Base: "g1"}},
		{{Path: ".zeus/new.md", Body: []byte("x"), Base: seam.NoFile}, {Path: "README.md", Body: []byte("x"), Base: "r0"}},
	}
	for _, changes := range stale {
		h := zeusHub(t)
		sha, err := h.repo().Commit(ctx, "feat/x", "m", changes)
		if !errors.Is(err, seam.ErrStale) || sha != "" {
			t.Errorf("%+v: Commit = %q, %v; want ErrStale", changes, sha, err)
		}
		if h.count(makeTree) != 0 || h.count(moveRef) != 0 {
			t.Errorf("%+v: a stale change was written", changes)
		}
	}
	h := zeusHub(t)
	if _, err := h.repo().Commit(ctx, "feat/x", "m", []seam.FileChange{{Path: ".zeus/a.md", Body: []byte("x")}}); err != nil || h.count("GET /repos/acme/api/git/trees/t0") != 0 {
		t.Fatalf("a change with no base read the tree: %v %v", err, h.seen())
	}
}

func TestBlobDecodesWhatGitHubWraps(t *testing.T) {
	t.Parallel()
	want := []byte("\x00\xffbinary, and long enough to wrap over more than one line of base64 output here\n")
	enc := base64.StdEncoding.EncodeToString(want)
	h := newHub(t).on("GET /repos/acme/api/git/blobs/b1", 200, `{"encoding":"base64","content":"`+enc[:30]+`\n`+enc[30:]+`"}`).
		on("GET /repos/acme/api/git/blobs/b2", 200, `{"encoding":"utf-8","content":"x"}`)
	got, err := h.repo().Blob(context.Background(), "b1")
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("Blob = %q, %v", got, err)
	}
	if _, err := h.repo().Blob(context.Background(), "b2"); err == nil {
		t.Fatal("a blob not in base64 was read")
	}
	if _, err := h.repo().Blob(context.Background(), "missing"); err == nil {
		t.Fatal("a missing blob was read")
	}
}

func TestBranchFrom(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("makes the branch at the head of from", func(t *testing.T) {
		h := newHub(t).on(mainRef, 200, `{"object":{"sha":"abc"}}`).on(makeRefs, 201, `{}`)
		if err := h.repo().BranchFrom(ctx, "notes/new", "main"); err != nil {
			t.Fatal(err)
		}
		if b := h.last(makeRefs).Body; b["ref"] != "refs/heads/notes/new" || b["sha"] != "abc" {
			t.Fatalf("sent %v", b)
		}
	})
	t.Run("already there is no error", func(t *testing.T) {
		h := newHub(t).on(mainRef, 200, `{"object":{"sha":"abc"}}`).on(makeRefs, 422, `{"message":"Reference already exists"}`)
		if err := h.repo().BranchFrom(ctx, "notes/new", "main"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("from a branch that is not there", func(t *testing.T) {
		h := newHub(t)
		if err := h.repo().BranchFrom(ctx, "notes/new", "main"); err == nil {
			t.Fatal("no error")
		}
		if h.count(makeRefs) != 0 {
			t.Fatal("a branch was made from nothing")
		}
	})
	t.Run("making it is refused", func(t *testing.T) {
		h := newHub(t).on(mainRef, 200, `{"object":{"sha":"abc"}}`).on(makeRefs, 403, `{"message":"no"}`)
		if err := h.repo().BranchFrom(ctx, "notes/new", "main"); err == nil {
			t.Fatal("no error")
		}
	})
}

func TestCloseClosesWithoutMerging(t *testing.T) {
	t.Parallel()
	h := newHub(t).on("PATCH /repos/acme/api/pulls/8", 200, `{}`)
	if err := h.repo().Close(context.Background(), 8); err != nil {
		t.Fatal(err)
	}
	if b := h.last("PATCH /repos/acme/api/pulls/8").Body; len(b) != 1 || b["state"] != "closed" {
		t.Fatalf("sent %v", b)
	}
	if err := h.repo().Close(context.Background(), 9); err == nil {
		t.Fatal("closing a missing pull request gave no error")
	}
}
