package host

import (
	"strings"
	"testing"

	"example.com/app/shared/common/tunnel"
	pb "example.com/app/shared/gen/protocolv1"
)

func TestADeletedProjectsCopyAndAsideGoAndAnotherStays(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	for _, p := range []string{"p1", "p2"} {
		beginCopy(t, s, tunnel.CopyBegin{Project: p, Schema: 7, Mark: "m"})
		if _, err := s.keep(frame(tunnel.KindCopyCommit, p)); err != nil {
			t.Fatal(err)
		}
	}
	s.copies.mu.Lock()
	store, _ := s.copyStore()
	s.copies.mu.Unlock()
	if _, err := store.Put("p1", "p1.aside", strings.NewReader("rows"), 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.serve(t.Context(), &pb.HostFrame{Kind: tunnel.KindProjectDelete, Body: []byte("p1")}); err != nil {
		t.Fatalf("project.delete on a computer whose records are not open: %v", err)
	}
	if m := keptMarks(t, s); len(m) != 1 || m["p2"].Project != "p2" {
		t.Fatalf("copies listed after the delete: %v", m)
	}
	if store.Has("p1") || store.Has("p1.aside") || !store.Has("p2") {
		t.Fatalf("p1 kept %v, aside %v; p2 kept %v", store.Has("p1"), store.Has("p1.aside"), store.Has("p2"))
	}
}

func TestForgetOnAComputerThatKeepsNoCopiesMakesNothing(t *testing.T) {
	t.Parallel()
	s, _ := newService(t)
	if err := s.Forget("p1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.serve(t.Context(), &pb.HostFrame{Kind: tunnel.KindProjectDelete}); code(err) != "bad_request" {
		t.Fatalf("a delete that names no project: %v", err)
	}
}
