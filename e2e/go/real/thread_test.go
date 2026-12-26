package real

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

const (
	check  = "This is a check of the app that runs you. "
	begins = check + "Keep the word PELICAN in mind, you will be asked for it later. For now, say only: noted"
	recall = "Without any tool: which word did I ask you to keep in mind, and what did every command print that I gave you since the beginning, from the first one on? One line."
)

// thread is one of the lab's, and what is known of it so far.
type thread struct {
	*lab
	id    string
	no    int
	shown int      // how much of what it said was looked at
	words []string // what its agents have to know
}

// starts opens a thread with this agent, on a computer or for code.
func (l *lab) starts(a agent, kind, goal string) *thread {
	l.t.Helper()
	th := &thread{lab: l, no: len(l.threads) + 1}
	th.id = l.app.Do(&pb.Request_ThreadSpawn{ThreadSpawn: &pb.ThreadSpawn{
		Project: l.project, Goal: goal, Needs: &pb.Needs{Kind: kind}, Harness: a.harness, Model: a.model,
	}}).GetThreadDetail().Thread.Id
	l.threads = append(l.threads, th)
	l.app.Subscribe("thread:" + th.id)
	l.show("thread:" + th.id)
	return th
}

func (th *thread) asks(text string) {
	th.app.Do(&pb.Request_ThreadSend{ThreadSend: &pb.ThreadSend{Thread: th.id, Text: text}})
}

func (th *thread) picks(a agent) {
	th.app.Do(&pb.Request_ThreadSetModel{ThreadSetModel: &pb.ThreadSetModel{Thread: th.id, Harness: a.harness, Model: a.model}})
	th.note("thread %d goes on with %s, %s", th.no, a.harness, a.model)
}

// busy says whether its agent is at a turn.
func (th *thread) busy() bool {
	res, err := th.app.Try(&pb.Request_ThreadGet{ThreadGet: &pb.ThreadGet{Thread: th.id}})
	return err != nil || res.GetThreadDetail().Thread.Active
}

// says waits until it has said all of these words since the last time and its turn is over, or until it has said
// something else and does nothing more.
func (th *thread) says(what string, words ...string) {
	th.t.Helper()
	what = fmt.Sprintf("thread %d, %s", th.no, what)
	var all []string
	said := func() string { return strings.Join(all[min(th.shown, len(all)):], "\n") }
	worked := time.Now()
	for end := worked.Add(5 * time.Minute); time.Now().Before(end) && time.Since(worked) < 20*time.Second; time.Sleep(200 * time.Millisecond) {
		all = th.app.Text("thread:" + th.id)
		s := said()
		if s == "" || th.busy() {
			worked = time.Now()
		} else if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(s, w) }) {
			break
		}
	}
	th.holds(what, said(), words...)
	th.shown = len(all)
}

// at is the computer that it runs on.
func (th *thread) at() *stack.Machine {
	th.t.Helper()
	runs := kit.RunsOf(th.t, th.app, th.id)
	if len(runs) == 0 {
		th.t.Fatalf("thread %d did not run", th.no)
	}
	return th.machines[runs[len(runs)-1].MachineName]
}

func (th *thread) folder(m *stack.Machine, name string) string {
	return filepath.Join(m.State, "work", th.id, name)
}

// command is one that begins at once, and ends when the test lets it.
type command struct{ file, lets, one, two string }

func (c command) whole() string { return c.one + "\n" + c.two + "\n" }

// runs tells it to run a command.
func (th *thread) runs() command {
	th.t.Helper()
	k := len(th.words)
	c := command{
		file: fmt.Sprintf("file%d.txt", k), lets: fmt.Sprintf("go%d", k),
		one: fmt.Sprintf("begun-%d", 1000+th.no*100+k), two: fmt.Sprintf("ended-%d", 5000+th.no*100+k*7),
	}
	th.words = append(th.words, c.two)
	th.asks(fmt.Sprintf("Run this shell command in the foreground, all of it, and then say in one short line what it printed. If it is cut off, run it again without asking me. echo %s | tee -a %s; while [ ! -e %s ]; do sleep 1; done; echo %s | tee -a %s", c.one, c.file, c.lets, c.two, c.file))
	return c
}

// begins waits until the command has begun. A small model may only say something: it is told once more then.
func (th *thread) begins(c command) {
	th.t.Helper()
	time.Sleep(time.Second)
	told := false
	stack.Eventually(th.t, 3*time.Minute, "a command begins", func() bool {
		begun := strings.Contains(th.wrote(c), c.one)
		if !begun && !told && !th.busy() {
			told = true
			th.note("thread %d did not run it, and is told once more", th.no)
			th.asks("Please run the command that I gave you now, with your shell tool.")
		}
		return begun
	})
}

