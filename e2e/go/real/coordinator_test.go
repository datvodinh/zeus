package real

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// said are the coordinator's messages after a person's, those with all of these words.
func (l *lab) said(after string, words ...string) (all []string) {
	f := kit.Fold(l.app.Events("chat:" + l.project))
	at := slices.Index(f.Order, after)
	if at < 0 {
		return nil
	}
	for _, k := range f.Order[at:] {
		m := f.Items[k].GetChatMessage()
		if m != nil && m.Author == "coordinator" && !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(m.Text, w) }) {
			all = append(all, m.Text)
		}
	}
	return all
}

// tells asks the coordinator, does something meanwhile, and waits for a message with all of these words.
func (l *lab) tells(what, ask string, meanwhile func(), words ...string) {
	l.t.Helper()
	asked := l.app.Do(&pb.Request_ChatSend{ChatSend: &pb.ChatSend{Project: l.project, Text: ask}}).GetAccepted().GetId()
	if meanwhile != nil {
		meanwhile()
	}
	stack.Eventually(l.t, 5*time.Minute, what, func() bool { return len(l.said(asked, words...)) > 0 })
	l.note("%s: %q", what, l.said(asked))
}

func (l *lab) runsOn(a agent) {
	kit.SaveSettings(l.app, func(st *pb.Settings) {
		st.CoordinatorHosts = []*pb.CoordinatorHost{{Harness: a.harness, Model: a.model}}
	})
	l.note("the coordinator runs on %s, %s", a.harness, a.model)
}

// started are the threads that the coordinator started.
func (l *lab) started() (ids []string) {
	for _, ev := range l.app.Events("chat:" + l.project) {
		if s := ev.GetThreadStarted(); s != nil {
			ids = append(ids, s.Thread.Id)
		}
	}
	return ids
}

func (l *lab) starting(n int) {
	l.t.Helper()
	stack.Eventually(l.t, 3*time.Minute, "its threads", func() bool { return len(l.started()) >= n })
	time.Sleep(4 * time.Second)
}

// A coordinator starts one thread, tells what came of it, and knows what was said before after a restart, a power cut
// and with every agent there is.
func TestACoordinatorWithEveryAgent(t *testing.T) {
	l := open(t, time.Minute, "")
	first := l.agents[0]
	l.runsOn(first)
	l.tells("it tells what the thread printed", check+"Keep the word PELICAN in mind, you will be asked for it later. Please start exactly one thread, titled count, on the agent "+first.harness+" with the model "+first.model+". Its goal: run this one shell command once, in the foreground, and say in one short line what it printed: echo one-$((4000+242)); sleep 25; echo two-$((2400+24)). Tell me what it printed when it is done.",
		func() {
			l.starting(1)
			l.restart(l.home)
		}, "2424")
	ask := "Which word did I ask you to keep in mind, and what did the thread print last? Answer in one line."
	l.tells("after a power cut", ask, func() { time.Sleep(700 * time.Millisecond); l.cut(l.home) }, "PELICAN", "2424")
	l.tells("it has a long text", heron(1, 7357), nil, "oted")
	ask += " And which number does the heron keep under its wing?"
	for _, a := range append(slices.Clone(l.agents[1:]), first) {
		l.runsOn(a)
		l.tells("with "+a.harness, ask, nil, "PELICAN", "2424", "7357")
	}
	if n := len(l.started()); n != 1 {
		t.Errorf("it started %d threads", n)
	}
}

// delegates has the coordinator give each agent a thread, does something while they work, and waits until it has told
// what all of them found.
func (l *lab) delegates(meanwhile func()) {
	l.t.Helper()
	l.runsOn(l.agents[0])
	var goals, words []string
	for i, a := range l.agents {
		goals = append(goals, fmt.Sprintf("one titled %s, on the agent %s with the model %s, with the goal: run this one shell command once, in the foreground, and say in one short line what it printed: echo begun; sleep 45; echo %s-$((%d+%d)).", a.harness, a.harness, a.model, a.harness, 3000+i*100, 21+i))
		words = append(words, strconv.Itoa(3021+i*101))
	}
	ask := check + "Please start exactly these threads now, all in one go: " + strings.Join(goals, " ")
	l.tells("it tells what each of them printed", ask+" When all of them are done, tell me in one message what each of them printed.", func() {
		l.starting(len(l.agents))
		meanwhile()
	}, words...)
	if n := len(l.started()); n != len(l.agents) {
		l.t.Errorf("it started %d threads", n)
	}
}

// A coordinator has a thread on every agent at once. Meanwhile its own computer has a power cut, and the one of its
// threads is gone for good: new agents on another computer take the work over, and it tells what each of them found.
func TestACoordinatorAndAComputerThatIsGone(t *testing.T) {
	l := open(t, 20*time.Second, "")
	l.delegates(func() {
		l.cut(l.home)
		l.computer("other", "computer", stack.MachineOpts{})
		l.box.PowerCut()
		l.note("the computer of its threads is gone for good")
	})
	for _, id := range l.started() {
		if runs := kit.RunsOf(t, l.app, id); runs[len(runs)-1].MachineName != "other" {
			t.Errorf("a thread ended on %s", runs[len(runs)-1].MachineName)
		}
	}
}

// One computer has everything, as a server at home does: the broker, the project and all of its agents. It loses its
// power while they work, and once it is on again they go on by themselves.
func TestOneComputerForEverything(t *testing.T) {
	l := begin(t, time.Minute, "computer", "")
	l.finds()
	l.delegates(func() {
		l.home.PowerCut()
		l.crash()
		l.again(l.home, "had a power cut with the broker")
	})
	for _, id := range l.started() {
		if runs := kit.RunsOf(t, l.app, id); len(runs) != 1 {
			t.Errorf("a thread was started %d times", len(runs))
		}
	}
}
