package agent

import (
	"fmt"
	"slices"

	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
)

// bench is one agent whose keeper and project side do only what a test says, step by step.
type bench struct {
	t      rapid.TB
	a      *Agent
	d      *disk
	opt    Options
	now    int64
	stays  int
	boxes  int
	rec    uint64
	wants  bool    // a box
	orders []Order // that nobody carried out yet
	calls  []Call
	files  []string // the talks that were kept in a file
	way    []parcel // lines on their way to the project side
	left   int      // how often it was told that the stay is over
}

type parcel struct {
	after uint64
	lines []Line
}

func newBench(t rapid.TB, harness string) *bench {
	b := &bench{t: t, d: &disk{}}
	b.opt = Options{
		Limits: Usual, Boot: "boot1", Now: func() int64 { return b.now }, Room: Room, Script: harness == "script",
		Reads: func(harness string) bool { return harness == "claude-code" },
		File:  func(talk string) string { b.files = append(b.files, talk); return "/kept/talk.md" },
	}
	b.stay("A", harness)
	return b
}

func (b *bench) Prepare(*State)                  { b.wants = true }
func (b *bench) Order(o Order)                   { b.orders = append(b.orders, o) }
func (b *bench) Call(c Call)                     { b.calls = append(b.calls, c) }
func (b *bench) Ship(after uint64, lines []Line) { b.way = append(b.way, parcel{after, lines}) }
func (b *bench) Usage(after uint64, _ *pb.Usage) { b.way = append(b.way, parcel{after: after}) }
func (b *bench) Left(*State)                     { b.left++ }

func (b *bench) must(err error) {
	b.t.Helper()
	if err != nil {
		b.t.Fatal(err)
	}
}

// stay places the agent, with everything that was written so far, or with what the project side has from another computer.
func (b *bench) stay(computer, harness string, theirs ...Line) {
	b.t.Helper()
	b.stays++
	if b.orders, b.wants = nil, false; theirs == nil {
		b.d.stored = uint64(len(b.d.lines))
	}
	p := b.past(slices.Concat(b.d.lines[:b.d.stored], theirs))
	a, err := Begin(b.d, b, &b.opt, &Stay{ID: fmt.Sprintf("st%d", b.stays), Computer: computer, Harness: harness}, p)
	b.must(err)
	b.a = a
}

func (b *bench) past(has []Line) *Past {
	b.t.Helper()
	p, err := past(b.d, has)
	b.must(err)
	return p
}

// load is another daemon that reads the journal. It does not know yet what is left of the box.
func (b *bench) load() {
	b.t.Helper()
	a, err := Load(b.d, b, &b.opt)
	b.must(err)
	b.a, b.orders = a, nil
}

func (b *bench) say(items ...Item) {
	b.t.Helper()
	b.must(b.a.Take(items...))
}

func person(id, text string) Item { return Item{ID: id, From: Human, Text: text} }

// ready makes the box that is wanted, if one is.
func (b *bench) ready() {
	b.t.Helper()
	if b.wants {
		b.wants = false
		b.boxes++
		b.rec = 0
		b.must(b.a.Ready(fmt.Sprintf("box%d", b.boxes), ""))
	}
}

// next is the order that the keeper has now. An answer to a call is only looked at when it is asked for.
func (b *bench) next(do Verb) Order {
	b.t.Helper()
	b.ready()
	for do != Reply && len(b.orders) > 0 && b.orders[0].Do == Reply {
		b.orders = b.orders[1:]
	}
	if len(b.orders) == 0 {
		b.t.Fatalf("nothing is ordered, and not %s: %+v", do, Next(b.a.s, &b.a.v))
	}
	o := b.orders[0]
	if b.orders = b.orders[1:]; o.Do != do {
		b.t.Fatalf("the order is %s %s, not %s", o.Do, o.ID, do)
	}
	return o
}

// hear is what happens in the box now.
func (b *bench) hear(records ...Record) {
	b.t.Helper()
	for k := range records {
		b.rec++
		r := &records[k]
		r.N, r.Ms, r.Program = b.rec, b.now, b.a.s.Program.ID
	}
	b.must(b.a.Heard(b.a.box, records...))
}

func state(s string) Record {
	return Record{Event: &pb.StreamEvent{Id: "state", Body: &pb.StreamEvent_SessionState{SessionState: &pb.SessionState{State: s}}}}
}

func says(id, text string) Record {
	return Record{Event: &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text}}}}
}

func runs(id, status, args, output string) Record {
	return Record{Event: &pb.StreamEvent{Id: id, Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{
		Status: status, Output: output, Tool: &pb.ToolInfo{Native: "Bash", Title: "Bash", InputJson: args},
	}}}}
}

func ends(reason string, tokens int64) Record {
	return Record{Event: &pb.StreamEvent{Id: "turn", Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason, OutputTokens: tokens}}}}
}

func over(why string) Record { return Record{Ended: true, Err: why} }

// up starts a program.
func (b *bench) up() {
	b.t.Helper()
	b.hear(Record{Did: b.next(Start).ID}, Record{Session: "session-" + b.a.s.Harness})
}

// given is a turn that the program takes, and what it is told.
func (b *bench) given() string {
	b.t.Helper()
	if !b.a.s.Program.Open || !b.a.s.Program.Up {
		b.up()
	}
	o := b.next(Send)
	b.hear(state("running"))
	if b.a.s.Harness == "claude-code" {
		b.hear(Record{Took: o.ID})
	}
	return o.Text
}

// wait lets time go by until something is ordered or the stay is over, and says how long that took. It gives up after
// most milliseconds.
func (b *bench) wait(most int64) (ms int64) {
	b.t.Helper()
	const beat = 500
	for ; ms < most && len(b.orders) == 0 && b.a.s.Left == "" && !b.wants; ms += beat {
		b.now += beat
		b.must(b.a.Tick(beat))
	}
	return ms
}

// taken are the items of the last turn that was given.
func (b *bench) taken() []string {
	for k := len(b.d.lines) - 1; k >= 0; k-- {
		if l := b.d.lines[k]; l.Kind == KindTurn && !l.Own {
			return l.Takes
		}
	}
	return nil
}
