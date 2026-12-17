package projects

import (
	"slices"
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Two changes of one project at once (a turn's end and a new standby) each read the row and then sent it, and the
// one that read first could send last: the broker and the apps kept the older row, and a standby never got its copy.
// Property: however many changes come at once and however long each takes, a project's rows leave in the order read.
func TestAProjectsRowsLeaveInTheOrderTheyWereRead(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		p := &rowPacer{}
		var mu sync.Mutex
		read, sent := map[string]int{}, map[string][]int{}
		var wg sync.WaitGroup
		for range rapid.IntRange(2, 6).Draw(rt, "changes") {
			project := rapid.SampledFrom([]string{"p1", "p2"}).Draw(rt, "project")
			takes := time.Duration(rapid.IntRange(0, 2).Draw(rt, "takes")) * time.Millisecond
			wg.Go(func() {
				p.inTurn(project, func() {
					mu.Lock()
					read[project]++
					row := read[project]
					mu.Unlock()
					time.Sleep(takes)
					mu.Lock()
					sent[project] = append(sent[project], row)
					mu.Unlock()
				})
			})
		}
		wg.Wait()
		for project, rows := range sent {
			if !slices.IsSorted(rows) {
				rt.Fatalf("%s's rows left in the order %v", project, rows)
			}
		}
	})
}
