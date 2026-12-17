package files

import (
	"context"
	"testing"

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

func TestSearchRefusesAnEmptyQuery(t *testing.T) {
	t.Parallel()
	s, _ := bare()
	for _, q := range []string{"", "   ", "\n\t"} {
		_, err := s.Search(context.Background(), &pb.FilesSearch{Project: "p1", Query: q})
		wantCode(t, err, "bad_request")
	}
}
