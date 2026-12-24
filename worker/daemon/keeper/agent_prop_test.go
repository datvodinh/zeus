package keeper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pgregory.net/rapid"

	"example.com/app/shared/common/ids"
	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
)

// story is what outlives every daemon: the agent's journal, its boxes, and what the project side has.
type story struct {
	stay, root, cwd string
	lines           []agent.Line
	stored          uint64
	items           []agent.Item
	pauses          []int // before each item, in ticks
	given           int
	done            map[string]agent.Answer // calls that were carried out
	here, over      bool                    // the stay
	kill            context.CancelFunc      // the last keeper
	wait            func()                  // until that is over

	mu   sync.Mutex
	said map[string][]string // by program
}

func (y *story) hears(program, word string) {
	y.mu.Lock()
	defer y.mu.Unlock()
	y.said[program] = append(y.said[program], word)
}

// waits says that something was not heard yet.
func (y *story) waits() bool {
	return slices.ContainsFunc(y.items, func(i agent.Item) bool {
		return !slices.ContainsFunc(y.lines, func(l agent.Line) bool { return l.Item != nil && l.Item.ID == i.ID })
	})
}

// shell is a daemon with that one agent. It ends after so many things that it did, whatever it was about to do next.
type shell struct {
	*story
	t       *rapid.T
	left    int
	a       *agent.Agent
	b       *Box
	l       *Line
	looking bool
	then    []func() error // what came of what it did
}

var errEnded = errors.New("the daemon ended")

func (s *shell) ends() bool { s.left--; return s.left < 0 }

func (s *shell) Lines(after uint64, most int) ([]agent.Line, error) {
	out := s.lines[min(int(after), len(s.lines)):]
	if most > 0 {
		out = out[:min(most, len(out))]
	}
	return slices.Clone(out), nil
}

func (s *shell) Append(lines []agent.Line) error { return s.Replace(uint64(len(s.lines)), lines) }

func (s *shell) Replace(after uint64, lines []agent.Line) error {
	if s.ends() {
		return errEnded
	}
	s.lines = append(s.lines[:after:after], lines...)
	if s.l != nil {
		s.l.Have(s.a.After(s.b.ID))
	}
	return nil
}

func (s *shell) Stored() (uint64, error)  { return s.stored, nil }
func (s *shell) SetStored(n uint64) error { s.stored = n; return nil }

func (s *shell) Prepare(*agent.State) {
	if s.ends() {
		return
	}
	ctx, kill := context.WithCancel(context.Background())
	b, over, err := Here(ctx, s.root, "a1", s.stay, one(fake{Said: s.hears}), slog.New(slog.DiscardHandler))
	if err != nil {
		s.t.Fatal(err)
	}
	s.kill, s.wait = kill, func() { <-over }
	s.then = append(s.then, func() error {
		if err := s.open(b); err != nil {
			return err
		}
		return s.a.Ready(b.ID, "")
	})
}

func (s *shell) Order(o agent.Order) {
	if s.ends() || s.l == nil {
		return
	}
	s.l.Order(o, &Opening{Cwd: s.cwd})
}

// Call carries out a call, unless that was done before: then its answer is known.
func (s *shell) Call(c agent.Call) {
	if s.ends() {
		return
	}
	was, before := s.done[c.ID]
	if !before {
		if c.Old && s.left%2 == 0 {
			// The one before sent it, and it never arrived.
			s.t.Logf("%s is old and was not carried out", c.ID)
		}
		var mark string
		_ = json.Unmarshal([]byte(c.Args), &mark)
		was = agent.Answer{Text: "did " + mark}
		s.done[c.ID] = was
	}
	s.then = append(s.then, func() error { return s.a.Answered(c.ID, was) })
}

func (s *shell) Ship(after uint64, lines []agent.Line) {
	if !s.ends() {
		s.then = append(s.then, func() error { return s.a.Stored(after + uint64(len(lines))) })
	}
}

func (s *shell) Usage(uint64, *pb.Usage) {}
func (s *shell) Left(*agent.State)       { s.over = !s.ends() }

func (s *shell) open(b *Box) error {
	l, err := b.Open(context.Background(), s.a.After(b.ID))
	if err == nil {
		s.b, s.l = b, l
	}
	return err
}

// look finds out what is left of the box.
func (s *shell) look() error {
	last := s.a.State().Box
	if err := s.clear(last); err != nil {
		return err
	}
	all, err := Boxes(s.root)
	switch {
	case err != nil:
		return err
	case len(all) == 0:
		return s.a.Lost(last, "there is none")
	case s.open(all[0]) != nil:
		// Its keeper is gone, or just about to go.
		return s.lost(all[0])
	}
	s.looking = true
	return nil
}

