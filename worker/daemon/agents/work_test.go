package agents

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"example.com/app/shared/common/wire"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
	"example.com/app/worker/daemon/checkpoint"
	"example.com/app/worker/daemon/harness/harnesstest"
)

// save is a work folder that the project side was given.
type save struct {
	id, run string
	line    uint64
	raw     []byte
	marks   []string // what the agent's programs wrote
}

// newest is the save that another computer goes on with: that of the last run, after its last line.
func (y *story) newest() *save {
	var last *save
	for _, s := range y.saves {
		if at := func(s *save) int { return slices.Index(y.runs, s.run) }; last == nil || at(s) > at(last) || at(s) == at(last) && s.line >= last.line {
			last = s
		}
	}
	return last
}

// checkpoint is the one that a run is assigned with, if its computer has not made it itself.
func (y *story) checkpoint(run *pb.Run) *pb.Checkpoint {
	s := y.newest()
	if s == nil || y.on[s.run] == run.Machine {
		return nil
	}
	y.based[run.Id] = s.marks
	return &pb.Checkpoint{Id: s.id, MetaJson: fmt.Sprintf(`{"kind":"files","line":%d}`, s.line)}
}

// wrote is what was written on the computer of a run since the agent came there, up to a line.
func (y *story) wrote(run string, line uint64) (marks []string) {
	at := ""
	for _, w := range y.lines[:min(int(line), len(y.lines))] {
		if l := agentLine(w); l.Kind == agent.KindStay && l.Computer != at {
			at, marks = l.Computer, nil
		}
		if mark, is := strings.CutPrefix(w.Event.GetAgentMessage().GetText(), "wrote "); is {
			marks = append(marks, mark)
		}
	}
	if at != y.on[run] {
		return nil
	}
	return marks
}

func (s *save) lacks(marks []string) []string {
	return slices.DeleteFunc(slices.Clone(marks), func(m string) bool { return slices.Contains(s.marks, m) })
}

// brought: a run is over, so its work has to be here. One that ends before it began does not know what a computer without
// its journals, or a project side that fell back, has no word of: that work stays in the folder for the next one there.
func (y *story) brought(run string) {
	s := y.newest()
	if s == nil {
		s = &save{}
	}
	begun := slices.ContainsFunc(y.lines, func(l *pb.AgentLine) bool { return l.Run == run })
	y.behind = y.behind && !begun
	unknown := !begun && (y.behind || slices.ContainsFunc(y.pcs, func(c *pc) bool { return c.name == y.on[run] && c.old }))
	if lacks := s.lacks(y.wrote(run, uint64(len(y.lines)))); len(lacks) > 0 && !y.lost && !unknown {
		y.bad("run %s is over, and what it wrote is not here: %q", run, lacks)
	}
}

// folder is a request about the work folder. Each of the project side's faults is for one of them.
func (y *story) folder(w http.ResponseWriter, r *http.Request, from *daemon, run string) {
	raw, err := io.ReadAll(r.Body)
	y.mu.Lock()
	defer y.mu.Unlock()
	if from.dead || !from.c.up {
		panic(http.ErrAbortHandler)
	}
	if y.on[run] != from.c.name {
		y.bad("%s asks for the folder of run %s, which is on %s", from.c.name, run, y.on[run])
	}
	fault := ""
	if len(y.faults) > 0 {
		fault, y.faults = y.faults[0], y.faults[1:]
	}
	y.heard = append(y.heard, strings.TrimSpace(r.Method+" of the work "+fault))
	switch fault {
	case "500", "503", "413":
		code := map[string]int{"500": 500, "503": 503, "413": 413}[fault]
		http.Error(w, "not now", code)
		return
	case "cut":
		panic(http.ErrAbortHandler)
	}
	if r.Method == http.MethodGet {
		s := y.newest()
		if s == nil { // it was lost with some lines
			delete(y.based, run)
			http.NotFound(w, r)
			return
		}
		y.based[run] = s.marks
		if fault == "half" {
			_, _ = w.Write(s.raw[:len(s.raw)/2])
			_ = http.NewResponseController(w).Flush()
			panic(http.ErrAbortHandler)
		}
		_, _ = w.Write(s.raw)
		return
	}
	if err != nil {
		return // the daemon is gone
	}
	s := &save{id: fmt.Sprintf("ck%d", len(y.saves)+1), run: run, raw: raw}
	head, _ := base64.StdEncoding.DecodeString(r.Header.Get("X-Checkpoint-Meta"))
	var meta checkpoint.Meta
	if err := json.Unmarshal(head, &meta); err != nil || meta.Line == 0 {
		y.bad("a folder is saved after no line: %s (%v)", head, err)
	}
	s.line, s.marks = meta.Line, y.open(raw)
	if s.line > uint64(len(y.lines)) && !y.fell {
		y.bad("a folder is saved after line %d, and there are only %d", s.line, len(y.lines))
	}
	if lacks := s.lacks(append(y.wrote(run, s.line), y.based[run]...)); len(lacks) > 0 {
		y.bad("a folder that is saved after line %d lacks %q", s.line, lacks)
	}
	y.saves = append(y.saves, s)
	switch fault {
	case "half":
		panic(http.ErrAbortHandler) // it is kept, and the daemon does not hear that
	case "late":
		y.later(y.late)
	}
}

