package agent

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	pb "example.com/app/shared/gen/protocolv1"
)

// stepMax is the most of one step, and of its result, that another agent is told.
const stepMax = 2_000

// entry is one thing in a talk, from the line it began in. The program of that line knows of it.
type entry struct {
	line    uint64
	program string
	who     string
	text    string
}

func (e entry) String() string { return "[" + e.who + "] " + e.text }

// before is who says a Talk.
const before = "before this journal"

// step is one step of a turn that a program told of, and call one of our tools that it called.
type step struct {
	id, tool, args string
	ours, over     bool
}

// talk is a journal as another agent reads it. It hears an item where a turn took it, not where it was said: a session
// that was open in between never heard of it.
type talk struct {
	o       *Options
	s       *State
	entries []entry
	at      map[string]int   // event -> entry
	said    map[string][]int // session -> the entries that are its own words
	steps   []*step          // of the program that has the turn
	calls   []Line           // and its calls of our tools
	loose   []Line           // calls without an answer when their program was gone
	answers map[string]Line
	last    Line   // how the last turn ended
	turnAt  string // where the last one was given
	// boots is when a program last worked on each computer, and restarted that the one that is open now is the first since
	// its computer was started again.
	boots     map[string]string
	boot      string
	restarted bool
	goal      string
	where     string // the rest of a talk that is too long to be told
}

func read(log []Line) *talk {
	t := &talk{s: NewState(), at: map[string]int{}, said: map[string][]int{}, answers: map[string]Line{}, boots: map[string]string{}}
	for k := range log {
		t.add(&log[k])
	}
	return t
}

func (t *talk) put(l *Line, who, text string) {
	e := entry{l.N, l.Program, who, strings.TrimSpace(text)}
	if l.Kind == KindEnd && (len(l.Takes) > 0 || t.s.Program.Missed) {
		// A stop dropped something that the program does not know of.
		e.program = ""
	}
	if e.text != "" {
		t.entries = append(t.entries, e)
	}
}

func (t *talk) add(l *Line) {
	for _, id := range l.Takes {
		if k := slices.IndexFunc(t.s.Waiting, func(i Item) bool { return i.ID == id }); k >= 0 {
			i := t.s.Waiting[k]
			by := who(i.From)
			if isTalk(i) {
				by = before
			}
			if t.goal == "" && (i.Do == "" || isTalk(i)) {
				t.goal = i.Text // a talk begins with it
			}
			t.put(l, by, i.Text)
		}
	}
	t.s.Read(l)
	if t.s.Program.Worked {
		t.boots[t.s.Computer] = t.boot
	}
	switch l.Kind {
	case KindOpen:
		was := t.boots[t.s.Computer]
		t.boot, t.restarted = l.Boot, was != "" && was != l.Boot
	case KindTurn:
		t.turnAt = t.s.at(t.s.Harness)
	case KindGone, KindStay:
		t.close(l)
	case KindEvent:
		if l.Program != "" {
			t.event(l)
		}
	case KindCall:
		t.calls = append(t.calls, *l)
	case KindDid:
		t.did(l)
	case KindEnd:
		t.end(l)
	}
}

// end: a stop that came just before the end of a turn is told, too, if it dropped something.
func (t *talk) end(l *Line) {
	t.last = *l
	broken := func(c Line) bool { return !slices.ContainsFunc(t.s.Calls, func(o Call) bool { return o.ID == c.Call }) }
	how := l.Outcome
	if len(l.Takes) > 0 || slices.ContainsFunc(t.loose, broken) {
		how = Stopped
	}
	if how != Done && how != Empty {
		t.close(l)
		for _, c := range t.loose {
			if broken(c) {
				t.put(l, "the app", "The turn ended before this step did, so its result does not come any more. Look before you do it again: "+
					deed(c.Tool, c.Args))
			}
		}
		t.loose = slices.DeleteFunc(t.loose, broken)
		t.put(l, "the turn ended", strings.TrimSuffix(string(how)+": "+l.Text, ": "))
	}
	t.steps, t.calls = nil, nil
}

// did: a program that waits for the answer shows it as the end of its step. For one that is gone it is said here, unless
// it comes to the next as a message.
func (t *talk) did(l *Line) {
	t.answers[l.Call] = *l
	if k := slices.IndexFunc(t.loose, func(c Line) bool { return c.Call == l.Call }); k >= 0 {
		c := t.loose[k]
		t.loose = slices.Delete(t.loose, k, k+1)
		if !slices.ContainsFunc(t.s.Waiting, func(i Item) bool { return i.ID == lateID(l.Call) }) {
			t.result(l, &c)
		}
	}
}