// clear ends every box but one. Those that no journal knows were made by a daemon that ended right then.
func (s *shell) clear(but string) error {
	all, err := Boxes(s.root)
	for _, b := range all {
		if b.ID != but {
			b.End()
			err = errors.Join(err, b.Remove())
		}
	}
	return err
}

// lost hears what a keeper that is over has left.
func (s *shell) lost(b *Box) error {
	b.End()
	if err := b.Rest(s.a.After(b.ID), func(r *agent.Record) error { return s.a.Heard(b.ID, *r) }); err != nil {
		return err
	}
	if err := s.a.Lost(b.ID, "its keeper is gone"); err != nil {
		return err
	}
	return b.Remove()
}

func (s *shell) hear(h Heard, ok bool) error {
	switch {
	case !ok:
		b := s.b
		s.b, s.l = nil, nil
		return s.lost(b)
	case h.Now != nil && s.looking:
		s.looking = false
		return s.a.Found(s.b.ID, h.Now.Waits, h.Now.Unread)
	}
	if len(h.Records) == 0 {
		return nil
	}
	return s.a.Heard(s.b.ID, h.Records...)
}

// tick is some time that goes by. Now and then somebody says something.
func (s *shell) tick() error {
	st := s.a.State()
	switch {
	case s.over:
		return nil
	case s.given < len(s.items) && s.pauses[s.given] > 0:
		s.pauses[s.given]--
	case s.given < len(s.items):
		s.given++
		return s.a.Take(s.items[:s.given]...)
	case !st.InTurn && len(st.Waiting) == 0 && len(st.Open) == 0 && st.Stop == "" && !s.looking:
		return s.a.Over("that was all")
	}
	return s.a.Tick(50)
}

func (s *shell) begin() (err error) {
	opt := &agent.Options{
		Limits: agent.Limits{Start: 100_000, Quiet: 100_000, Step: 100_000, Cut: 50_000, End: 50_000, Hand: 100_000, Idle: 100_000},
		Now:    func() int64 { return time.Now().UnixMilli() }, Boot: "boot",
		Reads: func(string) bool { return true }, Room: agent.Room, File: func(string) string { return "" },
	}
	if s.here {
		if s.a, err = agent.Load(s, s, opt); err == nil {
			err = s.look()
		}
	} else {
		s.given = min(s.given+1, len(s.items))
		var past *agent.Past
		past, err = agent.Common(s, s.stored, func(after uint64) ([]agent.Line, error) { return s.lines[after:s.stored], nil })
		if err == nil {
			s.a, err = agent.Begin(s, s, opt, &agent.Stay{ID: s.stay, Computer: "here", Harness: "fake"}, past, s.items[:s.given]...)
		}
		s.here = err == nil
	}
	if err == nil {
		err = s.a.Online()
	}
	if err == nil {
		err = s.a.Take(s.items[:s.given]...)
	}
	return err
}

// run is the life of the daemon.
func (s *shell) run() {
	err := s.begin()
	t := time.NewTicker(time.Millisecond)
	defer t.Stop()
	for quiet := 0; err == nil && s.left >= 0 && (!s.over || s.l != nil); {
		if len(s.then) > 0 {
			next := s.then[0]
			s.then = s.then[1:]
			err = next()
			continue
		}
		var heard <-chan Heard
		if s.l != nil {
			heard = s.l.Heard()
		}
		select {
		case h, ok := <-heard:
			quiet = 0
			err = s.hear(h, ok)
		case <-t.C:
			if quiet++; quiet > 15_000 {
				s.t.Fatalf("nothing happens any more in\n%s", s.String())
			}
			err = s.tick()
		}
	}
	if err != nil && !errors.Is(err, errEnded) {
		s.t.Fatalf("%v in\n%s", err, s.String())
	}
	if s.l != nil {
		s.l.Close()
	}
}

// String is the journal, a line for each.
func (y *story) String() string {
	var b strings.Builder
	for k := range y.lines {
		l := &y.lines[k]
		what := string(l.Kind)
		if l.Event != nil {
			what += " " + brief(&agent.Record{Event: l.Event})
		}
		fmt.Fprintf(&b, "%3d %s %s %v %s %s\n", l.N, l.Program, what, l.Takes, l.Outcome, l.Text)
	}
	return b.String()
}

