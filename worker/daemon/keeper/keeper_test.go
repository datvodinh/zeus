package keeper

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/ids"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/harness"
	"example.com/app/worker/daemon/harness/harnesstest"
)

type (
	step     = harnesstest.Step
	fake     = harnesstest.Fake
	deafFake = harnesstest.Deaf
)

func script(steps ...step) string { return harnesstest.Script(steps...) }

func say(text string) step { return harnesstest.Say(text) }

const (
	roleVar = "KEEPER_ROLE"
	// A keeper that has no turn for five seconds is not hung: the computer that runs the tests can be a busy one.
	beatHere = 250 * time.Millisecond
)

// rig is a keeper that is a part of this process, and the daemon that hears it.
type rig struct {
	t    testing.TB
	b    *Box
	k    *keeper
	p    string // the id of its first program
	stop context.CancelFunc
	over chan struct{}
	*daemon
}

func one(a harness.Adapter) func(string) (harness.Adapter, error) {
	return func(string) (harness.Adapter, error) { return a, nil }
}

func shortDir(t testing.TB) string {
	t.Helper()
	//nolint:usetesting // a unix socket path has room for about 100 bytes, and t.TempDir is longer than that on macOS
	dir, err := os.MkdirTemp("", "k")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

func start(t testing.TB, a harness.Adapter) *rig {
	t.Helper()
	r := &rig{t: t}
	r.begin(a, func(*keeper) {})
	r.daemon = connect(t, r.b, 0)
	return r
}

// begin has a keeper that nobody hears yet.
func (r *rig) begin(a harness.Adapter, with func(k *keeper)) {
	r.t.Helper()
	b, err := create(shortDir(r.t), "a1", ids.New("s"))
	if err != nil {
		r.t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	r.b, r.p, r.stop, r.over = b, b.Stay+".p1", stop, make(chan struct{})
	r.k = newKeeper(b, one(a), slog.New(slog.DiscardHandler))
	with(r.k)
	go func() {
		defer close(r.over)
		if err := r.k.keep(ctx, b); err != nil {
			r.t.Error(err)
		}
	}()
	r.t.Cleanup(func() { stop(); <-r.over })
	soon(r.t, "the keeper", b.answers)
}

func soon(t testing.TB, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !ok(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("not in time: %s", what)
		}
	}
}

// daemon is one that hears a keeper.
type daemon struct {
	t         testing.TB
	l         *Line
	records   []agent.Record
	questions map[string]*Question
	now       *Now
	nows      int
	trouble   string
}

func connect(t testing.TB, b *Box, after uint64) *daemon {
	t.Helper()
	return connectAt(t, b, after, beatHere)
}

func connectAt(t testing.TB, b *Box, after uint64, beat time.Duration) *daemon {
	t.Helper()
	l, err := b.open(context.Background(), after, beat)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	return &daemon{t: t, l: l, questions: map[string]*Question{}}
}

// hear hears once more, if anything comes in time. It is false when the line is broken.
func (d *daemon) hear(wait time.Duration) (some, ok bool) {
	select {
	case h, ok := <-d.l.Heard():
		d.records = append(d.records, h.Records...)
		if h.Question != nil {
			if d.questions[h.Question.ID] != nil {
				d.t.Errorf("%s is asked twice", h.Question.ID)
			}
			d.questions[h.Question.ID] = h.Question
		}
		if h.Now != nil {
			if d.nows++; d.nows > 1 {
				d.t.Error("it says twice what is open")
			}
			d.now = h.Now
		}
		d.trouble += h.Trouble
		return true, ok
	case <-time.After(wait):
		return false, true
	}
}

func (d *daemon) next() bool {
	d.t.Helper()
	some, ok := d.hear(20 * time.Second)
	if !some {
		d.t.Fatalf("nothing more comes after\n%s", d)
	}
	return ok
}

// until hears until there is a record, and returns it.
func (d *daemon) until(what string, is func(r *agent.Record) bool) *agent.Record {
	d.t.Helper()
	for k := 0; ; k++ {
		for k >= len(d.records) {
			if !d.next() {
				d.t.Fatalf("the line broke (%v) before %s in\n%s", d.l.Err(), what, d)
			}
		}
		if is(&d.records[k]) {
			return &d.records[k]
		}
	}
}

func (d *daemon) ended(turns int) {
	d.t.Helper()
	d.until(fmt.Sprintf("the end of turn %d", turns), func(r *agent.Record) bool {
		if r.Event.GetTurnEnd() != nil {
			turns--
		}
		return turns == 0
	})
}

func (d *daemon) did(order string) *agent.Record {
	d.t.Helper()
	return d.until("order "+order, func(r *agent.Record) bool { return r.Did == order })
}

// inCall is the call that a turn begins with, once everything before it was heard: a program asks on one way and says
// what it does on another.
func (d *daemon) inCall(turn string) *agent.Call {
	d.t.Helper()
	d.did(turn)
	d.until("its text is read", func(r *agent.Record) bool { return r.Took == turn })
	return d.until("a call", func(r *agent.Record) bool { return r.Call != nil }).Call
}

func (d *daemon) gone(program string) *agent.Record {
	d.t.Helper()
	return d.until("the end of "+program, func(r *agent.Record) bool { return r.Ended && r.Program == program })
}

func (d *daemon) start(program string, op *Opening) {
	if op == nil {
		op = &Opening{}
	}
	if op.Cwd == "" {
		op.Cwd = os.TempDir()
	}
	d.l.Order(agent.Order{ID: "start:" + program, Do: agent.Start, Program: program, Harness: "fake"}, op)
}

func (d *daemon) send(program, id string, steps ...step) {
	d.l.Order(agent.Order{ID: id, Do: agent.Send, Program: program, Text: script(steps...)}, nil)
}

// String is what it heard, a line for each.
func (d *daemon) String() string {
	var b strings.Builder
	for k := range d.records {
		b.WriteString(brief(&d.records[k]) + "\n")
	}
	return b.String()
}

func brief(r *agent.Record) string {
	switch ev := r.Event; {
	case ev.GetAgentMessage() != nil:
		return "says " + ev.GetAgentMessage().GetText()
	case ev.GetTurnEnd() != nil:
		return "ends " + ev.GetTurnEnd().GetReason()
	case ev.GetSessionState() != nil:
		return "is " + ev.GetSessionState().GetState()
	case r.Session != "":
		return "session " + r.Session
	case r.Took != "":
		return "took " + r.Took
	case r.Call != nil:
		return strings.TrimSpace("calls " + r.Call.ID + " " + r.Call.Tool + " " + r.Call.Args)
	case r.Ask != "":
		return "asks " + r.Ask
	case r.Asked != "":
		return "asked " + r.Asked
	case r.Did != "":
		return strings.TrimSpace("did " + r.Did + " " + r.Err)
	case r.Ended:
		return strings.TrimSpace("over " + r.Err)
	}
	return "nothing " + r.Err
}

func (d *daemon) said() (words []string) {
	for k := range d.records {
		if m := d.records[k].Event.GetAgentMessage(); m != nil {
			words = append(words, m.GetText())
		}
	}
	return words
}

func TestATurnFromStartToEnd(t *testing.T) {
	t.Parallel()
	r := start(t, fake{})
	r.start(r.p, nil)
	r.send(r.p, "turn:1", say("one"), say("two"))
	r.ended(1)
	r.until("idle", func(r *agent.Record) bool { return r.Event.GetSessionState().GetState() == "idle" })
	r.l.Order(agent.Order{ID: "kill:" + r.p, Do: agent.Kill, Program: r.p}, nil)
	r.gone(r.p)
	got := strings.Split(strings.TrimSpace(r.String()), "\n")
	// Whether the program reads its text before the keeper writes down that it was sent is for nobody to know.
	got = slices.DeleteFunc(got, func(s string) bool { return s == "did turn:1" })
	want := []string{"did start:" + r.p, "is running", "session s1", "took turn:1", "says one", "says two", "ends completed", "is idle", "over"}
	if len(got) != len(want) || !strings.HasPrefix(got[len(got)-1], "over") || !slices.Equal(got[:len(got)-1], want[:len(want)-1]) {
		t.Fatalf("heard\n%s\nand not\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	r.l.Order(agent.Order{ID: "shut:" + r.b.ID, Do: agent.Shut}, nil)
	<-r.over
	soon(t, "a box without a keeper", func() bool { return !r.b.Alive() })
	r.k.take(&agent.Order{ID: "end:" + r.b.ID, Do: agent.Shut}, nil)
	r.k.take(&agent.Order{ID: "start:late", Do: agent.Start, Program: r.b.Stay + ".p2", Harness: "fake"}, &Opening{})
	if r.k.program.id != r.p {
		t.Fatal("a program starts in a box that is shut")
	}
	if _, err := r.b.Open(context.Background(), 0); !errors.Is(err, ErrGone) {
		t.Fatalf("Open = %v", err)
	}
}
