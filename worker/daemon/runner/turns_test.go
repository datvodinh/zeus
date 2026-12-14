package runner

import (
	"slices"
	"sync"
	"testing"

	pb "example.com/app/shared/gen/protocolv1"
)

func TestBusyFollowsTheTurnAndSaysWhenItChanges(t *testing.T) {
	var mu sync.Mutex
	var told []string
	d := &Runner{cfg: Config{OnTurn: func(th string) {
		mu.Lock()
		told = append(told, th)
		mu.Unlock()
	}}, runs: map[string]*run{}}
	r := &run{d: d, id: "r1", a: &pb.RunAssigned{Run: &pb.Run{Id: "r1"}, Thread: &pb.Thread{Id: "th_a"}}}
	d.runs["r1"] = r
	if d.Busy("th_a") {
		t.Fatal("busy before its turn")
	}
	r.setTurn(true)
	r.setTurn(true)
	if !d.Busy("th_a") || d.Busy("th_b") {
		t.Fatal("th_a should be busy, th_b not")
	}
	r.setTurn(false)
	if d.Busy("th_a") {
		t.Fatal("busy after its turn ended")
	}
	if !slices.Equal(told, []string{"th_a", "th_a"}) {
		t.Fatalf("told %v, want the start and the end once each", told)
	}
}
