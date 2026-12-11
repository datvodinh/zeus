package threads

import (
	"testing"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const workerReplay = `{"rules":[
 {"match":["start:"],"steps":[
   {"think":"The person wants the logs checked. I will read them first and then say what I found in them.","chunk_ms":120},
   {"text":"Checking the logs now, one moment while I look through all of them for anything odd.","chunk_ms":120},
   {"tool":"Bash","input":{"command":"for i in 1 2 3; do echo line $i; sleep 0.5; done","description":"Read logs"}},
   {"todo":[{"content":"Read the logs","status":"completed"},{"content":"Report","status":"in_progress"}]},
   {"text":"All three lines are there, and nothing in them looks out of place to me.","chunk_ms":120}]}
]}`

// Opening a thread replays it folded: fewer events than the log holds, and they fold to exactly what an app that
// watched every event live holds. The same goes for an app that comes back holding any part of the stream.
func TestReplayFoldsToWhatLiveShowed(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{})
	br, app := b.Owner()
	pr := kit.NewProject(t, app, "Logs")
	b.StartCoordinator(kit.CoordStart)
	b.Pair(app, stack.MachineOpts{Name: "box", Role: "code", Scenario: workerReplay})
	th := kit.StartThread(t, app, pr.Id, "start: logs")
	kit.WaitFinished(t, app, th.Id, 1)
	kit.WaitIdle(t, app, pr.Id, th.Id)

	for _, stream := range []string{"thread:" + th.Id, "chat:" + pr.Id} {
		// Everything the log holds, in order, as a client that never missed an event folds it.
		all := storedEvents(t, b, stream)
		want := kit.Fold(all)
		if len(want.Order) == len(all) {
			t.Fatalf("%s streamed nothing that replaces or appends; the test proves nothing", stream)
		}
		for _, since := range cursors(len(all)) {
			held := kit.Fold(all[:since])
			fresh := br.Open()
			fresh.SubscribeFrom(stream, uint64(since))
			got := fresh.Events(stream)
			fresh.Close()
			kit.SeqsHold(t, b, stream, got)
			held.Apply(got...)
			if held.Seq != want.Seq {
				t.Fatalf("%s from %d: the cursor ends at %d, the head is %d", stream, since, held.Seq, want.Seq)
			}
			if held.Print() != want.Print() {
				t.Fatalf("%s from %d: the replay folds to something else than the log\nreplayed: %v", stream, since, got)
			}
			if since == 0 && len(got) >= len(all) {
				t.Fatalf("%s: the replay sent %d events for a log of %d", stream, len(got), len(all))
			}
			for _, ev := range got {
				if ev.Seq <= uint64(since) {
					t.Fatalf("%s from %d: got seq %d again", stream, since, ev.Seq)
				}
			}
		}
	}
}

// cursors are the places a returning app might hold a stream up to: every one for a short stream.
func cursors(n int) []int {
	var out []int
	for i := 0; i <= n; i++ {
		out = append(out, i)
	}
	return out
}

// storedEvents reads a stream's whole log from the database.
func storedEvents(t *testing.T, b *stack.Broker, stream string) []*pb.StreamEvent {
	t.Helper()
	return kit.Decode(t, b.Strings(`SELECT body::text FROM `+b.StreamSchema(stream)+`.events WHERE stream = $1 ORDER BY seq`, stream))
}