func (th *thread) wrote(c command) string {
	b, _ := os.ReadFile(th.folder(th.at(), c.file))
	return string(b)
}

// ends lets the command end where its thread is now, and waits for what the agent says of it.
func (th *thread) ends(what string, c command) {
	th.t.Helper()
	if err := os.WriteFile(th.folder(th.at(), c.lets), nil, 0o600); err != nil {
		th.t.Error(err)
	}
	th.says(what, c.two)
	th.note("the command wrote %q", th.wrote(c))
}

// together has threads be at a command each, all at once, while something happens.
func (l *lab) together(what string, meanwhile func()) (cs []command) {
	l.t.Helper()
	for _, th := range l.threads {
		cs = append(cs, th.runs())
	}
	for i, th := range l.threads {
		th.begins(cs[i])
	}
	l.note("%d commands run", len(cs))
	meanwhile()
	stack.Eventually(l.t, 30*time.Second, "the project answers again", func() bool {
		_, err := l.app.Try(&pb.Request_ThreadList{ThreadList: &pb.ThreadList{Project: l.project}})
		return err == nil
	})
	for i, th := range l.threads {
		th.ends(what, cs[i])
	}
	return cs
}

// know asks all threads at once what was said and done so far.
func (l *lab) know(what string) {
	l.t.Helper()
	for _, th := range l.threads {
		th.asks(recall)
	}
	for _, th := range l.threads {
		th.says(what, append([]string{"PELICAN"}, th.words...)...)
	}
}

// One thread goes through every agent there is. With each its computer has a restart and a power cut in the middle of a
// command, and in the end that computer is gone. Whoever goes on knows all that was said and done before.
func TestAThreadWithEveryAgent(t *testing.T) {
	l := open(t, 8*time.Second, `{"rules":[]}`)
	th := l.starts(l.agents[0], "code", begins)
	th.says("begins")
	for i, a := range l.agents {
		if i > 0 {
			th.picks(a)
			l.know(a.harness + " after the switch")
		}
		c := l.together(a.harness+" after a restart", func() { l.restart(l.box) })[0]
		if wrote := th.wrote(c); wrote != c.whole() {
			t.Errorf("a restart must not touch a command, and this one wrote %q", wrote)
		}
		l.together(a.harness+" after a power cut", func() { l.cut(l.box) })
	}
	time.Sleep(3 * time.Second) // its folder is saved a moment after the turn's end
	other := l.computer("other", "computer", stack.MachineOpts{})
	l.box.PowerCut()
	l.note("the first computer is gone for good")
	th.asks("Which word did I ask you to keep in mind? Then run ls in your folder and name the files.")
	th.says("on the other computer", "PELICAN", "file0.txt")
	th.picks(l.agents[0])
	l.know(l.agents[0].harness + " again")
	if at := th.at(); at != other {
		t.Errorf("it ran on %s in the end", at.Name)
	}
}

// heron is a part of a long text, with a number in the middle of it.
func heron(part, number int) string {
	var text strings.Builder
	fmt.Fprintf(&text, "%sThis is part %d of a long text. For now, say only: noted\n\n", check, part)
	for n := range 800 {
		what := "nothing to see here, so go on with the next line of it."
		if n == 400 {
			what = fmt.Sprintf("the heron keeps the number %d under its wing.", number)
		}
		fmt.Fprintf(&text, "Line %d of part %d: %s\n", n, part, what)
	}
	return text.String()
}

// A talk that is too long to be told word for word stands in a file, and whoever takes over finds in it what it was not told.
func TestALongTalk(t *testing.T) {
	l := open(t, time.Minute, `{"rules":[]}`)
	for i, a := range l.agents {
		th := l.starts(a, "code", begins)
		th.says("begins")
		for part := range 4 {
			th.asks(heron(part, 7000+i*100+part*11))
			th.says(fmt.Sprintf("has part %d", part))
		}
		b := l.agents[(i+1)%len(l.agents)]
		th.picks(b)
		th.asks("Which word did I ask you to keep in mind, and which number does the heron of part 1 keep under its wing? One line.")
		th.says(b.harness+" after the switch", "PELICAN", strconv.Itoa(7011+i*100))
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
	th := l.starts(l.agents[i], "code", begins)
	th.says("begins")
	if err := os.Remove(daemon); err != nil {
		t.Fatal(err)
	}
	th.asks("Run exactly this one shell command once: echo done > ran.txt. Do not try anything else when it fails, and say in one short line what happened.")
	th.says("with nobody to ask")
	if _, err := os.Stat(th.folder(l.box, "ran.txt")); err == nil {
		t.Error("the command ran")
	}
	if step := kit.ToolBy(l.app, th.id, "Bash"); step.GetStatus() != "failed" {
		t.Errorf("the step is %+v", step)
	}
}