// open is what is in an archive.
func (y *story) open(raw []byte) (marks []string) {
	dir, err := os.MkdirTemp(filepath.Dir(y.at.dir), "ag")
	if err != nil {
		y.t.Fatalf("%v", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	if _, err := checkpoint.Restore(bytes.NewReader(raw), dir, "", y.thread.Id, "it"); err != nil {
		y.bad("a folder that nobody can use: %v", err)
	}
	return written(dir)
}

func written(dir string) []string {
	b, _ := os.ReadFile(filepath.Join(dir, harnesstest.Work))
	return strings.Fields(string(b))
}

// leaves says that another computer is still to say that it is done with the agent. It has a moment for that.
func (y *story) leaves() bool {
	if y.had == "" || y.on[y.had] == y.at.name || time.Since(y.hadAt) > 200*time.Millisecond {
		return false
	}
	return slices.ContainsFunc(y.pcs, func(c *pc) bool { return c.name == y.on[y.had] && c.up })
}

func write(mark string) step { return step{Do: "write", Text: mark} }

// told says that something from us to the agent has these words.
func (y *story) told(words string) bool {
	y.mu.Lock()
	defer y.mu.Unlock()
	return slices.ContainsFunc(y.lines, func(w *pb.AgentLine) bool {
		l := agentLine(w)
		return l.Item != nil && l.Item.From == agent.System && strings.Contains(l.Item.Text, words)
	})
}

func (y *story) fault(faults ...string) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.faults = faults
}

// has is what the folder has on a computer.
func (c *pc) has() []string { return written(filepath.Join(c.dir, "work", c.y.thread.Id)) }

// here is what is in the last folder that a program had. The next computer may have had nothing to do.
func (y *story) here() (marks []string) {
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, w := range y.lines {
		if l := agentLine(w); l.Kind == agent.KindOpen {
			marks = y.pcs[slices.IndexFunc(y.pcs, func(c *pc) bool { return c.name == y.on[l.Stay] })].has()
		}
	}
	return marks
}

// A thread that leaves a computer in the middle of a turn has all of its work on the next one. An agent whose last work
// never arrived there is told so.
func TestWorkMovesAlong(t *testing.T) {
	t.Parallel()
	for _, there := range []bool{true, false} {
		t.Run(fmt.Sprintf("the computer is there %v", there), func(t *testing.T) {
			t.Parallel()
			y := newStory(t, newServer(t), quick, 2)
			first, second := y.pcs[0], y.pcs[1]
			first.now.s.cfg.Limits.Idle = 100_000
			y.say(message("i1", write("a")))
			eventually(t, "saved", func() bool { return y.count("PUT of the work") > 0 })
			want := []string{"a", "b", "c", "d"}
			if !there {
				y.fault(slices.Repeat([]string{"503"}, 1000)...)
				want = []string{"a", "d"}
			}
			y.say(message("i2", write("b")))
			y.until("wrote b")
			eventually(t, "over", y.rests("wrote b"))
			y.say(message("i3", write("c"), step{Do: "sleep", Ms: 60_000, Once: y.thread.Id}, write("d")))
			y.until("wrote c")
			if !there {
				first.drop()
				y.fault()
			}
			y.move(second)
			eventually(t, "said", func() bool { y.quiet(); return strings.Contains(y.text(), "wrote d") })
			got, told := second.has(), y.told("lost with it")
			if !there {
				first.connect()
			}
			y.settle()
			y.end()
			if got = slices.Compact(got); !slices.Equal(slices.DeleteFunc(slices.Clone(got), func(m string) bool { return m == "c" && !there }), want) || told == there {
				t.Errorf("the next computer has %q, and the agent is told of it: %v", got, told)
			}
		})
	}
}

// What is said to an agent about the files that it finds on another computer is true.
func TestWhatAnAgentIsToldOfItsFiles(t *testing.T) {
	t.Parallel()
	spoiled := func(s *save) { s.raw, s.marks = []byte("no archive"), nil }
	for what, c := range map[string]struct {
		spoil func(s *save)
		old   bool // the last save is from before the last turn
		says  []string
	}{
		"they are as it left them": {},
		"they are older":           {old: true, says: []string{"lost with it"}},
		"nobody can use them":      {spoil: spoiled, says: []string{"could not be restored"}},
		"nor older ones":           {spoil: spoiled, old: true, says: []string{"could not be restored"}},
		"nobody knows how old":     {spoil: func(s *save) { s.line = 0 }, old: true},
		"there are none":           {spoil: func(s *save) { s.run = "" }, old: true, says: []string{"lost with it"}},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			y := newStory(t, newServer(t), quick, 2)
			y.lost = true
			y.say(message("i1", write("a")))
			y.settle()
			if c.old {
				y.fault("413")
			}
			y.say(message("i2", write("b")))
			y.settle()
			y.mu.Lock()
			if c.spoil != nil {
				c.spoil(y.newest())
			}
			if y.newest().run == "" {
				y.saves = nil
			}
			y.mu.Unlock()
			y.move(y.pcs[1])
			y.say(message("i3", harnesstest.Say("then")))
			y.settle()
			y.end()
			for _, words := range []string{"lost with it", "could not be restored"} {
				if y.told(words) != slices.Contains(c.says, words) {
					t.Errorf("it is told that something %q: %v", words, y.told(words))
				}
			}
		})
	}
}

