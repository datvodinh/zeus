//go:build integration

package threads_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/project/journals"
	"example.com/app/project/threads"
	"example.com/app/shared/db/gen/store"
	"example.com/app/shared/db/pgval"
	"example.com/app/shared/eventlog"
	pb "example.com/app/shared/gen/protocolv1"
)

func (w *world) start(goal string) string {
	w.t.Helper()
	th, err := w.side.Hub.Start(w.ctx, threads.StartArgs{Project: "p1", Title: "Pages", Goal: goal, Harness: "claude-code"})
	if err != nil {
		w.t.Fatal(err)
	}
	return th.Id
}

func (w *world) message(thread, text string) string {
	w.t.Helper()
	id, err := w.side.Hub.Message(w.ctx, threads.Message{Thread: thread, Text: text, Trust: "human"})
	if err != nil {
		w.t.Fatal(err)
	}
	return id
}

func (w *world) act(thread, what string) {
	w.t.Helper()
	if err := w.side.Hub.Act(w.ctx, thread, what); err != nil {
		w.t.Fatal(err)
	}
}

// told is what the last stay on a computer began with: who says it, what to do and the text.
func (l *link) told(t *testing.T) []string {
	t.Helper()
	all := l.assigned()
	if len(all) == 0 || all[len(all)-1].Agent == nil {
		t.Fatalf("no agent was given to this computer: %v", all)
	}
	var out []string
	for _, i := range all[len(all)-1].Agent.Items {
		what, _, _ := strings.Cut(i.Id, ":")
		if i.From != "" {
			what = i.From
		}
		out = append(out, strings.TrimSpace(strings.TrimSpace(what+" "+i.Do)+": "+i.Text))
	}
	return out
}

func same(t *testing.T, when string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: %q\nwant %q", when, got, want)
	}
}

func TestAnAgentIsToldFirstWhatItsThreadIsFor(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	settled := w.start("Make a song")
	w.message(settled, "In red")
	w.act(settled, "resolve")
	w.message(settled, "One more verse")
	same(t, "its work was over before it could begin", c.l.told(t), "goal: Make a song", "human: One more verse")

	c.read = len(c.l.events()) // one agent at a time
	begun := w.start("Make a film")
	for c.hear() {
	}
	c.say("The film is made.")
	c.end("done")
	c.leave("")
	c.post(100, true)
	w.message(begun, "Shorter")
	same(t, "it has a journal", c.l.told(t), "human: Shorter")
	for c.hear() {
	}
	c.say("I am at it.")
	c.end("failed")
	c.leave("")
	c.post(100, true)
	w.act(begun, "resolve")
	w.message(begun, "A new one")
	same(t, "its work was over before it could go on", c.l.told(t), "human settle:", "human: A new one")
}

func TestWorkThatWasOverBeforeAnybodyHadItIsNotDone(t *testing.T) {
	w := projectWorld(t)
	th := w.start("Make a poem")
	w.message(th, "In white")
	w.act(th, "resolve")
	c := w.pc("m1")
	w.message(th, "It rhymes")
	same(t, "it was over before there was a computer", c.l.told(t), talk("Make a poem", "[the person] In white"), "human: It rhymes")
}

// Bug: a computer went away before the first line of its agent was here, and came back once the thread was resolved. The
// agent then did all that it was for as well when you said something new.
func TestWorkThatWasOverBeforeItsFirstLineCameIsNotDone(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	th := w.start("Make a poem")
	for c.hear() {
	}
	c.away()
	w.side.MachineLost(w.ctx, "m1", "the machine went offline")
	w.act(th, "resolve")
	c.back()
	c.leave("")
	c.post(100, true)
	w.message(th, "It rhymes")
	same(t, "it was over when its first line came", c.l.told(t), "human settle:", "human: It rhymes")
}

