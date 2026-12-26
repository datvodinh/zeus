package disk

import (
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	pb "example.com/app/shared/gen/protocolv1"
	"example.com/app/worker/daemon/agents/agent"
)

// kept is what the file has to say of an agent.
type kept struct {
	d      *Disk
	lines  []agent.Line
	stored uint64
	saved  uint64
	stay   Stay
	over   bool
}

// file is a store and what was written to it.
type file struct {
	t    testing.TB
	path string
	s    *Store
	all  map[string]*kept
	n    int
}

func (f *file) ids() []string { return slices.Sorted(maps.Keys(f.all)) }

func (f *file) open(path string) {
	s, err := openWith(f.t.Context(), path, slog.New(slog.DiscardHandler), "off")
	if err != nil {
		f.t.Fatal(err)
	}
	f.path, f.s = path, s
	for id, k := range f.all {
		k.d = s.Agent(id)
	}
}

// line is the next one of an agent. Some have a picture.
func (f *file) line(rt *rapid.T, n uint64) agent.Line {
	f.n++
	l := agent.Line{N: n, Stay: fmt.Sprintf("s%d", f.n%3), Kind: agent.KindEvent, Text: fmt.Sprintf("%d\x00“", f.n), More: f.n%2 == 0}
	switch rapid.IntRange(0, 3).Draw(rt, "what line") {
	case 0:
		l.Event = &pb.StreamEvent{Id: fmt.Sprint(f.n), Body: &pb.StreamEvent_Step{Step: &pb.Step{Label: "click", Screenshot: fmt.Append(nil, "jpeg", f.n)}}}
	case 1:
		l.Event = &pb.StreamEvent{Id: fmt.Sprint(f.n), Body: &pb.StreamEvent_AgentMessage{AgentMessage: &pb.AgentMessage{Text: "hello"}}}
	case 2:
		l.Kind, l.Waits = agent.KindEnd, []string{fmt.Sprint(f.n)}
	}
	return l
}

func (f *file) same(rt *rapid.T) {
	if err := f.s.commitAll(); err != nil {
		rt.Fatal(err)
	}
	var here []string
	for _, id := range f.ids() {
		k := f.all[id]
		got, err := k.d.Lines(0, 0)
		if err != nil {
			rt.Fatal(err)
		}
		equal(rt, id, got, k.lines)
		if len(k.lines) > 0 {
			after := rapid.IntRange(0, len(k.lines)).Draw(rt, "after")
			most := rapid.IntRange(1, 4).Draw(rt, "most")
			got, _ = k.d.Lines(uint64(after), most)
			equal(rt, id+" in part", got, k.lines[after:min(after+most, len(k.lines))])
		}
		if n, err := k.d.Stored(); err != nil || n != k.stored {
			rt.Fatalf("%s is stored up to %d (%v), not %d", id, n, err, k.stored)
		}
		if n, err := k.d.Saved(); err != nil || n != k.saved {
			rt.Fatalf("%s is saved after %d (%v), not %d", id, n, err, k.saved)
		}
		want := ""
		if k.stay.Run != "" && !k.over {
			want = k.stay.Run
			here = append(here, fmt.Sprintf("%+v", k.stay))
		}
		if y, err := k.d.Stay(); err != nil || y.Run != want {
			rt.Fatalf("%s is here with %q (%v), not %q", id, y.Run, err, want)
		}
		if has, err := f.s.Has(id); err != nil || has != (k.stay.Run != "") {
			rt.Fatalf("the journal of %s is here: %v (%v)", id, has, err)
		}
	}
	stays, err := f.s.Stays()
	if err != nil {
		rt.Fatal(err)
	}
	got := make([]string, len(stays))
	for i, y := range stays {
		got[i] = fmt.Sprintf("%+v", y)
	}
	slices.Sort(got)
	slices.Sort(here)
	if !slices.Equal(got, here) {
		rt.Fatalf("the stays are\n%v, not\n%v", got, here)
	}
}

func equal(rt *rapid.T, what string, got, want []agent.Line) {
	if len(got) != len(want) {
		rt.Fatalf("%s has %d lines, not %d", what, len(got), len(want))
	}
	for i := range got {
		a, _ := got[i].Wire()
		b, _ := want[i].Wire()
		if !proto.Equal(a, b) {
			rt.Fatalf("%s has\n%v, not\n%v", what, a, b)
		}
	}
}

// crash goes on with a copy of the files as they are, as after the end of a daemon that had no time to close them.
func (f *file) crash(rt *rapid.T) {
	if err := f.s.commitAll(); err != nil {
		rt.Fatal(err)
	}
	to := filepath.Join(f.t.TempDir(), "agents.db")
	for _, end := range []string{"", "-wal"} {
		b, err := os.ReadFile(f.path + end)
		if err != nil {
			rt.Fatal(err)
		}
		if err := os.WriteFile(to+end, b, 0o600); err != nil {
			rt.Fatal(err)
		}
	}
	f.s.Close()
	f.open(to)
}

