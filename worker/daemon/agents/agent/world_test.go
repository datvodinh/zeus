package agent

import (
	"container/heap"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
)

// world is made-up computers, a project side and a person, on one clock. The agent on them is the real one.
type world struct {
	r     *rand.Rand
	now   int64
	queue happenings
	n     int
	side  *side
	pcs   []*pc
	opt   Options
	calm  bool     // nothing breaks any more
	asked []string // the marks of every message
	trace *[]string
	// flying is how much is on its way over the connections.
	flying int
}

type happening struct {
	at  int64
	n   int
	run func()
}

type happenings []happening

func (h happenings) Len() int { return len(h) }
func (h happenings) Less(a, b int) bool {
	return h[a].at < h[b].at || h[a].at == h[b].at && h[a].n < h[b].n
}
func (h happenings) Swap(a, b int) { h[a], h[b] = h[b], h[a] }
func (h *happenings) Push(x any)   { *h = append(*h, x.(happening)) }
func (h *happenings) Pop() any {
	x := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return x
}

// broken is what is wrong with a story.
type broken struct{ why string }

func (w *world) fail(f string, a ...any) { panic(broken{fmt.Sprintf(f, a...)}) }

func (w *world) say(f string, a ...any) {
	if w.trace != nil {
		*w.trace = append(*w.trace, fmt.Sprintf("%9.3f ", float64(w.now)/1000)+fmt.Sprintf(f, a...))
	}
}

// in runs something after so many milliseconds.
func (w *world) in(ms int64, run func()) {
	w.n++
	heap.Push(&w.queue, happening{w.now + ms, w.n, run})
}

func (w *world) some(from, to int64) int64 { return from + w.r.Int64N(to-from+1) }

// step is the next thing that happens.
func (w *world) step() {
	h := heap.Pop(&w.queue).(happening)
	w.now = max(w.now, h.at)
	h.run()
}

const tick = 5_000

func newWorld(seed uint64, pcs int, trace *[]string) *world {
	w := &world{r: rand.New(rand.NewPCG(seed, 1)), trace: trace}
	w.opt = Options{
		Limits: Usual, Now: func() int64 { return w.now }, Room: Room, File: func(string) string { return "" },
		Reads: func(harness string) bool { return harness == "claude-code" },
	}
	w.side = &side{w: w, state: "idle", harness: "claude-code", calls: map[string]*work{}, done: map[string]int{}}
	for k := range pcs {
		c := &pc{w: w, name: string(rune('A' + k)), up: true, disk: &disk{}, homes: map[string]*session{}, files: map[string]int{}}
		w.pcs = append(w.pcs, c)
		c.start()
	}
	w.in(tick, w.tick)
	return w
}

func (w *world) tick() {
	for _, c := range w.pcs {
		if c.up && c.run > 0 && c.a != nil && c.sleeps <= w.now {
			c.did(c.a.Tick(tick + c.slept))
			c.slept = 0
		}
	}
	w.side.look()
	w.in(tick, w.tick)
}

// disk is what a computer keeps. What it gives back went through bytes.
type disk struct {
	lines  []Line
	stored uint64
	full   bool
}

var errFull = errors.New("no space left")

func (d *disk) Lines(after uint64, most int) ([]Line, error) {
	out := d.lines[min(int(after), len(d.lines)):]
	if most > 0 {
		out = out[:min(most, len(out))]
	}
	return slices.Clone(out), nil
}

func (d *disk) Append(lines []Line) error { return d.Replace(uint64(len(d.lines)), lines) }

func (d *disk) Replace(after uint64, lines []Line) error {
	if d.full {
		return errFull
	}
	d.lines = d.lines[:after]
	for k := range lines {
		l := &lines[k]
		if l.N != uint64(len(d.lines))+1 {
			panic(broken{fmt.Sprintf("line %d follows line %d", l.N, len(d.lines))})
		}
		body, err := l.Body()
		if err != nil {
			return err
		}
		back, err := Parse(l.N, l.Stay, l.Event, body)
		if err != nil {
			return err
		}
		back.More, back.Waits = l.More, l.Waits
		d.lines = append(d.lines, back)
	}
	return nil
}

func (d *disk) Stored() (uint64, error) { return d.stored, nil }

func (d *disk) SetStored(n uint64) error {
	d.stored = n
	return nil
}
