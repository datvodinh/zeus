package editor

import (
	"slices"
	"strings"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestOpenGivesTheComputerTheTreesAndOpensItsWorkspace(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	link := reporting(h, "m1", &pb.EditorReport{Folder: "/tmp/ed-1/trees.code-workspace", Workspace: true})
	trees := []*pb.EditorTree{{Thread: "th_a", Title: "Fix login", Machine: "m1"}, {Thread: "th_b", Title: "Docs", Machine: "m1"}}
	got, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link, Trees: trees}, &pb.EditorOpen{Project: "p1", Threads: []string{"th_a", "th_b"}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	st := link.starts()[0]
	if len(st.Trees) != 2 || st.Trees[0].Title != "Fix login" {
		t.Fatalf("start trees = %v", st.Trees)
	}
	if !got.Workspace || !strings.HasSuffix(got.Url, "/?workspace=%2Ftmp%2Fed-1%2Ftrees.code-workspace") {
		t.Fatalf("session = %v, want the workspace opened", got)
	}
	user, threads, ok := h.Opened("m1", got.Id)
	if !ok || user != "u1" || !slices.Equal(threads, []string{"th_a", "th_b"}) {
		t.Fatalf("Opened = %q %v %v", user, threads, ok)
	}
	if _, _, ok := h.Opened("m2", got.Id); ok {
		t.Fatal("another computer was told of this session")
	}
}

func TestAnOlderComputerOpensAFolderAndTheSessionSaysSo(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	link := reporting(h, "m1", &pb.EditorReport{Folder: "/w/projects/p1"})
	trees := []*pb.EditorTree{{Thread: "th_a", Machine: "m1"}}
	got, err := h.Open(t.Context(), "u1", Target{ID: "m1", Offers: true, Link: link, Trees: trees}, &pb.EditorOpen{Project: "p1", Threads: []string{"th_a"}})
	if err != nil || got.Workspace || !strings.Contains(got.Url, "/?folder=") {
		t.Fatalf("session = %v, %v", got, err)
	}
}

func TestOpenStartsAnotherEditorForOtherTrees(t *testing.T) {
	t.Parallel()
	h := newHub(t, Config{})
	link := reporting(h, "m1", &pb.EditorReport{Folder: "/w", Workspace: true})
	a := Target{ID: "m1", Offers: true, Link: link, Trees: []*pb.EditorTree{{Thread: "th_a"}}}
	b := Target{ID: "m1", Offers: true, Link: link, Trees: []*pb.EditorTree{{Thread: "th_a"}, {Thread: "th_b"}}}
	one, _ := h.Open(t.Context(), "u1", a, &pb.EditorOpen{Project: "p1"})
	two, _ := h.Open(t.Context(), "u1", b, &pb.EditorOpen{Project: "p1"})
	if one == nil || two == nil || one.Id == two.Id {
		t.Fatalf("one %v two %v: want two editors", one, two)
	}
}
