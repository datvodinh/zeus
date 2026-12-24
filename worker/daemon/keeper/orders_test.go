package keeper

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/doors"
	"example.com/app/worker/daemon/harness"
)

func (r *rig) order(do agent.Verb, id string) agent.Order {
	return agent.Order{ID: id, Do: do, Program: r.p, Harness: "fake"}
}

func (r *rig) program() *program {
	r.k.mu.Lock()
	defer r.k.mu.Unlock()
	return r.k.program
}

func (r *rig) kill() { r.l.Order(r.order(agent.Kill, "kill:"+r.p), nil) }

func (r *rig) call() *agent.Call {
	r.t.Helper()
	return r.until("a call", func(rec *agent.Record) bool { return rec.Call != nil }).Call
}

func (r *rig) says(word string) *agent.Record {
	r.t.Helper()
	return r.until(word, func(rec *agent.Record) bool { return rec.Event.GetAgentMessage().GetText() == word })
}

func TestAnOrderSentTwiceIsDoneOnce(t *testing.T) {
	t.Parallel()
	r := start(t, fake{})
	var given []agent.Order
	twice := func(o agent.Order) {
		given = append(given, o)
		for range 2 {
			r.l.Order(o, &Opening{Cwd: t.TempDir()})
		}
	}
	twice(r.order(agent.Start, "start:"+r.p))
	turn := r.order(agent.Send, "turn:1")
	turn.Text = script(step{Do: "call", Text: "do"}, say("one"), step{Do: "sleep", Ms: 60_000})
	twice(turn)
	reply := r.order(agent.Reply, "reply:"+r.call().ID)
	reply.Call, reply.Answer = r.call().ID, agent.Answer{Text: "the answer"}
	twice(reply)
	cut := r.order(agent.Interrupt, "cut:1")
	cut.Heard = r.says("one").N
	twice(cut)
	r.until("idle", func(rec *agent.Record) bool { return rec.Event.GetSessionState().GetState() == "idle" })
	again := func() {
		r.l.Close()
		r.daemon = connect(t, r.b, 0)
		for _, o := range given {
			r.l.Order(o, &Opening{Cwd: t.TempDir()})
		}
	}
	again()
	twice(r.order(agent.Kill, "kill:"+r.p))
	r.gone(r.p)
	again()
	r.l.Order(agent.Order{ID: "start:next", Do: agent.Start, Program: r.b.Stay + ".p2", Harness: "fake"}, &Opening{Cwd: t.TempDir()})
	late := turn
	late.ID = "turn:late"
	r.l.Order(late, nil)
	r.did("start:next")

	var did, rest []string
	for k := range r.records {
		if r.records[k].Err = ""; r.records[k].Did != "" {
			did = append(did, brief(&r.records[k]))
		} else {
			rest = append(rest, brief(&r.records[k]))
		}
	}
	// It asks for a call on another way than it says things on, so their order is anyone's.
	slices.Sort(did)
	slices.Sort(rest)
	if want := []string{"did cut:1", "did start:next", "did start:" + r.p, "did turn:1"}; !slices.Equal(did, want) {
		t.Errorf("it did %q", did)
	}
	call := r.p + ".c1"
	if want := []string{
		"asked " + call, "calls " + call + " do", "ends interrupted", "is idle", "is running", "over", "says call: the answer",
		"says one", "session s1", "took turn:1",
	}; !slices.Equal(rest, want) {
		t.Errorf("heard\n%s\nand not\n%s", strings.Join(rest, "\n"), strings.Join(want, "\n"))
	}
}

// An interrupt that comes when its turn has ended is not for the next one, which nobody wanted to stop.
func TestAnInterruptIsForTheTurnThatRanThen(t *testing.T) {
	t.Parallel()
	r := start(t, fake{})
	r.start(r.p, nil)
	r.send(r.p, "turn:1", say("one"))
	cut := r.order(agent.Interrupt, "cut:1")
	cut.Heard = r.says("one").N
	r.ended(1)
	r.send(r.p, "turn:2", say("two"), step{Do: "sleep", Ms: 100}, say("three"))
	r.says("two")
	r.l.Order(cut, nil)
	r.did("cut:1")
	r.says("three")
	r.ended(2)
	if s := r.String(); strings.Contains(s, "interrupted") || strings.Count(s, "ends completed") != 2 {
		t.Fatal(s)
	}
}

