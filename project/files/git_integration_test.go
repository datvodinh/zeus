//go:build integration

package files

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"example.com/app/shared/db/gen/store"
	pb "example.com/app/shared/gen/protocolv1"
)

func (w *world) put2(path, body string) {
	w.t.Helper()
	if _, _, err := w.s.putFile(context.Background(), "pg", path, -1, strings.NewReader(body), "thread", "t1", "T"); err != nil {
		w.t.Fatalf("put %s: %v", path, err)
	}
}

func (w *world) row2(path string) string {
	w.t.Helper()
	fs, _ := w.q.ListFiles(context.Background(), "pg")
	for _, f := range fs {
		if f.Path == path {
			return f.Blob
		}
	}
	return ""
}

func (w *world) read2(path string) string {
	w.t.Helper()
	var buf bytes.Buffer
	if err := w.s.readFile(context.Background(), "pg", nil, path, &buf); err != nil {
		w.t.Fatalf("read %s: %v", path, err)
	}
	return buf.String()
}

func TestTextOfAProjectWithARepositoryIsKeptInGit(t *testing.T) {
	w := newWorld(t)
	w.put2("notes/plan.md", "# The plan\n")
	if b := w.row2("notes/plan.md"); !inGit(b) {
		t.Fatalf("blob = %q, want git", b)
	}
	if got, ok := w.git.file("notes/plan.md"); !ok || got != "# The plan\n" {
		t.Fatalf("branch has %q (%v)", got, ok)
	}
	if n := w.blobCount(); n != 0 {
		t.Errorf("%d blobs in the bucket, want none", n)
	}
	if got := w.read2("notes/plan.md"); got != "# The plan\n" {
		t.Errorf("read back %q", got)
	}
	w.put2("notes/plan.md", "# The plan, v2\n")
	if got, _ := w.git.file("notes/plan.md"); got != "# The plan, v2\n" {
		t.Errorf("branch has %q after the update", got)
	}
	if _, err := w.s.Versions(context.Background(), &pb.FileVersions{Project: "pg", Path: "notes/plan.md"}); err == nil {
		t.Error("versions of a file in git: git keeps the history")
	}
}

func TestBinaryBigAndSecretFilesStayInTheBucket(t *testing.T) {
	w := newWorld(t)
	cases := map[string]string{
		"pic.png":     "\x89PNG\r\n\x1a\n\x00\x00",
		"big.md":      strings.Repeat("a", gitMax),
		"secrets.md":  "the key is AKIAIOSFODNN7EXAMPLE\n",
		"latin1.txt":  "caf\xe9",
		"nul-text.md": "a\x00b",
	}
	for p, body := range cases {
		w.put2(p, body)
		if b := w.row2(p); inGit(b) {
			t.Errorf("%s went to git", p)
		}
		if _, ok := w.git.file(p); ok {
			t.Errorf("%s is on the branch", p)
		}
	}
	w.put("notes/plan.md", "a project with no repository keeps the bucket")
	if b := w.row("notes/plan.md").Blob; inGit(b) {
		t.Errorf("p1's file went to git: %s", b)
	}
}

func TestAFileThatGainsASecretLeavesGit(t *testing.T) {
	w := newWorld(t)
	w.put2("notes/keys.md", "no secret yet\n")
	w.put2("notes/keys.md", "token ghp_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\n")
	if b := w.row2("notes/keys.md"); inGit(b) {
		t.Fatalf("still in git")
	}
	if _, ok := w.git.file("notes/keys.md"); ok {
		t.Error("the branch still has the file")
	}
	if got := w.read2("notes/keys.md"); !strings.Contains(got, "ghp_") {
		t.Errorf("read back %q", got)
	}
}

