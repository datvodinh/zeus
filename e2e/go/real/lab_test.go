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

// programs are the agents that a computer may have, by the name of their program, and which of their models are small
// and do what they are told.
var programs = []struct {
	harness, name string
	small         func(model string) bool
}{
	{"claude-code", "claude", func(m string) bool { return m == "haiku" }},
	{"opencode", "opencode", func(m string) bool { return strings.Contains(m, "flash") && strings.HasSuffix(m, "-free") }},
	{"codex", "codex", func(m string) bool { return strings.HasSuffix(m, "-mini") }},
	{"gemini-cli", "gemini", func(m string) bool { return strings.Contains(m, "flash") }},
	{"grok-build", "grok", func(m string) bool { return strings.Contains(m, "fast") }},
}

type agent struct{ harness, model string }

// lab is a project with a computer that has it and one that has its agents, and the person who watches them.
type lab struct {
	t       *testing.T
	b       *stack.Broker
	app     *stack.App
	project string
	home    *stack.Machine
	box     *stack.Machine
	bins    map[string]string
	agents  []agent // the ones this computer has, with their models
	begun   time.Time
}

// open starts it all. With a scenario the project's coordinator is a stand-in that follows it.
func open(t *testing.T, moveAfter time.Duration, scenario string) *lab {
	t.Helper()
	only := os.Getenv("REAL")
	if only == "" {
		t.Skip("the agents' own programs run with REAL=1 (mise run e2e:real)")
	}
	l := &lab{t: t, bins: map[string]string{}, begun: time.Now()}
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
	_, l.app = l.b.Owner()
	l.app.Subscribe("fleet", "inbox")
	l.home = l.computer("home", "coordinator", stack.MachineOpts{Scenario: scenario})
	l.project = kit.NewProject(t, l.app, "Real").Id
	l.box = l.computer("box", "computer", stack.MachineOpts{})
	for _, p := range programs {
		if _, ok := l.bins[p.harness]; !ok {
			continue
		}
		models := kit.WaitModels(t, l.app, p.harness)
		at := slices.IndexFunc(models.Models, func(m *pb.ModelInfo) bool { return p.small(m.Id) })
		if at < 0 {
			t.Logf("%s is left out: %s", p.harness, cmp.Or(models.Error, "it has no small model"))
			continue
		}
		l.agents = append(l.agents, agent{p.harness, models.Models[at].Id})
	}
	t.Logf("with %v", l.agents)
	return l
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
	o.ExtraEnv = append(o.ExtraEnv, "CLAUDE_CONFIG_DIR="+filepath.Join(at, ".claude"), "CODEX_HOME="+filepath.Join(at, ".codex"))
	m := l.b.Pair(l.app, o)
	// Claude Code keeps its sessions by folder in its user's own home, and these folders are gone after the test.
	l.t.Cleanup(func() {
		sessions, _ := filepath.Glob(filepath.Join(at, ".claude", "projects", regexp.MustCompile(`[^a-zA-Z0-9]`).ReplaceAllString(m.State, "-")+"-*"))
		for _, dir := range sessions {
			_ = os.RemoveAll(dir)
		}
	})
	return m
}

func (l *lab) note(format string, a ...any) {
	l.t.Helper()
	l.t.Logf("%6.1f s  %s", time.Since(l.begun).Seconds(), fmt.Sprintf(format, a...))
}

func (l *lab) restart(m *stack.Machine) {
	l.t.Helper()
	m.Proc.Stop()
	time.Sleep(3 * time.Second)
	m.Run()
	l.note("the daemon of %s was stopped and runs again", m.Name)
}

func (l *lab) cut(m *stack.Machine) {
	l.t.Helper()
	m.PowerCut()
	time.Sleep(time.Second)
	m.Run()
	l.note("%s had a power cut", m.Name)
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