// adapters are what a keeper finds for a name.
type adapters struct {
	fake
	begins func(ctx context.Context, s harness.Spec) error
}

func (a adapters) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	if err := a.begins(ctx, s); err != nil {
		return nil, err
	}
	return a.fake.Start(ctx, s)
}

// A start that fails is an end with its reason, and the next one is as good as any.
func TestAStartThatFails(t *testing.T) {
	t.Parallel()
	n := 0
	r := start(t, adapters{begins: func(context.Context, harness.Spec) error {
		if n++; n == 1 {
			return errors.New("no such model")
		}
		return nil
	}})
	r.start(r.p, nil)
	if got := r.gone(r.p).Err; got != "no such model" {
		t.Errorf("it is over with %q", got)
	}
	bare := r.b.Stay + ".p2"
	r.l.Order(agent.Order{ID: "start:" + bare, Do: agent.Start, Program: bare, Harness: "fake"}, nil)
	if got := r.gone(bare).Err; got == "" {
		t.Error("a start without an opening worked")
	}
	refused := r.b.Stay + ".p3"
	r.l.Order(agent.Order{ID: "start:" + refused, Do: agent.Start, Program: refused, Harness: "fake"}, &Opening{Refused: "it has no key"})
	if got := r.gone(refused).Err; got != "it has no key" {
		t.Errorf("one that there cannot be is over with %q", got)
	}
	r.p = r.b.Stay + ".p4"
	r.start(r.p, nil)
	r.send(r.p, "turn:1", say("one"))
	r.ended(1)
}

// A program that is to end while it still starts does so, and none of its orders are left over for the next one.
func TestAKillWhileItStarts(t *testing.T) {
	t.Parallel()
	begun, n := make(chan struct{}), 0
	r := start(t, adapters{begins: func(ctx context.Context, _ harness.Spec) error {
		if n++; n > 1 {
			return nil
		}
		close(begun)
		<-ctx.Done()
		return ctx.Err()
	}})
	r.start(r.p, nil)
	<-begun
	r.send(r.p, "turn:1", say("one"))
	r.kill()
	r.gone(r.p)
	next := r.b.Stay + ".p2"
	r.start(next, nil)
	r.send(next, "turn:2", say("two"))
	r.ended(1)
	if got := strings.Join(r.said(), ", "); got != "two" {
		t.Fatalf("it said %q", got)
	}
}

// The next program starts when the one before has written its end down: nobody has to tell them apart.
func TestOneProgramAfterTheOther(t *testing.T) {
	t.Parallel()
	r := start(t, fake{Ends: 300 * time.Millisecond})
	r.start(r.p, nil)
	r.send(r.p, "turn:1", say("one"), step{Do: "sleep", Ms: 60_000})
	r.says("one")
	next := r.b.Stay + ".p2"
	r.start(next, nil)
	r.did("start:" + next)
	over := slices.IndexFunc(r.records, func(rec agent.Record) bool { return rec.Ended })
	began := slices.IndexFunc(r.records, func(rec agent.Record) bool { return rec.Did == "start:"+next })
	if over < 0 || over > began {
		t.Fatal(r.String())
	}
}

// stubborn is a harness that does not do everything it is told.
type stubborn struct {
	fake
	sends func(ctx context.Context, order string) error
	model func(name string) error
	lives time.Duration // so long after it was to end
}

type stubbornProc struct {
	harness.Reader
	h *stubborn
}

func (h *stubborn) Start(ctx context.Context, s harness.Spec) (harness.Process, error) {
	p, err := h.fake.Start(ctx, s)
	if err != nil {
		return nil, err
	}
	return stubbornProc{p.(harness.Reader), h}, nil
}

func (p stubbornProc) Kill() {
	time.Sleep(p.h.lives)
	p.Reader.Kill()
}

func (p stubbornProc) SendAs(ctx context.Context, id, text string) error {
	if p.h.sends != nil {
		if err := p.h.sends(ctx, id); err != nil {
			return err
		}
	}
	return p.Reader.SendAs(ctx, id, text)
}