func TestDeletingAGitFileRemovesItForGood(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.put2("notes/old.md", "old notes\n")
	if err := w.s.Delete(ctx, &pb.FileDelete{Project: "pg", Path: "notes/old.md"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := w.git.file("notes/old.md"); ok {
		t.Error("the branch still has the file")
	}
	if b := w.row2(trashDir + "notes/old.md"); b != "" {
		t.Fatalf("Recently Deleted has %q: git's history is a project's with a repository", b)
	}
	if _, err := w.s.Restore(ctx, &pb.FileRestore{Project: "pg", Path: "notes/old.md"}); err == nil {
		t.Fatal("restore of a project with a repository")
	}
}

func TestMovingAGitFileMovesItOnTheBranch(t *testing.T) {
	w := newWorld(t)
	w.put2("a.md", "moving\n")
	if _, err := w.s.Move(context.Background(), &pb.FileMove{Project: "pg", From: "a.md", To: "docs/a.md"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := w.git.file("a.md"); ok {
		t.Error("the old path is still on the branch")
	}
	if got, ok := w.git.file("docs/a.md"); !ok || got != "moving\n" {
		t.Errorf("new path has %q (%v)", got, ok)
	}
	if got := w.read2("docs/a.md"); got != "moving\n" {
		t.Errorf("read back %q", got)
	}
}

// single-writer: a read is the version the row names, never what the branch has now, so a change on the branch
// nobody kept is read by no one.
func TestReadIsTheVersionTheRowNamesNotTheBranch(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.put2("notes/plan.md", "# The plan\n")
	_ = w.git.Write(ctx, "pg", GitFolder+"notes/plan.md", []byte("changed on the branch, not kept\n"), "")
	w.s.cache = gitCache{}
	if got := w.read2("notes/plan.md"); got != "# The plan\n" {
		t.Fatalf("read %q", got)
	}
	if got := w.read2("notes/plan.md"); got != "# The plan\n" || len(w.git.reads) != 1 {
		t.Errorf("read %q, went to git %d times; the second read is the cache's", got, len(w.git.reads))
	}
	w.s.cache = gitCache{}
	w.git.blobs[strings.TrimPrefix(w.row2("notes/plan.md"), gitBlob)] = []byte("other bytes\n")
	var buf bytes.Buffer
	if err := w.s.readFile(ctx, "pg", nil, "notes/plan.md", &buf); err == nil || !strings.Contains(err.Error(), "other bytes") {
		t.Errorf("bytes git answered under another name were read: %q, %v", buf.String(), err)
	}
}

// single-writer: a change on the branch reaches the files only when a person keeps it.
func TestAKeptChangeIsTakenIntoTheFiles(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	keep := func(p, body string, found bool) {
		t.Helper()
		if err := w.s.Import(ctx, "pg", GitFolder+p, []byte(body), found, "Dat"); err != nil {
			t.Fatalf("keep %s: %v", p, err)
		}
	}
	keep("research/r.md", "kept from a commit\n", true)
	if b := w.row2("research/r.md"); !inGit(b) {
		t.Fatalf("no git row for the kept file: %q", b)
	}
	if got := w.read2("research/r.md"); got != "kept from a commit\n" {
		t.Errorf("read back %q", got)
	}
	keep("research/r.md", "changed and kept\n", true)
	if got := w.read2("research/r.md"); got != "changed and kept\n" {
		t.Errorf("after a kept change: %q", got)
	}
	if f, _ := w.q.GetFile(ctx, store.GetFileParams{ProjectID: "pg", Path: "research/r.md"}); f.Version != 2 || f.Actor != "human" {
		t.Errorf("version %d by %q, want 2 by a person", f.Version, f.Actor)
	}
	keep("research/r.md", "", false)
	if w.row2("research/r.md") != "" {
		t.Error("a kept removal left the file listed")
	}
	keep("../escape.md", "out of the folder\n", true)
	keep(".trash/r.md", "into Recently Deleted\n", true)
	if fs, _ := w.q.ListFiles(ctx, "pg"); len(fs) != 0 {
		t.Errorf("paths that are no project file were taken: %v", fs)
	}
	w.put2("pic.png", "\x89PNG\r\n\x1a\n\x00")
	keep("pic.png", "text over a picture\n", true)
	if b := w.row2("pic.png"); inGit(b) {
		t.Error("a file the bucket keeps was replaced from the branch")
	}
}

func TestSyncMovesTextFilesFromTheBucketIntoGit(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	git := w.s.git
	w.s.git = nil
	w.put2("notes/old.md", "written before\n")
	w.put2("pic.png", "\x89PNG\r\n\x1a\n\x00")
	w.s.git = git
	before, _ := w.q.ListFiles(ctx, "pg")
	w.s.Sync(ctx)
	if b := w.row2("notes/old.md"); !inGit(b) {
		t.Fatalf("not moved: %q", b)
	}
	if b := w.row2("pic.png"); inGit(b) {
		t.Error("a binary moved to git")
	}
	if got, ok := w.git.file("notes/old.md"); !ok || got != "written before\n" {
		t.Errorf("branch has %q (%v)", got, ok)
	}
	after, _ := w.q.ListFiles(ctx, "pg")
	for i := range after {
		if after[i].Version != before[i].Version || after[i].Sha256 != before[i].Sha256 {
			t.Errorf("%s changed version or content: %+v -> %+v", after[i].Path, before[i], after[i])
		}
	}
	if n := w.blobCount(); n != 1 {
		t.Errorf("%d blobs left, want only the picture's", n)
	}
}
