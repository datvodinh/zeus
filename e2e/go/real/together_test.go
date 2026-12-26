package real

import (
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// Two agents of each program are at a command at once, on two computers, and all that is around them goes away and comes
// back: none of the commands notices. Then each thread goes on with another program in the middle of a command, comes
// back, and changes its model, and in the end one of the two computers is gone. Whoever goes on knows what was said and done.
func TestManyAgentsAtOnce(t *testing.T) {
	l := open(t, 20*time.Second, `{"rules":[]}`)
	kit.SaveSettings(l.app, func(st *pb.Settings) { st.MaxParallelPerSubscription = 8 })
	far := l.computer("far", "computer", stack.MachineOpts{Daemon: l.old})
	line := far.Behind(l.b)
	for range 2 {
		for _, a := range l.agents {
			l.starts(a, "code", begins)
		}
	}
	of := func(i int) agent { return l.agents[i%len(l.agents)] }
	for i, th := range l.threads {
		th.says(of(i).harness + " begins")
	}
	for i, c := range l.together("while all around it went away", func() {
		l.kill(l.box)
		l.crash()
		l.kill(l.home)
		line.Shut()
		time.Sleep(8 * time.Second)
		line.Open()
		l.note("the line of far was away for eight seconds")
		l.kill(far)
		l.cut(l.home)
	}) {
		if wrote := l.threads[i].wrote(c); wrote != c.whole() {
			t.Errorf("the command of thread %d wrote %q", i+1, wrote)
		}
	}
	l.together("on another program in the middle of it", func() {
		for i, th := range l.threads {
			th.picks(of(i + 1))
		}
	})
	l.know("on the other program")
	for i, th := range l.threads {
		th.picks(of(i))
	}
	l.know("back on the first")
	for i, th := range l.threads {
		th.picks(agent{harness: of(i).harness, model: of(i).other})
	}
	l.know("on another model")
	time.Sleep(3 * time.Second) // their folders are saved a moment after the turn's end
	l.box.PowerCut()
	l.note("box is gone for good")
	l.know("on the computer that is left")
	for _, th := range l.threads {
		if at := th.at(); at != far {
			t.Errorf("thread %d ran on %s in the end", th.no, at.Name)
		}
	}
}

// Agents of different programs ask each other, and their daemon restarts while one of them waits for the answer.
func TestAgentsAskEachOther(t *testing.T) {
	l := open(t, time.Minute, `{"rules":[]}`)
	for i, a := range l.agents {
		b := l.agents[(i+1)%len(l.agents)]
		knows := l.starts(b, "code", check+"Keep the word HERON in mind. When another session asks you for your word, first run this one shell command in the foreground: sleep 15. Then reply to that session with the word. For now, say only: noted")
		knows.says(b.harness + " begins")
		asks := l.starts(a, "code", check+"Ask the session "+knows.id+" for its word with sessions_send, mode ask, wait_s 120. Then say in one short line what it replied.")
		stack.Eventually(t, 2*time.Minute, "the question arrives", knows.busy)
		time.Sleep(3 * time.Second)
		l.restart(l.box)
		asks.says(a.harness+" asked "+b.harness, "HERON")
	}
}

// step is the last one that its agent took with a tool.
func (th *thread) step(tool string) (last *pb.ToolCall) {
	f := kit.Fold(th.app.Events("thread:" + th.id))
	for _, k := range f.Order {
		if tc := f.Items[k].GetToolCall(); tc != nil && strings.HasSuffix(tc.Tool.GetNative(), tool) {
			last = tc
		}
	}
	return last
}

// An agent at a screen: its daemon restarts between two steps and it finds the screen as it left it. After a power cut the
// screen is a new one, and it can see that.
func TestAnAgentAtAScreen(t *testing.T) {
	l := open(t, time.Minute, `{"rules":[]}`)
	for _, a := range l.agents {
		th := l.starts(a, "computer", check+"You have a screen that was made for it. With your computer tools: click into the white text box, type exactly PELICAN, take a new screenshot, and then say in one short line what the text box shows.")
		stack.Eventually(t, 3*time.Minute, "it typed", func() bool { return th.step("computer_type").GetStatus() == "completed" })
		l.restart(l.box)
		th.says(a.harness+" over a restart", "PELICAN")
		th.asks("Type exactly HERON right behind it, take a new screenshot and say in one short line what the text box shows now.")
		th.says(a.harness+" on the same screen", "PELICANHERON")
		l.cut(l.box)
		th.asks("The computer had a power cut. Take a new screenshot, type exactly OSPREY into the text box, take another one, and say in one short line what the text box shows now.")
		th.says(a.harness+" after a power cut", "OSPREY")
	}
}