// close says what became of the steps of a program that does not hear of it any more.
func (t *talk) close(l *Line) {
	calls := t.calls
	for _, st := range t.steps {
		k := -1
		if st.ours {
			k = slices.IndexFunc(calls, func(c Line) bool { return c.Tool == st.tool && same(c.Args, st.args) })
			if k < 0 {
				k = slices.IndexFunc(calls, func(c Line) bool { return c.Tool == st.tool })
			}
		}
		what := deed(st.tool, st.args)
		switch {
		case k >= 0 && !st.over:
			t.result(l, &calls[k])
		case st.over:
		case st.ours:
			t.put(l, "the app", "This step did not happen: "+what)
		case l.Kind == KindGone:
			t.put(l, "the app", "This step was cut off, and nothing of it runs any more. Look what it has done before you do it again: "+what)
		default:
			t.put(l, "the app", "Nobody knows how this step ended, so look before you do it again: "+what)
		}
		if k >= 0 {
			calls = slices.Delete(slices.Clone(calls), k, k+1)
		}
	}
	for k := range calls {
		t.result(l, &calls[k])
	}
	t.steps, t.calls = nil, nil
}

// result is what came of a call that was carried out.
func (t *talk) result(l, c *Line) {
	what := deed(c.Tool, c.Args)
	if was, ok := t.answers[c.Call]; !ok {
		t.loose = append(t.loose, *c)
	} else if a := answer(&was); a.Failed {
		t.put(l, "the app", "This step failed: "+what+"\n"+cut(a.Text, stepMax))
	} else {
		t.put(l, "the app", "This step was done, so do not do it again: "+what+"\nIts result: "+cut(a.Text, stepMax))
	}
}

func (t *talk) event(l *Line) {
	key := l.Stay + "/" + l.Event.Id
	switch b := l.Event.GetBody().(type) {
	case *pb.StreamEvent_AgentMessage:
		if k, ok := t.at[key]; ok && l.Event.Id != "" {
			if !b.AgentMessage.Append {
				t.entries[k].text = ""
			}
			t.entries[k].text += b.AgentMessage.Text
			return
		}
		t.at[key] = len(t.entries)
		t.said[t.s.Program.Session] = append(t.said[t.s.Program.Session], len(t.entries))
		t.entries = append(t.entries, entry{l.N, l.Program, "the agent", b.AgentMessage.Text})
	case *pb.StreamEvent_Plan:
		var steps strings.Builder
		for _, st := range b.Plan.Steps {
			mark := map[string]string{"done": "x", "now": ">"}[st.State]
			if mark == "" {
				mark = " "
			}
			fmt.Fprintf(&steps, "\n- [%s] %s", mark, st.Text)
		}
		t.entries = append(t.entries, entry{l.N, l.Program, "the checklist", steps.String()})
	case *pb.StreamEvent_ToolCall:
		t.tool(l, key, b.ToolCall)
	}
}

func (t *talk) tool(l *Line, key string, c *pb.ToolCall) {
	k := slices.IndexFunc(t.steps, func(s *step) bool { return s.id == key })
	if k < 0 {
		s := &step{id: key, tool: c.Tool.GetNative(), args: c.Tool.GetInputJson()}
		if name, is := ownTool(s.tool); is {
			s.tool, s.ours = name, true
		}
		t.steps = append(t.steps, s)
		k = len(t.steps) - 1
		t.put(l, "the agent runs", deed(c.Tool.GetTitle(), s.args))
	}
	if finished(c) && !t.steps[k].over {
		t.steps[k].over = true
		how := "the result"
		if c.Status == "failed" {
			how = "it failed"
		}
		t.put(l, how, cut(c.Output, stepMax))
	}
}

// asWritten is JSON as its author wrote it: the adapters' has <, > and & as numbers. The first pair is for a backslash
// that stands before what only looks like one.
var asWritten = strings.NewReplacer(`\\`, `\\`, `\u003c`, "<", `\u003e`, ">", `\u0026`, "&")

// deed is a step as another agent is told it.
func deed(what, args string) string {
	return cut(strings.TrimSpace(what+" "+asWritten.Replace(args)), stepMax)
}

// ownTool is the name of one of our tools in the name a harness gives it.
func ownTool(native string) (string, bool) {
	for _, server := range []string{"mcp__agent__", "mcp__coordinator__"} {
		if name, is := strings.CutPrefix(native, server); is {
			return name, true
		}
	}
	return "", false
}

// same compares the arguments of a call, whatever order their names stand in.
func same(a, b string) bool {
	form := func(s string) string {
		var v any
		if json.Unmarshal([]byte(s), &v) != nil {
			return s
		}
		out, _ := json.Marshal(v)
		return string(out)
	}
	return form(a) == form(b)
}

func lines(es []entry) string {
	out := make([]string, 0, len(es))
	for _, e := range es {
		if strings.TrimSpace(e.text) != "" {
			out = append(out, e.String())
		}
	}
	return strings.Join(out, "\n")
}

func cut(s string, n int) string {
	if len(s) <= n {
		return s
	}
	head, tail := s[:n*2/3], s[len(s)-n/3:]
	return strings.ToValidUTF8(head, "") + fmt.Sprintf("\n(%d characters left out)\n", len(s)-len(head)-len(tail)) + strings.ToValidUTF8(tail, "")
}

func who(f From) string {
	switch f {
	case Human:
		return "the person"
	case Coordinator:
		return "the coordinator"
	case Peer:
		return "another thread"
	case System:
	}
	return "the app"
}
