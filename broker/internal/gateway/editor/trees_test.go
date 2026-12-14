package editor

import (
	"errors"
	"slices"
	"testing"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
)

var project = []*pb.EditorTree{
	{Thread: "th_a", Title: "Fix login", Machine: "m1", MachineName: "dev-box"},
	{Thread: "th_b", Title: "Docs", Machine: "m1", MachineName: "dev-box"},
	{Thread: "th_c", Title: "Ops", Machine: "m2", MachineName: "server"},
	{Thread: "th_d", Title: "Never ran"},
}

func threadsOf(ts []*pb.EditorTree) []string {
	out := []string{}
	for _, t := range ts {
		out = append(out, t.Thread)
	}
	return out
}

func TestPickOpensTheAskedTreesOnTheirComputer(t *testing.T) {
	got, err := Pick(project, "m1", &pb.EditorOpen{Machine: "m1", Project: "p1", Threads: []string{"th_b", "th_a", "th_b"}})
	if err != nil || !slices.Equal(threadsOf(got), []string{"th_b", "th_a"}) {
		t.Fatalf("got %v, %v; want th_b and th_a once each", threadsOf(got), err)
	}
}

func TestPickTakesTheOneThreadOfAnOlderApp(t *testing.T) {
	got, err := Pick(project, "m2", &pb.EditorOpen{Machine: "m2", Project: "p1", Thread: "th_c"})
	if err != nil || !slices.Equal(threadsOf(got), []string{"th_c"}) {
		t.Fatalf("got %v, %v", threadsOf(got), err)
	}
}

func TestPickAsksForNoTreeWhenNoneIsNamed(t *testing.T) {
	got, err := Pick(project, "m1", &pb.EditorOpen{Machine: "m1", Project: "p1"})
	if err != nil || got != nil {
		t.Fatalf("got %v, %v; want nothing: the computer's folder, as before", got, err)
	}
}

func TestPickRefusesATreeThatIsNotThere(t *testing.T) {
	for _, threads := range [][]string{{"th_c"}, {"th_a", "th_x"}, {"th_d"}} {
		_, err := Pick(project, "m1", &pb.EditorOpen{Machine: "m1", Project: "p1", Threads: threads})
		var we *wire.Error
		if !errors.As(err, &we) || we.Code != "forbidden" || we.Reason != "tree" {
			t.Errorf("%v: err = %v, want forbidden with reason tree", threads, err)
		}
	}
}
