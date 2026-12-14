//go:build integration

package files

import (
	"bytes"
	"context"
	"strings"
	"testing"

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
	if vs, _ := w.s.Versions(context.Background(), &pb.FileVersions{Project: "pg", Path: "notes/plan.md"}); len(vs.Versions) != 1 {
		t.Errorf("%d versions kept in the bucket, want only the current one: git keeps the history", len(vs.Versions))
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

func TestDeletingAGitFileKeepsItInRecentlyDeleted(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.put2("notes/old.md", "old notes\n")
	if err := w.s.Delete(ctx, &pb.FileDelete{Project: "pg", Path: "notes/old.md"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := w.git.file("notes/old.md"); ok {
		t.Error("the branch still has the file")
	}
	if b := w.row2(trashDir + "notes/old.md"); b == "" || inGit(b) {
		t.Fatalf("trash row blob = %q, want a bucket blob", b)
	}
	if _, err := w.s.Restore(ctx, &pb.FileRestore{Project: "pg", Path: "notes/old.md"}); err != nil {
		t.Fatal(err)
	}
	if got := w.read2("notes/old.md"); got != "old notes\n" {
		t.Errorf("restored %q", got)
	}
	if got, ok := w.git.file("notes/old.md"); !ok || got != "old notes\n" {
		t.Errorf("the restored file is not back on the branch: %q (%v)", got, ok)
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

func TestSyncFollowsWhatThreadsMergeIntoTheBranch(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	_ = w.git.Write(ctx, "pg", GitFolder+"research/r.md", []byte("merged from a pull request\n"), "")
	_ = w.git.Write(ctx, "pg", GitFolder+"research/waiting.md", []byte("not committed yet\n"), "")
	w.git.waiting[GitFolder+"research/waiting.md"] = true
	w.s.Sync(ctx)
	if b := w.row2("research/r.md"); !inGit(b) {
		t.Fatalf("no git row for the merged file: %q", b)
	}
	if w.row2("research/waiting.md") != "" {
		t.Error("a file still waiting for its commit was indexed from the head")
	}
	if got := w.read2("research/r.md"); got != "merged from a pull request\n" {
		t.Errorf("read back %q", got)
	}
	_ = w.git.Write(ctx, "pg", GitFolder+"research/r.md", []byte("changed in git\n"), "")
	w.s.Sync(ctx)
	if got := w.read2("research/r.md"); got != "changed in git\n" {
		t.Errorf("after a change in git: %q", got)
	}
	_ = w.git.Delete(ctx, "pg", GitFolder+"research/r.md", "")
	w.s.Sync(ctx)
	if w.row2("research/r.md") != "" {
		t.Error("a file removed in git is still listed")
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
