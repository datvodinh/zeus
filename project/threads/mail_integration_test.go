//go:build integration

package threads_test

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"

	"google.golang.org/protobuf/proto"

	"example.com/app/project/threads"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func (c *pc) knows(item string) bool { return c.mind().known[item] }

// turnsHeardOf is how many turns the coordinator was told the end of.
func (w *world) turnsHeardOf() int {
	return len(slices.DeleteFunc(w.wakeKinds(), func(kind string) bool { return kind != "thread.idle" }))
}

func TestAMessageIsSentUntilTheAgentHasIt(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	th := w.start("Make a page")
	c.hear()
	lost := func(when string, again func()) {
		t.Helper()
		id := w.message(th, "In blue")
		if !w.thread(th).InTurn {
			t.Errorf("%s: the thread is in no turn right after a message", when)
		}
		c.read = len(c.l.events())
		again()
		if c.hear(); !c.knows(id) {
			t.Errorf("%s: it is not sent again", when)
		}
	}
	lost("while the program starts", c.beat)
	lost("when the program runs", func() { c.post(100, true) })
	c.say("It is blue.")
	c.end("done")
	c.post(100, true)
	if w.thread(th).InTurn {
		t.Fatal("the turn is over, and the thread is still in it")
	}
	lost("between two turns", c.beat)
}

// A daemon that has just started asks what waits before it starts a program. A run that is over by then is not told what
// the next one is to do.
func TestWhatWaitsComesWithTheAnswer(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	ask := func() []*pb.AgentItem {
		t.Helper()
		ack, err := w.side.Hub.RunLines(w.ctx, c.d, &pb.RunLines{Run: c.run, After: uint64(c.stored)})
		if err != nil || int(ack.Upto) != c.stored {
			t.Fatalf("%v, and there are %d lines: %v", ack, c.stored, err)
		}
		return ack.Items
	}
	first, second := w.message(th, "In blue"), w.message(th, "And in red")
	waits := ask()
	if len(waits) != 2 || waits[0].Id != first || waits[1].Id != second || waits[1].Text != "And in red" {
		t.Errorf("it hears that %v waits", waits)
	}
	c.take(waits[:1])
	if c.post(100, true); !c.knows(second) {
		t.Error("the answer to its lines does not bring the rest")
	}
	c.post(100, true)
	if waits := ask(); len(waits) != 0 {
		t.Errorf("it hears that %v waits, and has it all", waits)
	}
	w.message(th, "And in green")
	w.act(th, "pause")
	if waits := ask(); len(waits) != 0 {
		t.Errorf("a run that is over hears that %v waits", waits)
	}
}

func TestAMessageInATurnKeepsTheThreadInOne(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	w.message(th, "And in blue")
	c.end("done")
	c.post(100, true)
	if !w.thread(th).InTurn || w.turnsHeardOf() != 0 {
		t.Fatal("the thread counts as idle, and its agent has a message to read")
	}
	for c.hear() {
	}
	c.say("It is blue.")
	c.end("done")
	c.post(100, true)
	if w.thread(th).InTurn || w.turnsHeardOf() != 1 {
		t.Errorf("in a turn %v, and the coordinator heard of %d", w.thread(th).InTurn, w.turnsHeardOf())
	}
}

// An agent goes on by itself when a command that it left running has ended.
func TestATurnThatTheAgentBeginsByItself(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	turn := func(heard int, in bool) {
		t.Helper()
		c.post(100, true)
		if w.thread(th).InTurn != in || w.turnsHeardOf() != heard {
			t.Fatalf("in a turn %v and %d heard of, want %v and %d", w.thread(th).InTurn, w.turnsHeardOf(), in, heard)
		}
	}
	c.end("done")
	turn(1, false)
	c.say("The build is over.")
	turn(1, true)
	c.end("done")
	turn(2, false)
	c.say("The tests are over too.")
	c.end("done")
	turn(3, false)
}

func TestWhatIsSaidAsAStayEndsStartsTheNextOne(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	c.end("done")
	c.post(100, true)
	c.leave("")
	w.message(th, "In blue")
	c.post(100, true)
	same(t, "the next stay", c.l.told(t), "human: In blue")
	if n := len(c.l.assigned()); n != 2 || !w.thread(th).InTurn {
		t.Fatalf("%d stays, in a turn %v", n, w.thread(th).InTurn)
	}
	for c.hear() {
	}
	c.say("It is blue.")
	c.end("done")
	c.post(100, true)
	c.leave("")
	w.message(th, "In red")
	w.side.Hub.Move(w.ctx, th, "paused", threads.PausedByYou, "")
	c.post(100, true)
	if n := len(c.l.assigned()); n != 2 {
		t.Error("a thread that you paused goes on")
	}
}

