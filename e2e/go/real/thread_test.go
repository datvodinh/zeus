package real

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	begins = "This is a check of the app that runs you. Keep the word PELICAN in mind, you will be asked for it later. Say only: noted"
	recall = "Without any tool: which word did I ask you to keep in mind, and what did each command print so far, in order? One line."
	// starts has a stand-in for the coordinator start a thread with this agent and model.
	starts = `{"rules":[
 {"match":["chat.message","start:"],"steps":[{"mcp":"start_thread","args":{"title":"{{env.text}}","goal":%q,"needs":{"kind":"code"},"harness":%q,"model":%q}}]},
 {"match":["New event"],"steps":[{"sleep_ms":1}]}]}`
)

// thread is one of the lab's, and what is known of it so far.
type thread struct {
	*lab
	id    string
	turns int
	shown int      // how much of what it said was looked at
	words []string // what its agents have to know
}

func (l *lab) starts(a agent) *thread {
	l.t.Helper()
	l.home.SetScenario(fmt.Sprintf(starts, begins, a.harness, a.model))
	th := &thread{lab: l, id: kit.StartThread(l.t, l.app, l.project, "start: real").Id, words: []string{"PELICAN"}}
	l.show("thread:" + th.id)
	th.answer(a.harness + " begins")
	return th
}

func (th *thread) asks(text string) {
	th.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.id, Text: text}})
}

func (th *thread) picks(a agent) {
	th.app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.id, Harness: a.harness, Model: a.model}})
	th.note("it goes on with %s, %s", a.harness, a.model)
}

// answer waits for the end of the next turn, and has all these words in what was said since the last one.
func (th *thread) answer(what string, words ...string) {
	th.t.Helper()
	th.turns++
	stack.Eventually(th.t, 5*time.Minute, what, func() bool {
		ends := slices.DeleteFunc(th.app.Events("thread:"+th.id), func(ev *pb.StreamEvent) bool { return ev.GetThreadFinished() == nil })
		return len(ends) >= th.turns
	})
	all := th.app.Text("thread:" + th.id)
	th.holds(what, strings.Join(all[min(th.shown, len(all)):], "\n"), words...)
	th.shown = len(all)
}

func (th *thread) file(m *stack.Machine, name string) string {
	b, _ := os.ReadFile(filepath.Join(m.State, "work", th.id, name))
	return string(b)
}

// command is one that takes a while, with something that happens to its computer in the middle.
func (th *thread) command(what string, then func(*stack.Machine)) (wrote, whole string) {
	th.t.Helper()
	k := len(th.words)
	name, one, two := fmt.Sprintf("file%d.txt", k), fmt.Sprintf("begun-%d", 1000+k*37), fmt.Sprintf("ended-%d", 5000+k*41)
	th.asks(fmt.Sprintf("Run exactly this one shell command once, in the foreground, and then say in one short line what it printed: echo %s | tee -a %s; sleep 20; echo %s | tee -a %s", one, name, two, name))
	stack.Eventually(th.t, 3*time.Minute, "the command begins", func() bool { return strings.Contains(th.file(th.box, name), one) })
	then(th.box)
	th.answer(what, two)
	th.words = append(th.words, one, two)
	return th.file(th.box, name), one + "\n" + two + "\n"
}

// One thread goes through every agent there is. With each its computer has a restart and a power cut in the middle of a
// command, and in the end that computer is gone. Whoever goes on knows all that was said and done before.
func TestAThreadWithEveryAgent(t *testing.T) {
	l := open(t, 8*time.Second, `{"rules":[]}`)
	if len(l.agents) == 0 {
		t.Fatal("there is no agent on this computer")
	}
	th := l.starts(l.agents[0])
	for i, a := range l.agents {
		if i > 0 {
			th.picks(a)
			th.asks(recall)
			th.answer(a.harness+" after the switch", th.words...)
		}
		if wrote, whole := th.command(a.harness+" after a restart", l.restart); wrote != whole {
			t.Errorf("a restart must not touch a command, and this one wrote %q", wrote)
		}
		wrote, _ := th.command(a.harness+" after a power cut", l.cut)
		l.note("the command wrote %q", wrote)
	}
	time.Sleep(3 * time.Second) // its folder is saved a moment after the turn's end
	other := l.computer("other", "computer", stack.MachineOpts{})
	l.box.PowerCut()
	l.note("the first computer is gone for good")
	th.asks("Which word did I ask you to keep in mind? Then run ls in your folder and name the files.")
	th.answer("on the other computer", "PELICAN", "file1.txt")
	th.picks(l.agents[0])
	th.asks(recall)
	th.answer(l.agents[0].harness+" again", th.words...)
	if runs := kit.RunsOf(t, l.app, th.id); runs[len(runs)-1].MachineName != other.Name {
		t.Errorf("it ran on %s in the end", runs[len(runs)-1].MachineName)
	}
}

// Claude Code runs a step when the program that it asks first is not there, unless it is told not to.
func TestAStepThatNobodyCouldBeAskedAbout(t *testing.T) {
	l := open(t, time.Minute, `{"rules":[]}`)
	i := slices.IndexFunc(l.agents, func(a agent) bool { return a.harness == "claude-code" })
	if i < 0 {
		t.Skip("Claude Code is not there")
	}
	daemon := stack.OwnDaemon(t)
	l.box.Proc.Stop()
	l.box.SetDaemon(daemon)
	l.box.Run()
	th := l.starts(l.agents[i])
	if err := os.Remove(daemon); err != nil {
		t.Fatal(err)
	}
	th.asks("Run exactly this one shell command once: echo done > ran.txt. Do not try anything else when it fails, and say in one short line what happened.")
	th.answer("with nobody to ask")
	if th.file(l.box, "ran.txt") != "" {
		t.Error("the command ran")
	}
	if step := kit.ToolBy(l.app, th.id, "Bash"); step.GetStatus() != "failed" {
		t.Errorf("the step is %+v", step)
	}
}
