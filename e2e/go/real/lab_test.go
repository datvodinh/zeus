package real

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/e2e/kit"
	"example.com/app/e2e/stack"
	pb "example.com/app/shared/gen/protocolv1"
)

// programs are the agents that a computer may have, by the name of their program, with those of their models that are
// small and do what they are told. The first one there is does the work, and the next one is there to change to.
var programs = []struct {
	harness, name string
	models        []string
}{
	{"claude-code", "claude", []string{`^haiku$`, `^sonnet$`}},
	{"opencode", "opencode", []string{`hy4-flash-free$`, `flash-free$`, `flash-free$`}},
	{"codex", "codex", []string{`-mini$`, `-luna$`, `-luna$`}},
	{"gemini-cli", "gemini", []string{`flash`, `flash`}},
	{"grok-build", "grok", []string{`fast`, `fast`}},
}

type agent struct{ harness, model, other string }

// lab is a project with a computer that has it and one that has its agents, and the person who watches them.
type lab struct {
	t        *testing.T
	b        *stack.Broker
	br       *stack.Browser
	app      *stack.App
	project  string
	home     *stack.Machine
	box      *stack.Machine
	machines map[string]*stack.Machine
	threads  []*thread
	bins     map[string]string
	agents   []agent // the ones this computer has, with their models
	old      string  // the daemon that its computers have at first
	begun    time.Time
}

// open is a lab with a computer for the agents. With a scenario the project's coordinator is a stand-in that follows it.
func open(t *testing.T, moveAfter time.Duration, scenario string) *lab {
	t.Helper()
	l := begin(t, moveAfter, "coordinator", scenario)
	l.box = l.computer("box", "computer", stack.MachineOpts{Daemon: l.old})
	l.finds()
	return l
}

// begin starts a broker and the computer that has the project, for that alone or for agents too, as its role says. FROM may
// name an older daemon, which the computers have until theirs is started again.
func begin(t *testing.T, moveAfter time.Duration, role, scenario string) *lab {
	t.Helper()
	only := os.Getenv("REAL")
	if only == "" {
		t.Skip("the agents' own programs run with REAL=1 (mise run e2e:real)")
	}
	l := &lab{t: t, bins: map[string]string{}, machines: map[string]*stack.Machine{}, old: os.Getenv("FROM"), begun: time.Now()}
	for _, p := range programs {
		at, err := exec.LookPath(p.name)
		if only != "1" && !strings.Contains(only, p.harness) {
			err = errors.New("nobody asked for it")
		}
		if err != nil {
			t.Logf("%s is left out: %v", p.harness, err)
			continue
		}
		l.bins[p.harness] = at
	}
	l.b = stack.StartBroker(t, stack.Options{MoveAfter: moveAfter})
	l.br, l.app = l.b.Owner()
	l.app.Subscribe("fleet", "inbox")
	l.home = l.computer("home", role, stack.MachineOpts{Scenario: scenario, Daemon: l.old})
	l.project = kit.NewProject(t, l.app, "Real").Id
	l.show("chat:" + l.project)
	return l
}

// finds has the computers say which agents they have, and with which models.
func (l *lab) finds() {
	l.t.Helper()
	for _, p := range programs {
		if _, ok := l.bins[p.harness]; !ok {
			continue
		}
		models := kit.WaitModels(l.t, l.app, p.harness)
		var small []string
		for _, like := range p.models {
			at := slices.IndexFunc(models.Models, func(m *pb.ModelInfo) bool {
				return !slices.Contains(small, m.Id) && regexp.MustCompile(like).MatchString(m.Id)
			})
			if at >= 0 {
				small = append(small, models.Models[at].Id)
			}
		}
		if len(small) == 0 {
			l.t.Logf("%s is left out: %s", p.harness, cmp.Or(models.Error, "it has no small model"))
			continue
		}
		l.agents = append(l.agents, agent{p.harness, small[0], small[min(1, len(small)-1)]})
	}
	if l.t.Logf("with %v", l.agents); len(l.agents) == 0 {
		l.t.Fatal("there is no agent on this computer")
	}
}