// A turn's end can reach the project side with the stay after it. What it came to is what that agent said then.
func TestATurnThatEndedUnheardIsStillThatRunsOwn(t *testing.T) {
	w := projectWorld(t)
	_, c := w.agentAtWork()
	c.say("The page is made.")
	c.end("done")
	c.away()
	w.side.MachineLost(w.ctx, "m1", "offline")
	c.back()
	for c.hear() {
	}
	c.post(100, true)
	if r := w.run(c.run); r.Summary != "The page is made." || w.turnsHeardOf() != 1 {
		t.Errorf("the turn came to %q, and the coordinator heard of %d", r.Summary, w.turnsHeardOf())
	}
}

func TestTheLastWordsOfAStayYouEndedChangeNothing(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	w.act(th, "pause")
	c.say("One more word.")
	c.leave("it was killed")
	c.post(100, true)
	if th, r := w.thread(th), w.run(c.run); !c.finished || th.State != "paused" || th.InTurn || r.State != "finished" {
		t.Errorf("the thread is %s, in a turn %v, and the run %s", th.State, th.InTurn, r.State)
	}
}

func TestAMessageForAStayThatFailedHasOneOfItsOwn(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	th := w.start("Make a page")
	c.hear()
	w.message(th, "In blue")
	c.leave("the disk is full")
	c.post(100, true)
	same(t, "it came too late for the first", c.l.told(t), "human: In blue")

	// A computer that cannot even write down that the agent came would fail with it forever.
	for c.hear() {
	}
	if err := w.side.Hub.RunFinished(w.ctx, c.d, &pb.RunFinish{Run: c.run, State: "failed", Error: "the disk is full"}); err != nil {
		t.Fatal(err)
	}
	if n, th := len(c.l.assigned()), w.thread(th); n != 2 || th.State != "failed" || th.InTurn {
		t.Errorf("%d stays, and the thread is %s, in a turn %v", n, th.State, th.InTurn)
	}
}

// answered has the agent of a thread end its turn before a call has its answer, which then comes.
func answered(t *testing.T, w *world, th string, c *pc) {
	t.Helper()
	call := c.write(&pb.AgentLine{Body: []byte("call")})
	c.end("done")
	c.log[len(c.log)-1].Over.Waits = []string{"c1"}
	c.post(100, true)
	if _, err := w.side.Journals.Call(w.ctx, th, c.run, "c1", call.N, func(context.Context, bool) (string, error) { return "Yes, blue", nil }); err != nil {
		t.Fatal(err)
	}
	if w.thread(th).InTurn {
		t.Fatal("the thread is in a turn, and its agent has not heard the answer")
	}
}

func TestAnAnswerNobodyHeardIsHeardOnTheNextStay(t *testing.T) {
	t.Run("its computer is lost", func(t *testing.T) {
		w := projectWorld(t)
		th, c := w.agentAtWork()
		answered(t, w, th, c)
		other := w.pc("m2")
		c.away()
		w.side.MachineLost(w.ctx, "m1", "offline")
		if len(other.l.assigned()) != 1 || !w.thread(th).InTurn {
			t.Errorf("another computer has %d stays, in a turn %v", len(other.l.assigned()), w.thread(th).InTurn)
		}
	})
	t.Run("its computer lost it", func(t *testing.T) {
		w := projectWorld(t)
		th, c := w.agentAtWork()
		answered(t, w, th, c)
		c.finished = true
		c.beat()
		c.beat()
		if len(c.l.assigned()) != 2 || !w.thread(th).InTurn {
			t.Errorf("%d stays, in a turn %v", len(c.l.assigned()), w.thread(th).InTurn)
		}
	})
}

func TestAModelIsForTheNextTurnOfTheSameStay(t *testing.T) {
	w := projectWorld(t)
	w.models.listed = map[string]bool{"claude-code/n": true}
	th, c := w.agentAtWork()
	if err := w.side.Hub.SetModel(w.ctx, th, "claude-code", "n", "you"); err != nil {
		t.Fatal(err)
	}
	evs := c.l.events()
	last := evs[len(evs)-1].GetRunInput().GetItems()
	if len(last) != 1 || last[0].Do != "model" || last[0].Model != "n" || w.activeRun(th).Model != "n" {
		t.Errorf("its computer is sent %v, and the run has %q", last, w.activeRun(th).Model)
	}
}