// A stay that nobody took leaves nothing behind that the next one would be told twice, or that is not so any more.
func TestTheNextStayIsToldWhatTheLastOneWasNot(t *testing.T) {
	w := projectWorld(t)
	w.models.listed = map[string]bool{"claude-code/m": true, "claude-code/n": true}
	c, other := w.pc("m1"), w.pc("m2")
	other.away()
	th := w.start("Make a page")
	pick := func(model string) {
		t.Helper()
		if err := w.side.Hub.SetModel(w.ctx, th, "claude-code", model, "you"); err != nil {
			t.Fatal(err)
		}
	}
	c.away()
	w.message(th, "In blue")
	pick("m")
	w.side.MachineLost(w.ctx, "m1", "offline")
	pick("n")
	other.back()
	same(t, "the first computer never took it", other.l.told(t), "goal: Make a page", "human: In blue")
	if a := other.l.assigned(); a[len(a)-1].Run.Model != "n" {
		t.Errorf("it begins with the model %q", a[len(a)-1].Run.Model)
	}
}

// agentAtWork is a thread whose agent is in its first turn on m1.
func (w *world) agentAtWork() (string, *pc) {
	w.t.Helper()
	c := w.pc("m1")
	th := w.start("Make a page")
	for c.hear() {
	}
	c.say("I am at it.")
	c.post(100, true)
	if t := w.thread(th); !t.InTurn {
		w.t.Fatalf("the thread is %s and in no turn", t.State)
	}
	return th, c
}

func TestAnAnswerThatComesLateStartsTheAgentAgain(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	call := c.write(&pb.AgentLine{Body: []byte("call")})
	c.end("done")
	c.log[len(c.log)-1].Over.Waits = []string{"c1"}
	c.post(100, true)

	first, asked, answer := c.run, make(chan struct{}), make(chan string)
	ask := func(run string, do journals.Do) (*pb.AgentToolResult, error) {
		return w.side.Journals.Call(w.ctx, th, run, "c1", call.N, do)
	}
	go func() {
		_, _ = ask(first, func(context.Context, bool) (string, error) { close(asked); return <-answer, nil })
	}()
	<-asked
	c.leave("")
	c.post(100, true)
	if th := w.thread(th); th.InTurn || len(c.l.assigned()) != 1 {
		t.Fatalf("while the answer is not there: in turn %v, %d stays", th.InTurn, len(c.l.assigned()))
	}
	answer <- `{"text":"Yes, blue"}`
	until(t, "the agent has a new stay", func() bool { return len(c.l.assigned()) == 2 })
	if th := w.thread(th); !th.InTurn {
		t.Error("the thread is in no turn, and its agent goes on")
	}
	for c.hear() {
	}
	c.post(100, true)
	got, err := ask(c.run, func(context.Context, bool) (string, error) { return "asked again", nil })
	if err != nil || got.ResultJson != `{"text":"Yes, blue"}` {
		t.Errorf("the agent hears %v, %v", got, err)
	}
}

func until(t *testing.T, what string, is func() bool) {
	t.Helper()
	for end := time.Now().Add(10 * time.Second); !is(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("still not so: %s", what)
		}
	}
}

