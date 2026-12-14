package threads

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Each event of a run is stored once, in the daemon's order (docs/engineering/formal/Delivery.tla, ExactlyOnceInOrder). A daemon
// sends a batch again when its socket drops mid-call, while the broker may still be working on the first copy: here
// the same batches arrive eight at a time.
func TestSameBatchAtOnceIsStoredOnce(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{MoveAfter: time.Minute})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Once")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code", Scenario: workerLong})
	th := kit.StartThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+th.Id, 20*time.Second, "first words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	run := kit.RunsOf(t, app, th.Id)[0]
	m.Proc.Kill()
	// The project's computer learns who is connected from the broker's mirror: once it saw the daemon go, the next
	// one that names it is the raw daemon's, and until then it answers that the daemon is away.
	app.Wait("fleet", 20*time.Second, "solo is off", func(ev *pb.StreamEvent) bool {
		return ev.Kind == "computer.offline" && ev.GetComputer().GetMachine().GetName() == "solo"
	})
	raw := m.Raw(b)

	// An empty batch is answered with the last dseq stored.
	var res *pb.Response
	stack.Eventually(t, 10*time.Second, "the project's computer sees the daemon back", func() bool {
		var err error
		res, err = raw.Try(&pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: run.Id}})
		return err == nil
	})
	next := res.GetRunEventsAck().GetUptoDseq() + 1
	const batches, copies, size = 5, 8, 3
	for n := range batches {
		evs := make([]*pb.StreamEvent, size)
		for i := range evs {
			evs[i] = &pb.StreamEvent{Id: fmt.Sprintf("once-%d-%d", n, i), Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: fmt.Sprintf("line %d.%d", n, i)}}}
		}
		var wg sync.WaitGroup
		for range copies {
			wg.Go(func() {
				_, _ = raw.Try(&pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: run.Id, FirstDseq: next, Events: evs}})
			})
		}
		wg.Wait()
		next += size
	}
	want := batches * size
	stack.Eventually(t, 10*time.Second, "the lines arrived", func() bool {
		return strings.Contains(strings.Join(app.Text("thread:"+th.Id), "\n"), fmt.Sprintf("line %d.%d", batches-1, size-1))
	})
	var got []string
	for _, ev := range app.Events("thread:" + th.Id) {
		if m := ev.GetAgentMessage(); m != nil && strings.HasPrefix(m.Text, "line ") {
			got = append(got, m.Text)
		}
	}
	if len(got) != want {
		t.Fatalf("%d batches of %d events sent %d times each: stored %d events, want %d: %q", batches, size, copies, len(got), want, got)
	}
	for i, text := range got {
		if text != fmt.Sprintf("line %d.%d", i/size, i%size) {
			t.Fatalf("out of order at %d: %q", i, got)
		}
	}
	if res, err := raw.Try(&pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: run.Id}}); err != nil || res.GetRunEventsAck().GetUptoDseq() != next-1 {
		t.Fatalf("last dseq %v, want %d (%v)", res.GetRunEventsAck().GetUptoDseq(), next-1, err)
	}
}

// An app gets every stored event once the stream goes quiet (docs/engineering/formal/Subscribe.tla, CaughtUp). A burst larger
// than the app's live buffer is dropped from the buffer, not from the log: the app is told it is behind and reads the
// rest, without waiting for a later event to show the gap.
func TestBurstLargerThanTheLiveBufferStillArrives(t *testing.T) {
	b := stack.StartBroker(t, stack.Options{MoveAfter: time.Minute})
	_, app := b.Owner()
	pr := kit.NewProject(t, app, "Burst")
	b.StartCoordinator(kit.CoordStart)
	m := b.Pair(app, stack.MachineOpts{Name: "solo", Role: "code", Scenario: workerLong})
	th := kit.StartThread(t, app, pr.Id, "start: long")
	app.Wait("thread:"+th.Id, 20*time.Second, "first words", func(ev *pb.StreamEvent) bool { return ev.GetAgentMessage() != nil })
	run := kit.RunsOf(t, app, th.Id)[0]
	m.Proc.Kill()
	app.Wait("fleet", 20*time.Second, "the worker is off", func(ev *pb.StreamEvent) bool {
		return ev.Kind == "computer.offline" && ev.GetComputer().GetMachine().GetName() == "solo"
	})
	raw := m.Raw(b)
	var res *pb.Response
	var err error
	// The project's computer learns of the raw connection from the broker's mirror, a moment after it is made.
	stack.Eventually(t, 10*time.Second, "the project's computer sees the worker back", func() bool {
		res, err = raw.Try(&pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: run.Id}})
		return err == nil || !strings.Contains(err.Error(), "not connected")
	})
	if err != nil {
		t.Fatal(err)
	}
	const size = 4000 // the live buffer holds 1024
	evs := make([]*pb.StreamEvent, size)
	for i := range evs {
		evs[i] = &pb.StreamEvent{Id: fmt.Sprintf("burst-%d", i), Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: fmt.Sprintf("burst %d", i)}}}
	}
	if _, err := raw.Try(&pb.Request_RunEvents{RunEvents: &pb.RunEvents{Run: run.Id, FirstDseq: res.GetRunEventsAck().GetUptoDseq() + 1, Events: evs}}); err != nil {
		t.Fatal(err)
	}
	stack.Eventually(t, 15*time.Second, "the whole burst reached the app with nothing else happening on the stream", func() bool {
		all := app.Events("thread:" + th.Id)
		last := all[len(all)-1].GetAgentMessage()
		return last != nil && last.Text == fmt.Sprintf("burst %d", size-1)
	})
	// Every event of the burst is its own item, so the app holds each of them, in order (what it was sent before
	// the burst may be folded, so those seqs only rise).
	next := 0
	for _, ev := range app.Events("thread:" + th.Id) {
		if m := ev.GetAgentMessage(); m != nil && m.Text == fmt.Sprintf("burst %d", next) {
			next++
		}
	}
	if next != size {
		t.Fatalf("the app holds %d of the burst's %d events in order", next, size)
	}
	kit.SeqsHold(t, b, "thread:"+th.Id, app.Events("thread:"+th.Id))
}