// Property: lines that come again while the first copy is being stored are stored once, and each sender hears so. A
// computer that is told "conflict" takes its agent for gone.
func TestLinesThatComeTwiceAtOnce(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	for range 5 {
		c.say("More.")
		c.step()
		var wg sync.WaitGroup
		for range 8 {
			p := &pb.RunLines{Run: c.run, After: uint64(c.stored)}
			for _, l := range c.log[c.stored:] {
				p.Lines = append(p.Lines, proto.CloneOf(l))
			}
			wg.Go(func() {
				if ack, err := w.side.Hub.RunLines(w.ctx, c.d, p); err != nil || int(ack.Upto) != len(c.log) {
					t.Errorf("%v, and there are %d: %v", ack, len(c.log), err)
				}
			})
		}
		wg.Wait()
		c.stored = len(c.log)
	}
	steps := 0
	for _, ev := range w.events(eventlog.ThreadStream(th)) {
		if ev.GetStep() != nil {
			steps++
		}
	}
	if steps != 5 {
		t.Errorf("%d steps, want 5", steps)
	}
}

func TestNobodyWritesInTheNameOfAnotherThread(t *testing.T) {
	w := projectWorld(t)
	_, c := w.agentAtWork()
	mine := c.run
	other := w.start("Make a song")
	c.say("I am at it.")
	c.log[len(c.log)-1].Run = w.activeRun(other).ID
	_, err := w.side.Hub.RunLines(w.ctx, c.d, &pb.RunLines{Run: mine, After: uint64(c.stored), Lines: c.log[c.stored:]})
	if err == nil || codeOf(t, err) != "bad_request" {
		t.Errorf("a line with the run of another thread: %v", err)
	}
}

// A computer whose disk was put back has other lines where the project has some. They would be two agents in one.
func TestAComputerWithAnotherJournalLosesTheAgent(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	c.say("It is blue.")
	c.post(100, true)
	is := len(w.events(eventlog.ThreadStream(th)))
	c.log = c.log[:len(c.log)-1]
	c.stored = len(c.log)
	c.step()
	if c.post(100, true); !c.finished {
		t.Error("it still has the agent")
	}
	if n := len(w.events(eventlog.ThreadStream(th))); n != is {
		t.Errorf("the thread shows %d more events", n-is)
	}
}

// A project that goes on from a copy knows nothing of its last seconds, nor of a run that began in them.
func TestTheLinesOfARunThatTheProjectLost(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	c.end("done")
	c.leave("")
	c.post(100, true)
	first, has := c.run, len(c.log)
	w.message(th, "In blue")
	for c.hear() {
	}
	c.say("It is blue.")
	c.post(100, true)
	for _, sql := range []string{
		`DELETE FROM runs WHERE id = '` + c.run + `'`, fmt.Sprintf(`DELETE FROM agent_lines WHERE n > %d`, has),
		fmt.Sprintf(`UPDATE agent_journals SET n = %d, run = '%s', idle = true`, has, first), `UPDATE threads SET in_turn = false`,
	} {
		if _, err := w.pool.Exec(w.ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	c.beat()
	for c.hear() {
	}
	if !c.left {
		t.Fatal("the run that nobody knows goes on")
	}
	w.message(th, "And round")
	w.calm(c)
	page, err := w.side.Journals.Page(w.ctx, th, 0)
	if err != nil || len(page.Lines) != len(c.log) {
		t.Fatalf("the project has %d lines, and its computer %d (%v)", len(page.GetLines()), len(c.log), err)
	}
	if got := w.thread(th); got.State != "working" || got.InTurn {
		t.Errorf("the thread is %s, in a turn %v", got.State, got.InTurn)
	}
}

// A CLI can say more of a call that it said was over.
func TestACallThatIsOverTwiceIsOneStep(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	c.step()
	again := func() {
		was := proto.CloneOf(c.log[len(c.log)-1].Event)
		id := was.Id
		c.write(&pb.AgentLine{Body: []byte("step"), Event: was}).Event.Id = id
	}
	again()
	c.post(100, true)
	again()
	c.post(100, true)
	var steps []int32
	for _, ev := range w.events(eventlog.ThreadStream(th)) {
		if st := ev.GetStep(); st != nil {
			steps = append(steps, st.Index)
		}
	}
	if !slices.Equal(steps, []int32{1}) {
		t.Errorf("the steps %v, want one", steps)
	}
}