// What the screen looked like is kept once, where the apps get it, and not in the journal too.
func TestThePictureOfAStepIsNotInTheJournal(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	c.step()
	c.write(&pb.AgentLine{Body: []byte("step"), Event: &pb.StreamEvent{Body: &pb.StreamEvent_CuStep{CuStep: &pb.CuStep{Action: "click"}}}})
	c.post(100, true)
	if evs := w.events(eventlog.ThreadStream(th)); !slices.ContainsFunc(evs, func(ev *pb.StreamEvent) bool { return ev.GetScreen().GetLive() }) {
		t.Error("the apps are not told that there is a screen to watch")
	}
	c.write(&pb.AgentLine{Body: []byte("step"), Event: &pb.StreamEvent{Body: &pb.StreamEvent_Step{Step: &pb.Step{Kind: "computer", Label: "Click", Screenshot: []byte("a picture")}}}})
	c.post(100, true)

	var steps []*pb.Step
	for _, ev := range w.events(eventlog.ThreadStream(th)) {
		if st := ev.GetStep(); st != nil {
			steps = append(steps, st)
		}
	}
	if len(steps) != 2 || steps[0].Index != 1 || steps[1].Index != 2 || steps[1].ScreenshotBlob == "" || len(steps[1].Screenshot) > 0 {
		t.Fatalf("the apps are shown the steps %v", steps)
	}
	var shot strings.Builder
	if err := w.blobs.Get("p1", steps[1].ScreenshotBlob, &shot); err != nil || shot.String() != "a picture" {
		t.Errorf("the picture is %q, %v", shot.String(), err)
	}
	page, err := w.side.Journals.Page(w.ctx, th, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range page.Lines {
		if len(l.Event.GetStep().GetScreenshot()) > 0 {
			t.Errorf("line %d has the picture", l.N)
		}
	}
}

// Bug: a project side that was stopped between storing a turn's end and acting on it left the thread working forever.
func TestAHeartbeatEndsATurnThatIsOver(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	c.end("done")
	j, err := w.side.Journals.Read(w.ctx, th)
	if err != nil {
		t.Fatal(err)
	}
	line := c.log[len(c.log)-1]
	ev := &pb.StreamEvent{Id: c.run + ":" + line.Event.Id, Body: line.Event.Body}
	if err := w.side.Journals.Store(w.ctx, j, []*pb.AgentLine{line}, eventlog.ThreadStream(th), []*pb.StreamEvent{ev}, nil); err != nil {
		t.Fatal(err)
	}
	if !w.thread(th).InTurn {
		t.Fatal("nobody has acted on it yet")
	}
	c.beat()
	if w.thread(th).InTurn {
		t.Error("the thread is still in the turn that is over")
	}
	if kinds := w.wakeKinds(); !slices.Contains(kinds, "thread.idle") {
		t.Errorf("the coordinator hears %v", kinds)
	}
}

// Bug: a heartbeat that came before the first line of a thread's next stay took the end of the last stay for its own, and
// the thread was shown as done, and the coordinator told so, while its agent began.
func TestAHeartbeatBeforeAStayHasBegunEndsNothing(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	c.end("limited")
	c.post(100, true)
	w.side.Hub.ReplacePaused(w.ctx)
	for c.hear() {
	}
	c.beat()
	if t := w.thread(th); !t.InTurn || t.State != "working" {
		w.t.Errorf("the thread is %s, in turn %v", t.State, t.InTurn)
	}
	if kinds := w.wakeKinds(); slices.Contains(kinds, "thread.idle") {
		t.Errorf("the coordinator hears %v", kinds)
	}
}

// Bug: a computer that came back was sent its run again, and a heartbeat from before that still counted: with the next one
// the run was taken for one that is not there, and another computer began while it was on its way.
func TestAHeartbeatFromBeforeARunWasSentSaysNothing(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	w.pc("m2")
	th := w.start("Make a page")
	c.beat()
	c.away()
	c.back()
	w.side.MachineLost(w.ctx, "m1", "offline")
	for _, want := range []string{"queued", "starting"} {
		w.side.Hub.ReconcileRuns(w.ctx, c.d, nil)
		if r := w.activeRun(th); r.MachineID.String != "m2" || r.State != want {
			t.Errorf("the next run is %s on %s, want it %s on m2", r.State, r.MachineID.String, want)
		}
	}
}

func TestALimitPausesTheThreadAndKeepsWhatWaits(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	c.end("limited")
	c.post(100, true)
	if th := w.thread(th); th.State != "paused" || th.InTurn || !strings.HasPrefix(th.Reason, "Waiting for the limit reset at") {
		t.Fatalf("the thread is %s, in turn %v: %s", th.State, th.InTurn, th.Reason)
	}
	if r := w.run(c.run); r.State != "finished" {
		t.Errorf("the run is %s", r.State)
	}
	id := w.message(th, "And in blue")
	j, err := w.side.Journals.Read(w.ctx, th)
	if err != nil || len(j.Mail) != 1 || j.Mail[0].Id != id {
		t.Errorf("what waits for the agent: %v, %v", j.Mail, err)
	}
}

// Bug: a thread that waited for a limit stayed paused after the reset when the project's side was started again before
// that.
func TestAThreadGoesOnAtTheResetAlsoAfterARestart(t *testing.T) {
	w := projectWorld(t)
	w.inBetween()
	th, c := w.agentAtWork()
	w.side.Hub.UsageReport(w.ctx, &pb.UsageReport{Run: c.run, Usage: &pb.Usage{
		Login: "claude-code:subscription", Provider: "anthropic", Status: "limited", ResetsMs: time.Now().Add(time.Second).UnixMilli(),
	}})
	c.end("limited")
	c.post(100, true)
	w.stopped(0, func() {})
	ctx, stop := context.WithCancel(w.ctx)
	defer stop()
	w.side.Start(ctx)
	w.side.MachineOnline(w.ctx, c.d)
	if th := w.thread(th); th.State != "paused" {
		t.Fatalf("before the reset the thread is %s", th.State)
	}
	until(t, "the thread goes on", func() bool { return w.thread(th).InTurn && len(w.runs(th)) == 2 })
}

// A project's coordinator can meet a limit too. A thread that has to wait for that goes on at the reset like any other.
func TestAThreadGoesOnAtTheResetOfALimitThatNoThreadMet(t *testing.T) {
	w := projectWorld(t)
	w.pc("m1")
	w.side.Hub.UsageReport(w.ctx, &pb.UsageReport{Run: "cs_p1_1", Usage: &pb.Usage{
		Login: "claude-code:subscription", Provider: "anthropic", Status: "limited", ResetsMs: time.Now().Add(time.Second).UnixMilli(),
	}})
	th := w.start("Make a page")
	if th := w.thread(th); th.State != "paused" {
		t.Fatalf("before the reset the thread is %s", th.State)
	}
	until(t, "the thread goes on", func() bool { return w.thread(th).InTurn })
}

func TestWhenALimitIsOver(t *testing.T) {
	w := projectWorld(t)
	w.pc("m1")
	now := time.Now()
	for _, c := range []struct {
		name string
		says int64 // the last report, in Unix milliseconds
		in   time.Duration
	}{
		{"the agent does not say", 0, time.Hour},
		{"it said so of an earlier one", now.Add(-time.Minute).UnixMilli(), time.Hour},
		{"it says so", now.Add(3 * time.Hour).UnixMilli(), 3 * time.Hour},
	} {
		w.side.Hub.UsageReport(w.ctx, &pb.UsageReport{Usage: &pb.Usage{Login: "claude-code:subscription", Provider: "anthropic", Status: "limited", ResetsMs: c.says}})
		over := w.side.Hub.ResetOf(w.ctx, store.Run{MachineID: pgval.PText("m1"), Harness: "claude-code"})
		if in := over.Sub(now).Round(time.Minute); in != c.in {
			t.Errorf("%s: the limit is over in %s, want %s", c.name, in, c.in)
		}
	}
}

func TestStopIsRefusedWhenNothingRuns(t *testing.T) {
	w := projectWorld(t)
	th, c := w.agentAtWork()
	w.act(th, "stop")
	c.away()
	if err := w.side.Hub.Act(w.ctx, th, "stop"); err == nil || codeOf(t, err) != "bad_request" {
		t.Errorf("stop on a computer that is away: %v", err)
	}
	c.back()
	c.end("done")
	c.post(100, true)
	if err := w.side.Hub.Act(w.ctx, th, "stop"); err == nil || codeOf(t, err) != "bad_request" {
		t.Errorf("stop between turns: %v", err)
	}
}

// A computer that cannot give the agent a place says so once: the thread has failed, and only a person tries again.
func TestAStayThatCannotBeginFailsTheThread(t *testing.T) {
	w := projectWorld(t)
	c := w.pc("m1")
	th := w.start("Make a page")
	for c.hear() {
	}
	c.leave("the disk is full")
	c.post(100, true)
	if th := w.thread(th); th.State != "failed" || th.InTurn || th.Reason != "the disk is full" {
		t.Fatalf("the thread is %s, in turn %v: %s", th.State, th.InTurn, th.Reason)
	}
	if n := len(c.l.assigned()); n != 1 {
		t.Fatalf("%d stays, want no other", n)
	}
	if kinds := w.wakeKinds(); !slices.Equal(kinds, []string{"thread.failed"}) {
		t.Errorf("the coordinator hears %v", kinds)
	}
	w.act(th, "retry")
	if th := w.thread(th); th.State != "working" || !th.InTurn || len(c.l.assigned()) != 2 {
		t.Errorf("after retry the thread is %s, in turn %v, %d stays", th.State, th.InTurn, len(c.l.assigned()))
	}
	for c.hear() {
	}
	w.side.Hub.Move(w.ctx, th, "needs_you", "", "")
	c.leave("nobody signed in")
	c.post(100, true)
	if th := w.thread(th); th.State != "failed" || len(c.l.assigned()) != 2 {
		t.Errorf("a question was open, and the thread is %s with %d stays", th.State, len(c.l.assigned()))
	}
}