// computer has the real programs, but for the coordinator's when a scenario stands in for it.
func (l *lab) computer(name, role string, o stack.MachineOpts) *stack.Machine {
	l.t.Helper()
	o.Name, o.Role, o.Bins = name, role, map[string]string{}
	for harness, bin := range l.bins {
		if o.Scenario == "" || harness != "claude-code" {
			o.Bins[harness] = bin
		}
	}
	at, _ := os.UserHomeDir()
	claude, codex := filepath.Join(at, ".claude"), cmp.Or(os.Getenv("CODEX_HOME"), filepath.Join(at, ".codex"))
	o.ExtraEnv = append(o.ExtraEnv, "CLAUDE_CONFIG_DIR="+claude)
	if o.Bins["codex"] != "" {
		o.Homes = map[string]string{"codex": codex} // where a sign-in made in the app is: all that runs here has to find it
	}
	// Both keep their sessions in their user's own home, and the folders that these were in are gone after the test. This is
	// asked for first, so that it comes last: a program writes there until it has ended.
	var m *stack.Machine
	l.t.Cleanup(func() {
		if m == nil {
			return
		}
		gone, _ := filepath.Glob(filepath.Join(claude, "projects", regexp.MustCompile(`[^a-zA-Z0-9]`).ReplaceAllString(m.State, "-")+"-*"))
		sessions, _ := filepath.Glob(filepath.Join(codex, "sessions", "*", "*", "*", "rollout-*.jsonl"))
		for _, file := range sessions {
			if text, _ := os.ReadFile(file); strings.Contains(string(text), `"cwd":"`+m.State+"/") {
				gone = append(gone, file)
			}
		}
		for _, at := range gone {
			_ = os.RemoveAll(at)
		}
	})
	m = l.b.Pair(l.app, o)
	l.machines[name] = m
	return m
}

func (l *lab) note(format string, a ...any) {
	l.t.Helper()
	l.t.Logf("%6.1f s  %s", time.Since(l.begun).Seconds(), fmt.Sprintf(format, a...))
}

// again has a daemon run on a computer where one has just ended. It is this version's, whatever that one was.
func (l *lab) again(m *stack.Machine, how string) {
	l.t.Helper()
	time.Sleep(2 * time.Second)
	m.SetDaemon(stack.Bin(l.t, "daemon"))
	m.Run()
	l.note("%s %s, and its daemon runs again", m.Name, how)
}

func (l *lab) restart(m *stack.Machine) { l.t.Helper(); m.Proc.Stop(); l.again(m, "was stopped") }
func (l *lab) kill(m *stack.Machine)    { l.t.Helper(); m.Proc.Kill(); l.again(m, "was killed") }
func (l *lab) cut(m *stack.Machine)     { l.t.Helper(); m.PowerCut(); l.again(m, "had a power cut") }

// crash kills the broker. The next one is there two seconds later, and the person's app connects again.
func (l *lab) crash() {
	l.t.Helper()
	l.b.Proc.Kill()
	time.Sleep(2 * time.Second)
	l.b.Start()
	l.app = l.br.Open()
	l.app.Subscribe("fleet", "inbox", "chat:"+l.project)
	for _, th := range l.threads {
		l.app.Subscribe("thread:" + th.id)
	}
	l.note("the broker was killed and runs again")
}

func (l *lab) holds(what, said string, words ...string) {
	l.t.Helper()
	l.note("%s: %s", what, said)
	for _, w := range words {
		if !strings.Contains(said, w) {
			l.t.Errorf("%s: it does not say %q", what, w)
		}
	}
}

// show writes down everything that a stream shows, once the test is over.
func (l *lab) show(stream string) {
	l.t.Cleanup(func() {
		f := kit.Fold(l.app.Events(stream))
		for _, k := range f.Order {
			l.t.Logf("%s %s: %.400v", stream, k, f.Items[k].Body)
		}
	})
}