func (p stubbornProc) SetModel(ctx context.Context, name string) error {
	if p.h.model != nil {
		if err := p.h.model(name); err != nil {
			return err
		}
	}
	return p.Reader.SetModel(ctx, name)
}

// The model is changed before the text that wants another one. When that does not work the text still arrives, and the
// next one tries again.
func TestATextWithAnotherModel(t *testing.T) {
	t.Parallel()
	asked := 0
	r := start(t, &stubborn{model: func(string) error {
		if asked++; asked == 1 {
			return errors.New("not now")
		}
		return nil
	}})
	r.start(r.p, nil)
	for n, model := range []string{"", "small", "small", "small", "large"} {
		o := r.order(agent.Send, "turn:"+string(rune('1'+n)))
		o.Model, o.Text = model, script(step{Do: "model"})
		r.l.Order(o, nil)
		r.ended(n + 1)
	}
	if got, want := strings.Join(r.said(), ", "), "model , model , model small, model small, model large"; got != want || asked != 3 {
		t.Fatalf("it said %q, and was asked %d times", got, asked)
	}
}

// A text that a harness does not take is over, with the reason, and nobody waits until it is read.
func TestATextThatIsNotTaken(t *testing.T) {
	t.Parallel()
	r := start(t, &stubborn{sends: func(_ context.Context, order string) error {
		if order == "turn:1" {
			return errors.New("no room for tok-0123456789")
		}
		return nil
	}})
	r.start(r.p, &Opening{File: true, Given: doors.Given{Values: map[string]string{"TOKEN": "tok-0123456789"}}})
	r.send(r.p, "turn:1", say("never"))
	if got := r.did("turn:1").Err; got != "no room for [redacted TOKEN]" {
		t.Errorf("it failed with %q", got)
	}
	r.send(r.p, "turn:2", say("two"))
	r.ended(1)
	if r.another(); len(r.now.Unread) > 0 {
		t.Errorf("not read: %q", r.now.Unread)
	}
}

// A program is in the middle of something once it is given a text: not every harness says when it begins with it.
func TestATextBeginsATurn(t *testing.T) {
	t.Parallel()
	holds, lets := make(chan struct{}), make(chan struct{})
	r := start(t, &stubborn{sends: func(context.Context, string) error { close(holds); <-lets; return nil }})
	r.start(r.p, nil)
	r.did("start:" + r.p)
	before := r.program().whole()
	r.send(r.p, "turn:1", say("one"))
	<-holds
	during := r.program().whole()
	close(lets)
	r.ended(1)
	if after := r.program().whole(); before || !during || after {
		t.Errorf("it is in the middle of something: before %v, with the text %v, after the turn %v", before, during, after)
	}
}

// Whatever still comes of a program that is over is in no record.
func TestNothingComesAfterItsEnd(t *testing.T) {
	t.Parallel()
	holds, lets, comes := make(chan struct{}), make(chan struct{}), make(chan struct{})
	r := start(t, &stubborn{sends: func(context.Context, string) error {
		close(holds)
		<-lets
		defer close(comes)
		return errors.New("broken pipe")
	}})
	r.start(r.p, nil)
	r.did("start:" + r.p)
	asks, enough := context.WithCancel(t.Context())
	go r.program().Allow(asks, &pb.Approval{Detail: "make test"})
	r.until("a question", func(rec *agent.Record) bool { return rec.Ask != "" })
	r.send(r.p, "turn:1", say("never"))
	<-holds
	r.kill()
	r.gone(r.p)
	close(lets)
	<-comes
	enough()
	time.Sleep(50 * time.Millisecond)
	r.another()
	if !r.records[len(r.records)-1].Ended || len(r.now.Waits)+len(r.now.Unread) > 0 {
		t.Fatalf("%s\nstill waits: %q, not read: %q", r, r.now.Waits, r.now.Unread)
	}
}