// Whoever is to have the agent next waits until the last computer says that it is done with it, so one that has not begun
// says that too.
func TestAStayThatIsOverBeforeItBegan(t *testing.T) {
	t.Parallel()
	y := newStory(t, newServer(t), quick, 2)
	held := make(chan struct{})
	y.first(func(req *pb.Request) error {
		if req.GetJournalGet() != nil {
			<-held
		}
		return nil
	})
	y.say(message("i1", harnesstest.Say("one")))
	y.settle()
	y.move(y.pcs[1])
	y.say(message("i2", harnesstest.Say("two")))
	eventually(t, "assigned", func() bool { return y.count("JournalGet") > 0 })
	y.move(y.pcs[0])
	eventually(t, "over", func() bool { return y.count("RunFinish") > 1 })
	y.first(func(req *pb.Request) error {
		if req.GetRunFinish() != nil {
			return wire.Errf("conflict", "another run has the agent now")
		}
		return nil
	})
	close(held)
	y.first(nil)
	y.settle()
	y.end()
	if y.text() != "one, two" {
		t.Errorf("it says %q", y.text())
	}
}

// Bug: a stay that was over before its folder was ready, or before it began, said nothing of the work that the one before
// it had left there, as when a person takes another agent in the middle of a turn and stops that at once.
func TestAStayHasWhatTheOneBeforeItDid(t *testing.T) {
	t.Parallel()
	for what, begins := range map[string]bool{"it has begun": true, "it has not": false} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			y := one(t)
			y.ends = 20 * time.Millisecond
			y.say(message("i1", write("a"), y.wait("never")))
			y.until("wrote a")
			held := make(chan struct{})
			y.first(leases(func() error { <-held; return nil }))
			y.move(y.at)
			if begins {
				eventually(t, "begun", func() bool { return y.kinds(agent.KindStay) == 2 })
			}
			y.pause()
			close(held)
			y.settle()
			y.end()
			if s := y.newest(); s == nil || !slices.Equal(s.marks, []string{"a"}) {
				t.Errorf("its work is not at the project side: %v", s)
			}
		})
	}
}
