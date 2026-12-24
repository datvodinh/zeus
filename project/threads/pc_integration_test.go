//go:build integration

package threads_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"

	"example.com/app/shared/common/wire"
	"example.com/app/shared/computers"
	pb "example.com/app/shared/gen/protocolv1"
)

// pc is a computer on the durable core as the project side sees one: its daemon takes what it is sent, and the agent on
// it writes lines. Nothing happens by itself, a test says each step.
type pc struct {
	w    *world
	id   string
	fail func(format string, args ...any)
	d    *computers.Machine // nil while it is away
	l    *link
	read int // of what it was sent

	log    []*pb.AgentLine // the agent's journal as it is here
	stored int             // how far the project side has it, as far as this computer knows
	run    string          // the last stay it was given
	// The project side knows that the run is here, the stay is over, and the project side knows that.
	accepted, left, finished bool
	// why the stay could not begin.
	broken string
}

// mind is what a journal says of its agent. The body of each line here is a word or two for that.
type mind struct {
	known               map[string]bool
	wait, open          []string // what no turn took, and what one took that did not come to its end
	turn, rest, limited bool     // rest: it waits until somebody says something
	begun, broken       bool     // the last stay had a turn, or could not begin
}

func (c *pc) mind() *mind {
	m := &mind{known: map[string]bool{}}
	for _, l := range c.log {
		switch what, how, _ := strings.Cut(string(l.Body), " "); what {
		case "stay":
			m.rest, m.limited, m.begun, m.broken = false, false, false, false
		case "broken":
			m.broken = true
		case "item":
			m.known[l.Got] = true
			if how == "" || how == "go on" {
				m.wait = append(m.wait, l.Got)
			} else if how == "settle" || how == "stop" && !m.turn {
				m.wait = nil
			}
		case "turn":
			m.turn, m.rest, m.begun, m.open, m.wait = true, false, true, append(m.open, m.wait...), nil
		case "end":
			m.turn, m.rest, m.limited = false, how == "failed", how == "limited"
			if how == "done" || how == "stopped" {
				m.open = nil
			}
		}
	}
	return m
}

// some says that there is something to do, also when the stay that was to do it could not begin.
func (m *mind) some() bool {
	return !m.limited && (m.turn || len(m.wait) > 0 || len(m.open) > 0 && !m.rest)
}

func (c *pc) write(l *pb.AgentLine) *pb.AgentLine {
	l.N, l.Run = uint64(len(c.log))+1, c.run
	if l.Event != nil {
		l.Event.Id = fmt.Sprintf("e%d", l.N)
	}
	c.log = append(c.log, l)
	l.More = c.mind().some()
	return l
}

// end ends the turn that runs, or drops what the next one was about to do.
func (c *pc) end(how string) {
	reason := map[string]string{"done": "completed", "stopped": "interrupted", "failed": "error", "limited": "limited"}[how]
	l := c.write(&pb.AgentLine{
		Body: []byte("end " + how), Over: &pb.AgentTurnOver{},
		Event: &pb.StreamEvent{Body: &pb.StreamEvent_TurnEnd{TurnEnd: &pb.TurnEnd{Reason: reason}}},
	})
	if reason == "" {
		l.Event = nil // a turn that came to nothing is given once more, and the apps do not hear of it
	}
}

// say is a word of the agent, in a turn that begins with it if there is none.
func (c *pc) say(text string) {
	if !c.mind().turn {
		c.write(&pb.AgentLine{Body: []byte("turn")})
	}
	c.write(&pb.AgentLine{Body: []byte("said"), Event: &pb.StreamEvent{Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: text}}}})
}

// step is a tool call from its start to its end.
func (c *pc) step() {
	for _, status := range []string{"in_progress", "completed"} {
		l := c.write(&pb.AgentLine{Body: []byte("step"), Event: &pb.StreamEvent{Body: &pb.StreamEvent_ToolCall{ToolCall: &pb.ToolCall{
			Tool: &pb.ToolInfo{Category: "execute", Title: "Look around", Native: "Bash"}, Status: status,
		}}}})
		if status == "completed" {
			l.Event.Id = c.log[l.N-2].Event.Id
		}
	}
}

func (c *pc) take(items []*pb.AgentItem) {
	for _, i := range items {
		m := c.mind()
		if c.left || m.known[i.Id] {
			continue
		}
		busy := m.turn || len(m.open)+len(m.wait) > 0
		c.write(&pb.AgentLine{Got: i.Id, Body: []byte(strings.TrimSpace("item " + i.Do))})
		if i.Now && m.turn || busy && (i.Do == "stop" || i.Do == "settle") {
			c.end("stopped")
		}
	}
}

// hear has its daemon take the next thing that it was sent.
func (c *pc) hear() bool {
	evs := c.l.events()
	if c.d == nil || c.read == len(evs) {
		return false
	}
	ev := evs[c.read]
	c.read++
	switch {
	case ev.GetRunAssigned() != nil:
		c.assigned(ev.GetRunAssigned())
	case ev.GetRunInput() != nil && ev.GetRunInput().Run == c.run:
		c.take(ev.GetRunInput().Items)
	case ev.GetRunCancel() != nil && ev.GetRunCancel().Run == c.run:
		c.leave("")
	}
	return true
}

// leave ends the stay. A turn that runs goes on in the next one. why is for one that could not begin.
func (c *pc) leave(why string) {
	if c.run == "" || c.left {
		return
	}
	what := "left"
	if why != "" {
		what = "broken"
	}
	c.write(&pb.AgentLine{Body: []byte(what)})
	c.left, c.broken = true, why
}

