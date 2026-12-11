package threads

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"

	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerRetention = `{"rules":[
 {"match":["start:"],"steps":[
   {"text":"Checking the logs now, one moment while I look through them."},
   {"tool":"Bash","input":{"command":"for i in 1 2 3; do echo line $i; sleep 0.6; done","description":"Read logs"}},
   {"text":"All three lines are there."}]}
]}`

// After the retention window, a thread keeps what each item folds to (messages, tool summaries with output, thread
// state) in at most two events, its first and its last, and drops the raw deltas and terminal chunks between; newer
// threads keep everything.
func TestRetentionKeepsFinalRecords(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Logs")
	coord := b.StartCoordinator(kit.CoordStart)
	sc := coord.RecordsSchema()
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerRetention})

	old := kit.StartThread(t, app, pr.Id, "start: old")
	kit.WaitFinished(t, app, old.Id, 1)
	fresh := kit.StartThread(t, app, pr.Id, "start: fresh")
	kit.WaitFinished(t, app, fresh.Id, 1)

	perID := func(app *stack.App, stream string) (map[string]int, map[string]*pb.StreamEvent) {
		n, last := map[string]int{}, map[string]*pb.StreamEvent{}
		for _, ev := range app.Events(stream) {
			n[ev.Id]++
			last[ev.Id] = ev
		}
		return n, last
	}
	before, lastBefore := perID(app, "thread:"+old.Id)
	superseded := 0
	for _, c := range before {
		superseded += c - 1
	}
	if superseded == 0 {
		t.Fatal("the thread streamed no superseded events; the test proves nothing")
	}
	stored := func(stream string) string {
		return b.Strings(`SELECT count(*)::text FROM `+sc+`.events WHERE stream = $1`, stream)[0]
	}
	freshBefore := stored("thread:" + fresh.Id)
	var lastSeq uint64
	for _, ev := range app.Events("thread:" + old.Id) {
		lastSeq = max(lastSeq, ev.Seq)
	}

	oldLog := storedEvents(t, b, "thread:"+old.Id)
	want := kit.Fold(oldLog).Print()

	// A month passes for the old thread while the computer that holds the project is down; its project side
	// compacts when it starts.
	coord.Proc.Stop()
	b.SQL(`UPDATE `+sc+`.events SET ts = now() - interval '31 days' WHERE stream = $1`, "thread:"+old.Id)
	coord.Run()
	stack.Eventually(t, 20*time.Second, "compaction ran", func() bool { return strings.Contains(coord.Proc.Output(), "compacted events") })
	app2 := br.Open()
	app2.Subscribe("thread:" + old.Id)
	stack.Eventually(t, 10*time.Second, "old thread replayed", func() bool {
		_, last := perID(app2, "thread:"+old.Id)
		return len(last) == len(before)
	})
	// Only rows from before the restart: a run the daemon ends on reconnect adds a fresh record.
	after := map[string]int{}
	for _, ev := range app2.Events("thread:" + old.Id) {
		if ev.Seq <= lastSeq {
			after[ev.Id]++
		}
	}
	// The log shrank, and it still folds to exactly what it did: nothing a screen shows was lost.
	// The final records are read from the log, not the replay: a replay leaves out a record that the fresh one
	// after the restart replaced.
	var kept []*pb.StreamEvent
	lastAfter := map[string]*pb.StreamEvent{}
	for _, ev := range storedEvents(t, b, "thread:"+old.Id) {
		if ev.Seq <= lastSeq {
			kept = append(kept, ev)
			lastAfter[ev.Id] = ev
		}
	}
	if len(kept) >= len(oldLog) {
		t.Fatalf("compaction removed nothing: %d events stored, was %d", len(kept), len(oldLog))
	}
	if got := kit.Fold(kept).Print(); got != want {
		t.Fatalf("the compacted thread folds to something else\nbefore: %v\nafter: %v", oldLog, kept)
	}
	for id, c := range after {
		if c > 2 {
			t.Fatalf("%s is still replayed as %d events", id, c)
		}
	}
	for id, ev := range lastBefore {
		got := lastAfter[id]
		if got == nil || got.Seq != ev.Seq {
			t.Fatalf("final record %s lost or changed: %v", id, got)
		}
	}
	if tc := kit.ToolBy(app2, old.Id, "Bash"); tc == nil || tc.Status != "completed" || tc.Output != "line 1\nline 2\nline 3\n" {
		t.Fatalf("tool summary after compaction: %+v", tc)
	}
	if txt := app2.Text("thread:" + old.Id); txt[len(txt)-1] != "All three lines are there." {
		t.Fatalf("messages after compaction %q", txt)
	}
	// The fresh thread is inside the window: every stored event is still there (the daemon may have added one
	// since the restart, so count up to where the thread was).
	if n := b.Strings(`SELECT count(*)::text FROM `+sc+`.events WHERE stream = $1 AND seq <= $2::bigint`, "thread:"+fresh.Id, freshBefore)[0]; n != freshBefore {
		t.Fatalf("fresh thread changed: %s events stored, was %s", n, freshBefore)
	}
}