// Only a turn that was interrupted ends as one, whatever the harness calls that.
func TestAnErrorIsOne(t *testing.T) {
	t.Parallel()
	r := start(t, fake{})
	r.start(r.p, nil)
	r.send(r.p, "turn:1", step{Do: "end", Text: "error"})
	r.ended(1)
	r.send(r.p, "turn:2", say("two"), step{Do: "sleep", Ms: 60_000})
	cut := r.order(agent.Interrupt, "cut:1")
	cut.Heard = r.says("two").N
	r.l.Order(cut, nil)
	r.ended(2)
	r.send(r.p, "turn:3", step{Do: "end", Text: "error"})
	r.ended(3)
	var ends []string
	for k := range r.records {
		if e := r.records[k].Event.GetTurnEnd(); e != nil {
			ends = append(ends, e.Reason)
		}
	}
	if !slices.Equal(ends, []string{"error", "interrupted", "error"}) {
		t.Fatalf("they end %q", ends)
	}
	if r.another(); len(r.now.Unread) > 0 {
		t.Errorf("not read: %q", r.now.Unread)
	}
}

// A harness that does not say when it reads something has read it when it was given.
func TestAHarnessThatDoesNotSayWhatItReads(t *testing.T) {
	t.Parallel()
	r := start(t, deafFake{})
	r.start(r.p, nil)
	r.send(r.p, "turn:1", say("one"), step{Do: "sleep", Ms: 50})
	r.did("turn:1")
	d := connect(t, r.b, 0)
	for d.now == nil {
		d.next()
	}
	if len(d.now.Unread) > 0 {
		t.Fatalf("not read: %q", d.now.Unread)
	}
}

func TestAProgramIsStartedAsItsOrderSays(t *testing.T) {
	t.Parallel()
	specs := make(chan harness.Spec, 1)
	r := start(t, adapters{begins: func(_ context.Context, s harness.Spec) error { specs <- s; return nil }})
	o := r.order(agent.Start, "start:"+r.p)
	o.Model, o.Session = "small", "s0"
	op := &Opening{
		Self: "/bin/daemon", Binary: "/bin/harness", Cwd: t.TempDir(), Home: "/home/x", Brief: "the brief", Tools: []string{},
		Env: map[string]string{"WORD": "x", "GIT_TERMINAL_PROMPT": "1"}, Timeout: time.Minute, Computer: true,
	}
	r.l.Order(o, op)
	s := <-specs
	got := []any{s.Binary, s.Cwd, s.Model, s.Resume, s.SystemPrompt, s.HomeDir, s.AllowedTools, s.Timeout, s.Env["WORD"], s.Env["GIT_TERMINAL_PROMPT"], s.MCP.Command}
	want := []any{op.Binary, op.Cwd, "small", "s0", op.Brief, op.Home, []string{}, time.Minute, "x", "1", op.Self}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("it is started with\n%#v\nand not\n%#v", got, want)
	}
	if !slices.Contains(s.MCP.Args, "--computer") {
		t.Errorf("without the computer's tools: %q", s.MCP.Args)
	}
}

// What connections give while a program still starts reaches it too, and a daemon hears when that did not work.
func TestALetWhileItStarts(t *testing.T) {
	t.Parallel()
	begun, on := make(chan struct{}), make(chan struct{})
	r := &rig{t: t}
	r.begin(nil, func(k *keeper) {
		k.get = func(string) (harness.Adapter, error) { close(begun); <-on; return fake{}, nil }
	})
	r.daemon = connect(t, r.b, 0)
	r.start(r.p, &Opening{File: true, Given: doors.Given{Values: map[string]string{"TOKEN": "tok-0123456789"}}})
	<-begun
	r.l.Let(doors.Given{Values: map[string]string{"TOKEN": "tok-9876543210"}})
	soon(t, "the values", func() bool {
		r.k.mu.Lock()
		defer r.k.mu.Unlock()
		return r.k.program.given != nil
	})
	close(on)
	r.send(r.p, "turn:1", say("tok-9876543210"))
	r.ended(1)
	if got := r.said()[0]; got != "[redacted TOKEN]" {
		t.Errorf("it said %q", got)
	}
	r.l.Let(doors.Given{Values: map[string]string{"no name": "x"}})
	for r.trouble == "" {
		r.next()
	}
}
