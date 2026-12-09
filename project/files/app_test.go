package files

import (
	"context"
	"testing"
	"time"

	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestMimeByExtension(t *testing.T) {
	t.Parallel()
	cases := []struct{ path, want string }{
		{"notes/plan.md", "text/markdown"},
		{"PLAN.MD", "text/markdown"},
		{"a.markdown", "text/markdown"},
		{"Makefile", "application/octet-stream"},
		{"dir.d/noext", "application/octet-stream"},
		{"shot.png", "image/png"},
		{"photo.JPG", "image/jpeg"},
		{"page.html", "text/html"},
		{"data.json", "application/json"},
		{"x.no-such-extension-here", "application/octet-stream"},
		{"", "application/octet-stream"},
	}
	for _, c := range cases {
		if got := Mime(c.path); got != c.want {
			t.Errorf("Mime(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

func TestRefPathsJoinsInOrder(t *testing.T) {
	t.Parallel()
	if got := RefPaths(nil); got != "" {
		t.Errorf("RefPaths(nil) = %q, want empty", got)
	}
	got := RefPaths([]*pb.FileRef{{Path: "b.txt"}, {Path: "a/c.md"}})
	if got != "b.txt, a/c.md" {
		t.Errorf("RefPaths = %q", got)
	}
}

func TestFilesStreamIsPerProject(t *testing.T) {
	t.Parallel()
	if got := filesStream("p1"); got != "files:p1" {
		t.Errorf("filesStream = %q", got)
	}
}

func TestFileEntryDescribesAStoredFile(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	at := time.UnixMilli(1_700_000_000_123)
	f := store.ProjectFile{
		ProjectID: "p1", Path: "notes/Plan.md", Size: 42, Version: 3, Actor: "thread", ThreadID: "th1",
		UpdatedAt: pgval.Tsz(at), ConflictOf: "notes/Other.md",
	}
	e := s.fileEntry(context.Background(), f, nil)
	if e.Path != "notes/Plan.md" || e.Name != "Plan.md" || e.Kind != "file" || e.Size != 42 || e.Version != 3 {
		t.Errorf("entry = %v", e)
	}
	if e.Mime != "text/markdown" || e.ModifiedMs != at.UnixMilli() || e.ConflictOf != "notes/Other.md" {
		t.Errorf("entry = %v", e)
	}
	if e.By.GetKind() != "thread" || e.By.GetThreadId() != "th1" || e.By.GetThreadTitle() != "" {
		t.Errorf("by = %v", e.By)
	}
	if e.DeletedMs != 0 {
		t.Errorf("a live file has DeletedMs %d", e.DeletedMs)
	}
}

func TestFileEntryInTrashSaysWhenItWasDeleted(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	at := time.UnixMilli(1_700_000_000_000)
	e := s.fileEntry(context.Background(), store.ProjectFile{Path: ".trash/a.txt", UpdatedAt: pgval.Tsz(at)}, nil)
	if e.DeletedMs != at.UnixMilli() {
		t.Errorf("DeletedMs = %d, want %d", e.DeletedMs, at.UnixMilli())
	}
	if e.Name != "a.txt" {
		t.Errorf("Name = %q", e.Name)
	}
}

func TestMoveRefusesBeforeTouchingTheStore(t *testing.T) {
	t.Parallel()
	s, h := bare()
	cases := []struct{ name, from, to string }{
		{"bad from", "../a", "b"},
		{"bad to", "a", "/b"},
		{"rendered from", "README.md", "b.md"},
		{"rendered to", "a.md", "memory/a.md"},
		{"into trash", "a.md", ".trash/a.md"},
		{"out of trash", ".trash/a.md", "a.md"},
		{"onto itself", "a.md", "./a.md"},
		{"into itself", "dir", "dir/sub"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, err := s.Move(context.Background(), &pb.FileMove{Project: "p1", From: c.from, To: c.to})
			wantCode(t, err, "bad_request")
			if e != nil {
				t.Errorf("a refused move answered %v", e)
			}
		})
	}
	if got := h.changes(); len(got) != 0 {
		t.Errorf("refused moves told the apps: %v", got)
	}
}

func TestDeleteRefusesBadAndRenderedPaths(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	for _, p := range []string{"", "../a", "README.md", "memory/rules.md"} {
		wantCode(t, s.Delete(context.Background(), &pb.FileDelete{Project: "p1", Path: p}), "bad_request")
	}
}

func TestRefOfARenderedFileNeedsNoStore(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	ref, err := s.Ref(context.Background(), "p1", "./memory/rules.md")
	if err != nil {
		t.Fatal(err)
	}
	if ref.Path != "memory/rules.md" || ref.Mime != "text/markdown" || ref.Size != 0 {
		t.Errorf("ref = %v", ref)
	}
}

func TestRefRefusesBadPaths(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	for _, p := range []string{"", "../x", "/abs"} {
		_, err := s.Ref(context.Background(), "p1", p)
		wantCode(t, err, "bad_request")
	}
	_, err := s.Refs(context.Background(), "p1", []*pb.ChatAttachment{{Ref: &pb.ChatAttachment_Path{Path: "../x"}}})
	wantCode(t, err, "bad_request")
}

func TestRefsOfNothingIsNothing(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	refs, err := s.Refs(context.Background(), "p1", nil)
	if err != nil || refs != nil {
		t.Errorf("Refs(nil) = %v, %v", refs, err)
	}
}

func TestSearchRefusesAnEmptyQuery(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	for _, q := range []string{"", "   ", "\n\t"} {
		_, err := s.Search(context.Background(), &pb.FilesSearch{Project: "p1", Query: q})
		wantCode(t, err, "bad_request")
	}
}
