package agents

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/harness/harnesstest"
)

// never is when a thing that should come has not come on the slowest machine either.
const never = time.Minute

// wait is a step of a program that is over once the story lets it go on.
func (y *story) wait(name string) step { return harnesstest.Wait(y.thread.Id + name) }

func (y *story) goOn(name string) { harnesstest.Go(y.thread.Id + name) }

// until waits for a word of the agent.
func (y *story) until(word string) {
	y.t.Helper()
	for end := time.Now().Add(never); !strings.Contains(y.text(), word); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			y.t.Fatalf("%q is never said in\n%s", word, y)
		}
	}
}

// eventually waits for something that comes soon.
func eventually(t *testing.T, what string, is func() bool) {
	t.Helper()
	for end := time.Now().Add(never); !is(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("not %s", what)
		}
	}
}

// says is a word that a program has said, whoever heard it.
func (y *story) says(word string) func() bool {
	return func() bool {
		y.mu.Lock()
		defer y.mu.Unlock()
		for _, said := range y.said {
			if slices.Contains(said, word) {
				return true
			}
		}
		return false
	}
}

// received: a line shows everything that was said to the agent.
func (y *story) received() bool {
	y.mu.Lock()
	defer y.mu.Unlock()
	return len(y.mail) == 0
}

// rests: the agent has said a word, and its program has nothing more to say.
func (y *story) rests(word string) func() bool {
	return func() bool {
		y.mu.Lock()
		defer y.mu.Unlock()
		words, _ := y.words()
		return slices.Contains(words, word) && y.lines[len(y.lines)-1].Event.GetSessionState().GetState() == "idle"
	}
}

// kinds is how many lines of a kind there are.
func (y *story) kinds(kind agent.Kind) (n int) {
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, l := range y.lines {
		if agentLine(l).Kind == kind {
			n++
		}
	}
	return n
}

// count is how often the project side was asked for something.
func (y *story) count(what string) int {
	y.mu.Lock()
	defer y.mu.Unlock()
	return len(slices.DeleteFunc(slices.Clone(y.heard), func(h string) bool { return h != what }))
}

func (y *story) first(before func(req *pb.Request) error) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.before = before
}

// ran: its last program has said something.
func (y *story) ran() bool {
	_, by := y.words()
	for _, w := range slices.Backward(y.lines) {
		if l := agentLine(w); l.Kind == agent.KindOpen {
			return l.Stay == y.runs[len(y.runs)-1] && len(by[l.Program]) > 0
		}
	}
	return false
}

// String is the journal as the project side has it, a line for each.
func (y *story) String() string {
	var b strings.Builder
	for _, w := range y.lines {
		l := agentLine(w)
		what := string(l.Kind)
		switch ev := w.Event; {
		case ev.GetAgentMessage() != nil:
			what += " says " + ev.GetAgentMessage().Text
		case ev.GetTurnEnd() != nil:
			what += " ends " + ev.GetTurnEnd().Reason
		case ev.GetSessionState() != nil:
			what += " is " + ev.GetSessionState().State
		}
		item := ""
		if l.Item != nil {
			item = l.Item.ID
		}
		fmt.Fprintf(&b, "%3d %s %s %s%s %v %s %s %v\n", w.N, w.Run, l.Program, item, what, l.Takes, l.Outcome, l.Text, w.More)
	}
	return b.String()
}