// commitAll waits until everything that was put is on the disk.
func (s *Store) commitAll() error { return s.Agent("nobody").Accepted() }

// Property: a journal is what was written to it, for each agent of the file: after a daemon that ended without a word
// too, and whatever the others write at the same time. A picture goes once the project side has it.
func TestAJournalIsWhatWasWritten(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		f := &file{t: t, all: map[string]*kept{"a": {}, "b": {}, "c": {}}}
		f.open(filepath.Join(t.TempDir(), "state", "agents.db"))
		defer func() { f.s.Close() }()
		one := func() *kept {
			return f.all[rapid.SampledFrom(f.ids()).Draw(rt, "agent")]
		}
		some := func(k *kept) (out []agent.Line) {
			for i := range rapid.IntRange(1, 4).Draw(rt, "lines") {
				out = append(out, f.line(rt, uint64(len(k.lines)+i+1)))
			}
			return out
		}
		must := func(err error) {
			if err != nil {
				rt.Fatal(err)
			}
		}
		rt.Repeat(map[string]func(*rapid.T){
			"lines of several at once": func(*rapid.T) {
				var all sync.WaitGroup
				errs := make(chan error, len(f.all))
				for _, id := range f.ids() {
					k := f.all[id]
					lines := some(k)
					all.Go(func() { errs <- k.d.Append(lines) })
					k.lines = append(k.lines, lines...)
				}
				all.Wait()
				for range f.all {
					must(<-errs)
				}
			},
			"one that is there already": func(*rapid.T) {
				k, o := f.all["a"], f.all["b"]
				if len(k.lines) == 0 {
					return
				}
				lines, wrong := some(o), []agent.Line{f.line(rt, uint64(len(k.lines)+1)), k.lines[0]}
				err := make(chan error)
				go func() { err <- k.d.Append(wrong) }()
				must(o.d.Append(lines))
				o.lines = append(o.lines, lines...)
				if <-err == nil {
					rt.Fatal("a line is written twice")
				}
			},
			"a stay": func(*rapid.T) {
				k := one()
				after := rapid.IntRange(0, len(k.lines)).Draw(rt, "after")
				k.lines = slices.Clip(k.lines[:after])
				lines := some(k)
				f.n++
				k.stay, k.over = Stay{Agent: k.d.agent, Project: rapid.SampledFrom([]string{"p", "q"}).Draw(rt, "project"), Run: fmt.Sprint(f.n), Assigned: []byte{1, byte(f.n)}}, false
				k.d.Begins(&k.stay)
				must(k.d.Replace(uint64(after), lines))
				k.lines = append(k.lines, lines...)
			},
			"other lines": func(*rapid.T) {
				k := one()
				after := rapid.IntRange(0, len(k.lines)).Draw(rt, "after")
				k.lines = slices.Clip(k.lines[:after])
				lines := some(k)
				must(k.d.Replace(uint64(after), lines))
				k.lines = append(k.lines, lines...)
			},
			"the project side has them": func(*rapid.T) {
				k := one()
				if k.stay.Run == "" {
					return
				}
				n := rapid.IntRange(0, len(k.lines)).Draw(rt, "stored")
				must(k.d.SetStored(uint64(n)))
				k.stored, k.saved = uint64(n), min(k.saved, uint64(n))
				for i := range k.lines[:n] {
					if st := k.lines[i].Event.GetStep(); st != nil {
						k.lines[i].Event = proto.CloneOf(k.lines[i].Event)
						k.lines[i].Event.GetStep().Screenshot = nil
					}
				}
			},
			"its folder is saved": func(*rapid.T) {
				if k := one(); k.stay.Run != "" {
					k.saved = rapid.Uint64Range(0, k.stored).Draw(rt, "saved")
					must(k.d.SetSaved(k.saved))
				}
			},
			"its place": func(*rapid.T) {
				if k := one(); k.stay.Run != "" {
					k.stay.Place, k.stay.Accepted = []byte{byte(len(k.lines))}, true
					must(k.d.Place(k.stay.Place))
					must(k.d.Accepted())
				}
			},
			"it is over": func(*rapid.T) {
				if k := one(); k.stay.Run != "" {
					k.over = true
					must(k.d.Over())
				}
			},
			"a project goes": func(*rapid.T) {
				must(f.s.Forget("q"))
				for id, k := range f.all {
					if k.stay.Project == "q" {
						f.all[id] = &kept{d: f.s.Agent(id)}
					}
				}
			},
			"what is over for long goes": func(*rapid.T) {
				time.Sleep(time.Millisecond)
				must(f.s.Sweep(time.Now()))
				for id, k := range f.all {
					if k.over {
						f.all[id] = &kept{d: f.s.Agent(id)}
					}
				}
			},
			"the daemon ends": func(*rapid.T) {
				f.s.Close()
				f.open(f.path)
			},
			"the daemon is killed": f.crash,
			"":                     f.same,
		})
	})
}