// assigned begins a stay, after the lines that the project side has and this computer does not.
func (c *pc) assigned(a *pb.RunAssigned) {
	if a.Agent == nil {
		c.fail("%s was given %v without its agent's journal", c.id, a)
	}
	if a.Run.Id == c.run {
		c.take(a.Agent.Items)
		return
	}
	c.leave("")
	after := c.stored
	if int(a.Agent.Lines) < after {
		after = 0
	}
	theirs, here := c.fetch(a.Run.Id, after)
	if !here {
		return // another computer has it by now
	}
	if after+len(theirs) != int(a.Agent.Lines) {
		c.fail("%s was told of %d lines and got %d", c.id, a.Agent.Lines, after+len(theirs))
	}
	same := after
	for same < min(len(c.log), after+len(theirs)) && proto.Equal(c.log[same], theirs[same-after]) {
		same++
	}
	if news := theirs[same-after:]; len(news) > 0 {
		c.log = append(c.log[:same:same], news...)
	}
	c.stored, c.run, c.accepted, c.left, c.finished, c.broken = after+len(theirs), a.Run.Id, false, false, false, ""
	c.write(&pb.AgentLine{Body: []byte("stay")})
	c.take(a.Agent.Items)
}

func (c *pc) fetch(run string, after int) (lines []*pb.AgentLine, here bool) {
	for more := true; more; {
		page, err := c.w.side.Hub.JournalGet(c.w.ctx, c.d, &pb.JournalGet{Run: run, After: uint64(after + len(lines))})
		if isCode(err, "conflict") {
			return nil, false
		} else if err != nil {
			c.fail("get the journal: %v", err)
		}
		lines, more = append(lines, page.Lines...), page.More
	}
	return lines, true
}

// post sends the next lines, and what else the project side has to know of the stay. Unless it is heard the answer got
// lost on the way, so this computer sends all of it again.
func (c *pc) post(most int, heard bool) {
	if c.d == nil || c.run == "" || c.finished {
		return
	}
	hub, ctx := c.w.side.Hub, c.w.ctx
	if !c.accepted {
		// The project side ended it before it heard that it began. What it wrote is still the agent's.
		if err := hub.RunAccepted(ctx, c.d, &pb.RunAccept{Run: c.run, NativeSession: "native"}); isCode(err, "conflict") {
			c.leave("")
		} else if err != nil {
			c.fail("accept: %v", err)
		}
		c.accepted = heard
	}
	var lines []*pb.AgentLine
	for _, l := range c.log[c.stored:min(len(c.log), c.stored+most)] {
		lines = append(lines, proto.CloneOf(l))
	}
	ack, err := hub.RunLines(ctx, c.d, &pb.RunLines{Run: c.run, After: uint64(c.stored), Lines: lines})
	switch {
	case isCode(err, "conflict"):
		c.leave("")
		c.finished = true
		return
	case err != nil:
		c.fail("lines: %v", err)
	case !heard:
		return
	}
	c.stored = int(ack.Upto)
	if c.take(ack.Items); c.left && c.stored == len(c.log) {
		f := &pb.RunFinish{Run: c.run, State: "finished", NativeSession: "native"}
		if c.broken != "" {
			f.State, f.Error = "failed", c.broken
		}
		if err := hub.RunFinished(ctx, c.d, f); err != nil {
			c.fail("finish: %v", err)
		}
		c.finished = true
	}
}

func isCode(err error, code string) bool {
	var we *wire.Error
	return errors.As(err, &we) && we.Code == code
}

// beat is a heartbeat: it says which run is here.
func (c *pc) beat() {
	if c.d == nil {
		return
	}
	var runs []string
	if c.run != "" && !c.finished {
		runs = []string{c.run}
	}
	c.w.side.Hub.ReconcileRuns(c.w.ctx, c.d, runs)
}

// away drops its connection. What was on its way to it is lost.
func (c *pc) away() {
	if c.d != nil {
		c.w.online.Remove(c.d)
		c.d = nil
	}
}

func (c *pc) back() {
	if c.d == nil {
		c.d, c.l = c.w.connect(c.id)
		c.read = 0
		c.w.side.MachineOnline(c.w.ctx, c.d)
	}
}

// durably is an approved, connected computer whose agents have a journal.
func (w *world) durably(id string) *pc {
	w.machine(id, computers.Facts{Harnesses: []string{"claude-code", "codex"}, Agents: true})
	c := &pc{w: w, id: id, fail: w.t.Fatalf}
	c.back()
	return c
}

// calm lets everything come to its end: every computer is there, hears all, does its work and says so.
func (w *world) calm(cs ...*pc) {
	w.t.Helper()
	was := func() string {
		var b strings.Builder
		for _, c := range cs {
			fmt.Fprint(&b, c.run, " ", c.finished, " ", len(c.log), " ", c.stored, " ", len(c.l.events()), ";")
		}
		return b.String()
	}
	for still, round := 0, 0; still < 3; round++ {
		if round == 60 {
			cs[0].fail("it never comes to an end: %s", was())
		}
		before := was()
		for _, c := range cs {
			c.back()
			for c.hear() {
			}
			for !c.left && c.run != "" && c.mind().some() {
				c.say("I am at it.")
				c.end("done")
			}
			c.post(1000, true)
			c.beat()
		}
		w.side.Hub.ReplacePaused(w.ctx)
		if still++; was() != before || slices.ContainsFunc(cs, func(c *pc) bool { return c.read < len(c.l.events()) }) {
			still = 0
		}
	}
}