// Property: a real core on a real keeper answers every message, however often its daemon ends between any two things
// that it does, and however often a program or a keeper ends. The journal has every word that a program said, once and
// in order, each call is carried out once, and nothing is left of any box.
func TestAnAgentAndItsKeeper(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		y := &story{stay: ids.New("s"), root: shortDir(t), cwd: t.TempDir(), wait: func() {}, done: map[string]agent.Answer{}, said: map[string][]string{}}
		var want []string // the last word of every message that nothing stops
		// More than two programs in a row that come to nothing, and the agent gives up.
		stops, dies, ends := false, false, 2
		for n := range rapid.IntRange(1, 5).Draw(rt, "items") {
			y.pauses = append(y.pauses, rapid.IntRange(0, 8).Draw(rt, "pause"))
			if n > 0 && rapid.IntRange(0, 7).Draw(rt, "what") == 0 {
				y.items, want, stops = append(y.items, agent.Item{ID: fmt.Sprintf("i%d", n), Do: agent.Stop, From: agent.Human}), nil, true
				continue
			}
			var steps []step
			for k := range rapid.IntRange(0, 4).Draw(rt, "steps") {
				mark := fmt.Sprintf("%d.%d", n, k)
				switch rapid.IntRange(0, 6).Draw(rt, "step") {
				case 0, 1:
					steps = append(steps, say(mark))
				case 2, 3:
					steps = append(steps, step{Do: "sleep", Ms: rapid.IntRange(0, 5).Draw(rt, "ms")})
				case 4, 5:
					steps = append(steps, step{Do: "call", Text: "do", Args: json.RawMessage(fmt.Sprintf("%q", mark))})
				case 6:
					if ends > 0 {
						steps, dies = append(steps, step{Do: "die", Text: "of " + mark, Once: y.stay + mark}), true
						ends--
					}
				}
			}
			last := fmt.Sprintf("done %d", n)
			want = append(want, last)
			y.items = append(y.items, agent.Item{ID: fmt.Sprintf("i%d", n), From: agent.Human, Text: script(append(steps, say(last))...)})
		}
		lives := rapid.SliceOfN(rapid.IntRange(0, 60), 0, 8).Draw(rt, "daemons")
		killed := false
		for k := 0; !y.over || y.waits(); k++ {
			if y.over {
				// What it did not hear is for another stay.
				y.stay, y.here, y.over = ids.New("s"), false, false
			}
			s := &shell{story: y, t: rt, left: 1_000_000}
			if k < len(lives) {
				s.left = lives[k]
			}
			if s.run(); y.over {
				continue
			}
			if y.kill != nil && k < len(lives) && ends > 0 && rapid.IntRange(0, 5).Draw(rt, "the keeper too") == 0 {
				y.kill()
				y.wait()
				killed = true
				ends--
			}
		}
		// The stay is over, and maybe its daemon too. The next one ends what no agent has.
		if s := (&shell{story: y, t: rt}); s.clear("") != nil {
			rt.Error("the boxes cannot be read")
		}
		y.wait()

		var words []string
		heard := map[string][]string{}
		for k := range y.lines {
			if m := y.lines[k].Event.GetAgentMessage(); m != nil {
				words = append(words, m.Text)
				heard[y.lines[k].Program] = append(heard[y.lines[k].Program], m.Text)
			}
		}
		for p, said := range y.said {
			// The last words of one that was ended are lost. A stop ends one that has a text it is not to read any more.
			if got := heard[p]; !slices.Equal(got, said) && (!killed && !stops || len(got) > len(said) || !slices.Equal(got, said[:len(got)])) {
				rt.Errorf("%s said %q, and the journal has %q", p, said, got)
			}
		}
		at := -1
		for _, last := range want {
			first := slices.Index(words, last)
			// A program that ends in the middle of a turn has the next one do all of it again.
			if first <= at || !killed && !dies && slices.Contains(words[first+1:], last) {
				rt.Errorf("%q is not there once and in its place", last)
			}
			at = first
		}
		for _, w := range words {
			if !stops && !killed && strings.HasPrefix(w, "call: ") && !strings.HasPrefix(w, "call: did ") {
				rt.Errorf("a call came to %q", w)
			}
		}
		if es, err := os.ReadDir(y.root); err != nil || len(es) > 0 {
			rt.Errorf("left of its boxes: %v (%v)", es, err)
		}
		if rt.Failed() {
			t.Logf("stops %v, dies %v, killed %v, daemons %v in\n%s", stops, dies, killed, lives, y)
		}
	})
}
